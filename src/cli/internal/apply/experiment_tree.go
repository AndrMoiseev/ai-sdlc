package apply

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
)

func experimentPath(path string) bool {
	return path != "." && fs.ValidPath(path) && !strings.ContainsRune(path, 0) &&
		!strings.Contains("/"+strings.ToLower(path)+"/", "/.git/")
}

func (m mutation) validateEdit() error {
	if !experimentPath(m.File) || m.Find == "" || m.Replace == nil || m.Find == *m.Replace ||
		!utf8.ValidString(m.Find) || !utf8.ValidString(*m.Replace) ||
		strings.ContainsRune(m.Find, 0) || strings.ContainsRune(*m.Replace, 0) {
		return invalid("mutation requires a local file, nonempty find and a different text replacement")
	}
	return nil
}

func (m mutation) editText(source []byte) ([]byte, error) {
	if !utf8.Valid(source) || bytes.IndexByte(source, 0) >= 0 {
		return nil, invalid("mutation target %q must be a UTF-8 text file", m.File)
	}
	// Count overlapping occurrences too, e.g. "aa" in "aaa".
	find := []byte(m.Find)
	at := bytes.Index(source, find)
	if at < 0 || bytes.Contains(source[at+1:], find) {
		return nil, invalid("mutation must match exactly once in %q", m.File)
	}
	return bytes.Replace(source, find, []byte(*m.Replace), 1), nil
}

// Read raw blobs instead of exporting an archive (export-ignore, export-subst)
// or checking out an index (smudge filters and local checkout settings).
func experimentGit(ctx context.Context, repo string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = repo
	cmd.Env = append(withoutGitEnvironment(cmd.Environ()), "GIT_NO_REPLACE_OBJECTS=1",
		"GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	childprocess.Configure(cmd)
	return cmd
}

type experimentFile struct {
	path, oid string
	mode      fs.FileMode
	digest    [sha256.Size]byte
}

func experimentFiles(listing string, edit *mutation) ([]experimentFile, error) {
	var files []experimentFile
	modes := map[string]fs.FileMode{"100644": 0644, "100755": 0755, "120000": fs.ModeSymlink}
	found := edit == nil
	for _, row := range gitPaths(listing) {
		meta, path, ok := strings.Cut(row, "\t")
		parts := strings.Fields(meta)
		if !ok || !experimentPath(path) || len(parts) != 3 || modes[parts[0]] == 0 || parts[1] != "blob" || !gitOID(parts[2]) {
			return nil, fmt.Errorf("unsupported experiment tree entry %q", row)
		}
		file := experimentFile{path: path, oid: parts[2], mode: modes[parts[0]]}
		if edit != nil && path == edit.File && file.mode.IsRegular() {
			found = true
		}
		files = append(files, file)
	}
	if !found {
		return nil, invalid("mutation target %q is not a regular file in the snapshot", edit.File)
	}
	return files, nil
}

// Only leading ".." components are safe: a later ".." might traverse an
// earlier symlink and escape even when the cleaned path appears local.
func experimentLink(name, target string) bool {
	return target != "" && !filepath.IsAbs(target) &&
		filepath.Clean(target) == strings.TrimPrefix(target, "./") &&
		filepath.IsLocal(filepath.Join(filepath.Dir(name), target))
}

func (file *experimentFile) write(path string, source io.Reader, edit *mutation) error {
	if edit != nil && file.path == edit.File {
		data, err := io.ReadAll(source)
		if err != nil {
			return err
		}
		changed, err := edit.editText(data)
		if err != nil {
			return err
		}
		source = bytes.NewReader(changed)
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, file.mode)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), source)
	copy(file.digest[:], h.Sum(nil))
	return errors.Join(err, out.Close())
}

func writeExperimentFiles(ctx context.Context, input io.Reader, dir string, files []experimentFile, edit *mutation) error {
	reader := bufio.NewReader(input)
	links := make(map[string]string)
	for i := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		file := &files[i]
		header, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		raw, ok := strings.CutPrefix(header, file.oid+" blob ")
		size, err := strconv.ParseInt(strings.TrimSuffix(raw, "\n"), 10, 64)
		if !ok || err != nil || size < 0 {
			return fmt.Errorf("cannot read Git blob for %q", file.path)
		}
		path := filepath.Join(dir, file.path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		source := io.LimitReader(reader, size)
		if file.mode == fs.ModeSymlink {
			data, err := io.ReadAll(source)
			if err != nil || !experimentLink(file.path, string(data)) {
				return fmt.Errorf("unsafe experiment symlink %q", file.path)
			}
			links[path] = string(data)
			file.digest = sha256.Sum256(data)
		} else if err := file.write(path, source, edit); err != nil {
			return err
		}
		if b, err := reader.ReadByte(); err != nil || b != '\n' {
			return fmt.Errorf("incomplete Git blob for %q", file.path)
		}
	}
	// No write above can traverse a link from the project.
	for name, target := range links {
		if err := os.Symlink(target, name); err != nil {
			return err
		}
	}
	return nil
}

// Check every original path, including the modified file. Build outputs
// outside this set are allowed. WalkDir does not follow replaced directories.
func verifyExperimentFiles(ctx context.Context, dir string, files []experimentFile) error {
	remaining := make(map[string]experimentFile, len(files))
	for _, file := range files {
		remaining[filepath.Join(dir, file.path)] = file
	}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
		file, ok := remaining[path]
		if !ok {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().Type() != file.mode.Type() || file.mode.IsRegular() && info.Mode()&0100 != file.mode&0100 {
			return fmt.Errorf("experiment changed file type or executable bit for %q", file.path)
		}
		var digest [sha256.Size]byte
		if file.mode.IsRegular() {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			h := sha256.New()
			_, err = io.Copy(h, f)
			if err = errors.Join(err, f.Close()); err != nil {
				return err
			}
			copy(digest[:], h.Sum(nil))
		} else {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			digest = sha256.Sum256([]byte(link))
		}
		if digest != file.digest {
			return fmt.Errorf("experiment changed %q", file.path)
		}
		delete(remaining, path)
		return nil
	})
	if err != nil {
		return err
	}
	if len(remaining) > 0 {
		return errors.New("experiment removed files from the snapshot")
	}
	return nil
}

func withExperimentTree(ctx context.Context, repo, revision string, edit *mutation, run func(dir string) error) (err error) {
	if !gitOID(revision) || !filepath.IsAbs(repo) {
		return invalid("expected absolute worktree and full Git object ID")
	}
	if edit != nil {
		if err := edit.validateEdit(); err != nil {
			return err
		}
	}
	dir, err := temporaryCheckDir(repo, "sdd-experiment-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	listing, err := experimentGit(ctx, repo, "ls-tree", "-rz", "--full-tree", revision).Output()
	if err != nil {
		return fmt.Errorf("list experiment tree: %w", err)
	}
	files, err := experimentFiles(string(listing), edit)
	if err != nil {
		return err
	}
	var ids strings.Builder
	for _, file := range files {
		fmt.Fprintln(&ids, file.oid)
	}
	cmd := experimentGit(ctx, repo, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(ids.String())
	blobs, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	err = writeExperimentFiles(ctx, blobs, dir, files, edit)
	blobs.Close()
	if err = errors.Join(err, cmd.Wait(), ctx.Err()); err != nil {
		return err
	}
	if err = run(dir); err != nil {
		return err
	}
	return verifyExperimentFiles(ctx, dir, files)
}
