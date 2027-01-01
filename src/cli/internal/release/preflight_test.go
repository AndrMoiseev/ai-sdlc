package release

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Skills call this command before they know which release is installed.
// Only the invocation and zero/nonzero distinction are a machine contract.
func TestPreflightContract(t *testing.T) {
	for _, target := range []struct{ name, dir string }{
		{"codex", ".agents/skills"}, {"claude", ".claude/skills"},
	} {
		for _, problem := range []error{nil, errors.New("missing core")} {
			var out, diag bytes.Buffer
			calls := 0
			check := func(version, dir string) error {
				calls++
				if version != "1.2.3" || dir != target.dir {
					t.Fatalf("%s: checking %s in %s", target.name, version, dir)
				}
				return problem
			}
			code := preflight("1.2.3", []string{"--target", target.name}, &out, &diag, check)
			if calls != 1 || (code == 0) != (problem == nil) {
				t.Fatalf("%s: %d calls, code %d for %v", target.name, calls, code, problem)
			}
			if problem != nil && (out.Len() != 0 || !strings.Contains(diag.String(), problem.Error())) {
				t.Errorf("missing diagnostic: %q, %q", out.String(), diag.String())
			}
		}
	}
	for _, args := range []string{"", "codex", "--target", "--target all", "--target codex extra", "--target claude --target codex"} {
		var out, diag bytes.Buffer
		check := func(string, string) error {
			t.Fatal("checked an invalid invocation")
			return nil
		}
		if code := preflight("dev", strings.Fields(args), &out, &diag, check); code == 0 || diag.Len() == 0 {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestDevCLIRequiresCheckoutWrapper(t *testing.T) {
	for _, path := range []string{"/work/scripts/bin/sdd", "/elsewhere/scripts/bin/sdd", "/usr/bin/sdd", ""} {
		err := checkCLI("/work", "dev", func(args ...string) (string, error) {
			if strings.Join(args, " ") != "exec -- which sdd" {
				t.Fatalf("unexpected dev lookup: %q", args)
			}
			return path + "\n", nil
		})
		if (err == nil) != (path == "/work/scripts/bin/sdd") {
			t.Errorf("dev wrapper %q: %v", path, err)
		}
	}
}

func TestDevSkillLinks(t *testing.T) {
	// Only the checkout exercises the links Git actually shipped, including
	// the extra hop through .claude/skills. A fake tree can mask a missing link.
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".agents/skills", ".claude/skills"} {
		if err := checkSkillDirectory(root, dir); err != nil {
			t.Fatal(err)
		}
		if err := checkDevSkills(root, dir); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
	}
	if err := checkDevSkills(root, "src/skills"); err == nil {
		t.Error("accepted ordinary directories instead of links")
	}
}

func TestClaudeSkillDirectory(t *testing.T) {
	// Exercise the real Bash replacement and Go lookup together. MapFS cannot
	// show whether removing a populated directory follows a nested link into
	// the shared skills, or whether the new relative link actually works.
	root := t.TempDir()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, claudeSkillsDir)
	if err := os.MkdirAll(link, 0755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(root, skillsDir)
	if err := os.MkdirAll(shared, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shared, "keep"), []byte("shared"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, filepath.Join(link, "old")); err != nil {
		t.Fatal(err)
	}
	if err := checkSkillDirectory(root, claudeSkillsDir); err == nil {
		t.Fatal("accepted a standalone Claude directory")
	}
	// Stub all release downloads and tool invocations. A Claude-only update
	// must deploy with the new CLI, then verify both paths.
	const tools = `
git() { pwd -P; }
curl() { :; }
mise() {
    case "$*" in
        'use --path '*) : ;;
        'exec -- sdd release install-skills') touch deployed ;;
        'which --version sdd'|'exec -- sdd version') echo 1.2.3 ;;
        'exec -- sdd preflight --target codex') test -f deployed && test -d .claude/skills/old && touch checked ;;
        'exec -- sdd preflight --target claude') test -f checked && test -f .claude/skills/keep && touch verified ;;
        *) echo "unexpected mise call: $*" >&2; return 1 ;;
    esac
}
`
	cmd := exec.Command("bash", "-c", tools+installer, "sdd release", "update", "1.2.2", "sdd-v1.2.3", "claude")
	cmd.Dir = root
	cmd.Env = []string{"HOME=" + root, "TMPDIR=" + root, "PATH=/usr/bin:/bin"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("installer: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "verified")); err != nil {
		t.Fatal(err)
	}
	if err := checkSkillDirectory(root, claudeSkillsDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(shared, filepath.Join(root, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := checkSkillDirectory(root, claudeSkillsDir); err == nil {
		t.Fatal("accepted a dangling Claude link")
	}
	if err := os.Symlink("../moved", shared); err != nil {
		t.Fatal(err)
	}
	if err := checkSkillDirectory(root, claudeSkillsDir); err == nil {
		t.Fatal("accepted a redirected shared skills directory")
	}
}

// mise verifies real paths. Use the running test executable and its directory
// to catch a same-version binary outside the project selection, without
// installing tools or trusting a fake resolver that skips path checks.
func TestProjectCLI(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(exe)
	for _, test := range []struct {
		name, source, path, version string
		active, installed, ok       bool
	}{
		{"same", exe, exe, "1.2.3", true, true, true},
		{"global", os.TempDir(), exe, "1.2.3", true, true, false},
		{"inactive", exe, exe, "1.2.3", false, true, false},
		{"missing", exe, exe, "1.2.3", true, false, false},
		{"different binary", exe, root, "1.2.3", true, true, false},
		{"different version", exe, exe, "1.2.4", true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := func(args ...string) (string, error) {
				switch strings.Join(args, " ") {
				case "ls --current --json":
					return fmt.Sprintf(`{"sdd":[{"active":%t,"installed":%t,"install_path":%q,"version":%q,"source":{"path":%q}}]}`, test.active, test.installed, filepath.Dir(root), test.version, test.source), nil
				case "which --plugin sdd":
					return "sdd", nil
				case "which --version sdd":
					return test.version, nil
				case "which sdd":
					return test.path, nil
				}
				t.Fatalf("unexpected mise invocation: %q", args)
				return "", nil
			}
			if err := checkCLI(root, "1.2.3", run); (err == nil) != test.ok {
				t.Errorf("checkCLI: %v", err)
			}
		})
	}
}
