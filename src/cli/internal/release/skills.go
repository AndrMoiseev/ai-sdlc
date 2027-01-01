package release

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const marker = ".sdd-bundle"

var embeddedSkills []byte
var receiptPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}\n$`)

func sortedNames(items map[string]string) []string {
	names := make([]string, 0, len(items))
	for name := range items {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Walk in lexical order. Git preserves the executable bit, but not the
// other permission bits, timestamps or empty directories. Ignore the marker
// itself when computing the digest, both on disk and at build time.
func visitSkill(tree fs.FS, dir string, visit func(string, fs.FileMode, []byte) error) (string, error) {
	sum := sha256.New()
	hasEntry := false
	err := fs.WalkDir(tree, dir, func(filename string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected symlink or special file %s", filename)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0644)
		if info.Mode()&0111 != 0 {
			mode = 0755
		}
		rel := strings.TrimPrefix(filename, dir+"/")
		data, err := fs.ReadFile(tree, filename)
		if err != nil {
			return err
		}
		if rel == "SKILL.md" {
			hasEntry = len(data) > 0
		}
		if rel != marker {
			fmt.Fprintf(sum, "%s\x00%o\x00%x\n", rel, mode, sha256.Sum256(data))
		}
		if visit != nil {
			return visit(rel, mode, data)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if !hasEntry {
		return "", fmt.Errorf("missing or empty %s/SKILL.md", dir)
	}
	return fmt.Sprintf("sha256:%x", sum.Sum(nil)), nil
}

func bundledSkills() (fs.FS, error) {
	if len(embeddedSkills) == 0 {
		return nil, fmt.Errorf("this development build uses skill sources directly")
	}
	return zip.NewReader(bytes.NewReader(embeddedSkills), int64(len(embeddedSkills)))
}

func skillMarker(tree fs.FS, dir string) string {
	// A marker is ownership evidence only inside an actual skill directory.
	// Never read a symlink/FIFO or follow one when cleaning up retired skills.
	entries, err := fs.ReadDir(tree, dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.Name() == marker && entry.Type().IsRegular() {
			data, err := fs.ReadFile(tree, dir+"/"+marker)
			if err == nil && receiptPattern.Match(data) {
				return strings.TrimSuffix(string(data), "\n")
			}
		}
	}
	return ""
}

type skillChange struct {
	name    string
	digest  string // empty for removal
	warning string
}

// Compare the actual files with both the previous installation and the new
// release. An absent or edited marker can never make a required skill pass.
func skillChanges(bundle, project fs.FS, dir string) ([]skillChange, error) {
	skills, err := fs.ReadDir(bundle, ".")
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("empty skill bundle")
	}
	wanted := make(map[string]string)
	for _, skill := range skills {
		name := skill.Name()
		digest := skillMarker(bundle, name)
		if !skill.IsDir() || !skillName.MatchString(name) || digest == "" {
			return nil, fmt.Errorf("invalid bundled skill %s", name)
		}
		wanted[name] = digest
	}
	entries, err := fs.ReadDir(project, dir)
	if err != nil {
		return nil, err
	}
	var changes []skillChange
	for _, entry := range entries {
		name := entry.Name()
		if !skillName.MatchString(name) {
			continue
		}
		filename := path.Join(dir, name)
		var previous string
		if entry.IsDir() {
			previous = skillMarker(project, filename)
		}
		next, required := wanted[name]
		if !required && previous == "" {
			continue
		}
		delete(wanted, name)
		change := skillChange{name: name, digest: next}
		if previous == "" {
			change.warning = "existing path has no valid " + marker + " marker"
		} else if actual, err := visitSkill(project, filename, nil); err != nil {
			change.warning = err.Error()
		} else if actual != previous {
			change.warning = "local changes in a bundled skill"
		} else if previous == next {
			continue
		}
		changes = append(changes, change)
	}
	for _, name := range sortedNames(wanted) {
		changes = append(changes, skillChange{name: name, digest: wanted[name]})
	}
	return changes, nil
}

func checkSkills(bundle, project fs.FS, dir string) error {
	changes, err := skillChanges(bundle, project, dir)
	if err != nil {
		return err
	}
	if len(changes) > 0 {
		change := changes[0]
		reason := change.warning
		if reason == "" {
			reason = "missing or different from the CLI bundle"
			if change.digest == "" {
				reason = "no longer part of the CLI bundle"
			}
		}
		return fmt.Errorf("%s/%s: %s. Run 'mise exec -- sdd release install-skills'", dir, change.name, reason)
	}
	return nil
}

func installSkills(bundle fs.FS, root string, stderr io.Writer) error {
	// Check each parent before making the next one. A link at an individual
	// skill is replaced as an entry, never written through.
	for _, rel := range []string{".agents", skillsDir} {
		dir := filepath.Join(root, rel)
		if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
			return err
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("expected a project directory at %s", rel)
		}
	}
	changes, err := skillChanges(bundle, os.DirFS(root), skillsDir)
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		return nil
	}
	stage, err := os.MkdirTemp(filepath.Join(root, ".agents"), ".sdd-skills-")
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			if err := os.RemoveAll(stage); err != nil {
				fmt.Fprintln(stderr, "Warning: could not remove old skill files:", err)
			}
		}
	}()

	// Finish decompression and verify every replacement before touching any
	// installed skill. A short write or corrupt asset leaves the old set intact.
	for _, change := range changes {
		if change.digest == "" {
			continue
		}
		actual, err := visitSkill(bundle, change.name, func(rel string, mode fs.FileMode, data []byte) error {
			if !fs.ValidPath(rel) {
				return fmt.Errorf("invalid bundled path %q", rel)
			}
			target := filepath.Join(stage, change.name, rel)
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			return os.WriteFile(target, data, mode)
		})
		if err != nil {
			return err
		}
		if actual != change.digest {
			return fmt.Errorf("invalid digest for %s", change.name)
		}
	}
	for _, change := range changes {
		dest := filepath.Join(root, skillsDir, change.name)
		if change.warning != "" {
			fmt.Fprintf(stderr, "Warning: %s. Removing %s and its contents.\n", change.warning, dest)
		}
		// Move conflicts aside. A failed rename (e.g. a mount boundary)
		// must not delete the only existing copy of the skill.
		backup := filepath.Join(stage, ".old-"+change.name)
		moved := true
		if err := os.Rename(dest, backup); err != nil {
			if !os.IsNotExist(err) {
				return err
			}
			moved = false
		}
		if change.digest != "" {
			if err := os.Rename(filepath.Join(stage, change.name), dest); err != nil {
				if moved {
					if restoreErr := os.Rename(backup, dest); restoreErr != nil {
						cleanup = false
						return fmt.Errorf("%w; restore %s from %s: %v", err, dest, backup, restoreErr)
					}
				}
				return err
			}
		}
	}
	return nil
}
