package release

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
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

const releaseEntry = "- repo_url: andrmoiseev/AI-SDLC\n  virtual_path: packages/aisdlc-core\n  resolved_ref: sdd-v1.2.3-rc.1\n"
const localEntry = "- name: aisdlc-core\n  source: local\n  local_path: ./packages/aisdlc-core\n"

func installedCore(dir, entries string) fstest.MapFS {
	files := fstest.MapFS{"apm.lock.yaml": {Data: []byte("dependencies:\n" + entries)}}
	for _, name := range strings.Fields(coreSkills) {
		files[dir+"/"+name+"/SKILL.md"] = &fstest.MapFile{Data: []byte("# Skill")}
	}
	return files
}

func TestCoreReleaseAlignment(t *testing.T) {
	const dir = ".agents/skills"
	const rc = "1.2.3-rc.1"
	for _, test := range []struct {
		name, version, entries string
		ok                     bool
	}{
		{"exact RC", rc, releaseEntry, true},
		{"stable", "1.2.3", strings.Replace(releaseEntry, "-rc.1", "", 1), true},
		{"dev", "dev", localEntry, true},
		{"newer CLI", "1.2.3", releaseEntry, false},
		{"older CLI", "1.2.2", releaseEntry, false},
		{"missing tag", rc, strings.Replace(releaseEntry, "sdd-v", "", 1), false},
		{"different repository", rc, strings.Replace(releaseEntry, "andrmoiseev", "other", 1), false},
		{"split records", rc, strings.Replace(releaseEntry, "  resolved_ref:", "- resolved_ref:", 1), false},
		{"wrong path", rc, strings.Replace(releaseEntry, "packages/", "", 1), false},
		{"ambiguous", rc, releaseEntry + releaseEntry, false},
		{"two YAML documents", rc, releaseEntry + "---\ndependencies:\n" + localEntry, false},
		{"local and remote", "dev", localEntry + releaseEntry, false},
		{"wrong checkout", "dev", strings.Replace(localEntry, "./", "../", 1), false},
		{"dev with release", "dev", releaseEntry, false},
		{"release with dev", rc, localEntry, false},
		{"empty", rc, "", false},
		{"invalid YAML", rc, "[", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := checkCore(installedCore(dir, test.entries), test.version, dir)
			if (err == nil) != test.ok {
				t.Errorf("checkCore: %v", err)
			}
			if strings.HasSuffix(test.name, " CLI") && (err == nil || !strings.Contains(err.Error(), rc) || !strings.Contains(err.Error(), test.version)) {
				t.Errorf("expected both versions: %v", err)
			}
		})
	}
}

func TestPreflightRequiresInstalledTarget(t *testing.T) {
	const dir = ".claude/skills"
	project := installedCore(dir, localEntry)
	if err := checkCore(project, "dev", dir); err != nil {
		t.Fatal(err)
	}
	if err := checkCore(project, "dev", ".agents/skills"); err == nil {
		t.Fatal("accepted a different target")
	}
	for _, path := range []string{"apm.lock.yaml", dir + "/sdd-apply/SKILL.md"} {
		for _, file := range []*fstest.MapFile{nil, {}, {Mode: fs.ModeDir}} {
			project := installedCore(dir, localEntry)
			if file == nil {
				delete(project, path)
			} else {
				project[path] = file
			}
			if err := checkCore(project, "dev", dir); err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("expected failure for %s: %v", path, err)
			}
		}
	}
}
