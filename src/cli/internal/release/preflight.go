package release

import (
	"context"
	_ "embed"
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
	"go.yaml.in/yaml/v3"
)

// These are the project's own skills from packages/aisdlc-core/apm.yml.
// The package check verifies the list against the manifest at source time.
//
//go:embed core-skills.txt
var coreSkills string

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
	dir := ".agents/skills"
	if args[1] == "claude" {
		dir = ".claude/skills"
	}
	if err := check(version, dir); err != nil {
		fmt.Fprintln(stderr, "sdd preflight:", err)
		if version == "dev" {
			fmt.Fprintln(stderr, "Check the checkout's scripts/bin/sdd, local aisdlc-core and installed skills.")
		} else {
			fmt.Fprintln(stderr, "Use sdd-setup to restore the project CLI and aisdlc-core at the same release.")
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
	return checkCore(os.DirFS(root), version, dir)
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

type dependency struct {
	Repo        string `yaml:"repo_url"`
	VirtualPath string `yaml:"virtual_path"`
	Ref         string `yaml:"resolved_ref"`
	Name        string `yaml:"name"`
	Source      string `yaml:"source"`
	LocalPath   string `yaml:"local_path"`
}

func checkCore(project fs.FS, version, dir string) error {
	file, err := project.Open("apm.lock.yaml")
	if err != nil {
		return err
	}
	defer file.Close()
	var lock struct {
		Dependencies []dependency `yaml:"dependencies"`
	}
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&lock); err != nil {
		return fmt.Errorf("apm.lock.yaml: %w", err)
	}
	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		return fmt.Errorf("expected a single YAML document in apm.lock.yaml")
	}
	const core = "packages/aisdlc-core"
	var selected *dependency
	for i := range lock.Dependencies {
		dep := &lock.Dependencies[i]
		local := dep.Source == "local" && dep.Name == "aisdlc-core"
		remote := strings.EqualFold(dep.Repo, "AndrMoiseev/ai-sdlc") && dep.VirtualPath == core
		if !local && !remote {
			continue
		}
		if selected != nil {
			return fmt.Errorf("multiple entries for %s in apm.lock.yaml", core)
		}
		selected = dep
	}
	if version == "dev" {
		if selected == nil || selected.Source != "local" || selected.Name != "aisdlc-core" || selected.LocalPath != "./"+core {
			return fmt.Errorf("expected local ./%s in apm.lock.yaml", core)
		}
	} else {
		if selected == nil || selected.Source == "local" {
			return fmt.Errorf("missing AndrMoiseev/ai-sdlc/%s in apm.lock.yaml for CLI %s", core, version)
		}
		if selected.Ref != "sdd-v"+version {
			return fmt.Errorf("CLI %s, aisdlc-core resolved_ref %q in apm.lock.yaml", version, selected.Ref)
		}
	}
	for _, name := range strings.Fields(coreSkills) {
		path := dir + "/" + name + "/SKILL.md"
		info, err := fs.Stat(project, path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("expected a nonempty file at %s", path)
		}
	}
	return nil
}
