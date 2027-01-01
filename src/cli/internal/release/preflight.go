package release

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/childprocess"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/mise"
)

const (
	skillsDir       = ".agents/skills"
	claudeSkillsDir = ".claude/skills"
)

// Preflight is called before the skill can assume the CLI is from its release.
// Keep the invocation and success condition stable across releases.
func Preflight(version string, args []string, stdout, stderr io.Writer) int {
	return preflight(version, args, stdout, stderr, checkInstallation)
}

func preflight(version string, args []string, stdout, stderr io.Writer, check func(string, string) error) int {
	const usage = "Usage: sdd preflight --target codex|claude"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) != 2 || args[0] != "--target" || (args[1] != "codex" && args[1] != "claude") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	dir := skillsDir
	if args[1] == "claude" {
		dir = claudeSkillsDir
	}
	if err := check(version, dir); err != nil {
		fmt.Fprintln(stderr, "sdd preflight:", err)
		if version == "dev" {
			fmt.Fprintln(stderr, "Check this checkout's scripts/bin/sdd and the skill links to src/skills.")
		} else {
			fmt.Fprintln(stderr, "Use sdd-setup to restore the project CLI and its bundled skills.")
		}
		return 1
	}
	fmt.Fprintf(stdout, "SDD %s (%s) OK\n", version, args[1])
	return 0
}

func checkInstallation(version, dir string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	run := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "mise", args...)
		cmd.Env = append(cmd.Environ(), "MISE_AUTO_INSTALL=false", "MISE_EXEC_AUTO_INSTALL=false", "MISE_OFFLINE=true")
		childprocess.Configure(cmd)
		cmd.WaitDelay = time.Second
		out, err := cmd.Output()
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
				err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
			}
			return "", fmt.Errorf("mise %s: %w", strings.Join(args, " "), err)
		}
		return string(out), nil
	}
	if err := checkCLI(root, version, run); err != nil {
		return err
	}
	if err := checkSkillDirectory(root, dir); err != nil {
		return err
	}
	if version == "dev" {
		return checkDevSkills(root, dir)
	}
	bundle, err := bundledSkills()
	if err != nil {
		return err
	}
	return checkSkills(bundle, os.DirFS(root), dir)
}

// Claude must discover the same checkout's skills, even if a stale copy
// under .claude/skills has all the expected filenames.
func checkSkillDirectory(root, dir string) error {
	path := filepath.Join(root, dir)
	if dir == claudeSkillsDir {
		target, err := os.Readlink(path)
		if err != nil || target != "../"+skillsDir {
			return fmt.Errorf("Claude Code requires the symlink %s -> ../%s", dir, skillsDir)
		}
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("cannot access %s: %w", dir, err)
	}
	if want := filepath.Join(root, skillsDir); resolved != want {
		return fmt.Errorf("%s resolves to %s, expected %s", dir, resolved, want)
	}
	// Agents must be able to list the directory to discover skills.
	_, err = os.ReadDir(path)
	return err
}

func checkCLI(root, version string, run func(...string) (string, error)) error {
	if version == "dev" {
		// The checkout uses a build wrapper on PATH, not a mise release.
		path, err := run("exec", "--", "which", "sdd")
		if err != nil {
			return err
		}
		if strings.TrimSpace(path) != filepath.Join(root, "scripts/bin/sdd") {
			return fmt.Errorf("expected this checkout's scripts/bin/sdd, found %q", strings.TrimSpace(path))
		}
		return nil
	}
	tools, err := mise.ListProjectTools(root, run)
	if err != nil {
		return err
	}
	binary, err := tools.Binary("sdd")
	if err != nil {
		return err
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if binary.Version != version || binary.Path != path {
		return fmt.Errorf("project mise selects %s (%s), running %s (%s)", binary.Version, binary.Path, version, path)
	}
	return nil
}

// A copied directory in the development checkout can contain a
// perfectly valid SKILL.md while silently missing edits to the source.
func checkDevSkills(root, dir string) error {
	sources, err := skillSources(os.DirFS(root))
	if err != nil {
		return err
	}
	names := sortedNames(sources)
	for _, name := range names {
		if sources[name] != "src/skills/"+name {
			info, err := os.Lstat(filepath.Join(root, dir, name))
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("expected an external skill directory at %s/%s", dir, name)
			}
			continue
		}
		link := filepath.Join(root, dir, name)
		target, err := os.Readlink(link)
		if err != nil || filepath.IsAbs(target) {
			return fmt.Errorf("expected a relative symlink at %s to src/skills/%s", link, name)
		}
		resolved, err := filepath.EvalSymlinks(link)
		if err != nil {
			return err
		}
		if want := filepath.Join(root, "src", "skills", name); resolved != want {
			return fmt.Errorf("%s resolves to %s, expected %s", link, resolved, want)
		}
	}
	return checkSkillFiles(os.DirFS(root), dir, names)
}

func checkSkillFiles(project fs.FS, dir string, names []string) error {
	for _, name := range names {
		path := dir + "/" + name + "/SKILL.md"
		info, err := fs.Stat(project, path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("expected a nonempty file at %s", path)
		}
		file, err := project.Open(path)
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", path, err)
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}
