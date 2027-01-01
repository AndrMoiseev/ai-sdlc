package release

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func skillRepo() fstest.MapFS {
	extra := []byte("from upstream")
	return fstest.MapFS{
		"packages/aisdlc-core/apm.yml":         {Data: []byte("dependencies:\n  apm:\n    - path: ../../src/skills/primary\n    - path: ../shared\n")},
		"packages/aisdlc-skills/apm.yml":       {Data: []byte("dependencies:\n  apm:\n    - path: ../../src/skills/primary\n    - path: ../shared\n    - path: ../../src/skills/other\n")},
		"packages/shared/apm.yml":              {Data: []byte("dependencies:\n  apm:\n    - Owner/repo/skills/external#1.0.0\n")},
		"packages/aisdlc-experimental/apm.yml": {Data: []byte("dependencies:\n  apm: [{path: ../../src/skills/lab}]\n")},
		"apm.yml":                              {Data: []byte("dependencies:\n  apm: [./src/skills/dev-only]\n")},
		"apm.lock.yaml": {Data: []byte(fmt.Sprintf(`dependencies:
- name: external
  repo_url: owner/repo
  virtual_path: skills/external
  resolved_commit: 0123456789abcdef0123456789abcdef01234567
  resolved_ref: v1.0.0
  deployed_file_hashes:
    .agents/skills/external/SKILL.md: sha256:%x
`, sha256.Sum256(extra)))},
		".agents/skills/external/SKILL.md": {Data: extra},
		"src/skills/primary/SKILL.md":      {Data: []byte("entry")},
		"src/skills/primary/bin/run":       {Data: []byte("script"), Mode: 0755},
		"src/skills/primary/.hidden":       {Data: []byte("hidden")},
		"src/skills/other/SKILL.md":        {Data: []byte("other")},
	}
}

func testBundle(t *testing.T, repo fstest.MapFS) fs.FS {
	t.Helper()
	var buf bytes.Buffer
	if err := PackSkills(repo, &buf); err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	return reader
}

func TestPackageSources(t *testing.T) {
	bundle := testBundle(t, skillRepo())
	names, err := fs.Glob(bundle, "*/"+marker)
	if err != nil || strings.Join(names, " ") != "external/.sdd-bundle other/.sdd-bundle primary/.sdd-bundle" {
		t.Fatalf("unexpected skill selection: %v %v", names, err)
	}
	for label, mutate := range map[string]func(fstest.MapFS){
		"missing":  func(repo fstest.MapFS) { delete(repo, ".agents/skills/external/SKILL.md") },
		"modified": func(repo fstest.MapFS) { repo[".agents/skills/external/SKILL.md"].Data = []byte("modified") },
		"extra":    func(repo fstest.MapFS) { repo[".agents/skills/external/extra"] = &fstest.MapFile{} },
		"cache":    func(repo fstest.MapFS) { repo["src/skills/primary/__pycache__/cache.pyc"] = &fstest.MapFile{} },
		"marker":   func(repo fstest.MapFS) { repo["src/skills/primary/"+marker] = &fstest.MapFile{} },
		"link": func(repo fstest.MapFS) {
			repo["src/skills/primary/link"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("SKILL.md")}
		},
		"wrong commit": func(repo fstest.MapFS) {
			const pin = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			repo["packages/shared/apm.yml"].Data = []byte("dependencies: {apm: [Owner/repo/skills/external#" + pin + "]}")
			lock := repo["apm.lock.yaml"]
			lock.Data = bytes.ReplaceAll(lock.Data, []byte("v1.0.0"), []byte(pin))
		},
		"wrong tag": func(repo fstest.MapFS) {
			repo["packages/shared/apm.yml"].Data = []byte("dependencies: {apm: [Owner/repo/skills/external#2.0.0]}")
		},
		"wrong origin": func(repo fstest.MapFS) {
			repo["packages/shared/apm.yml"].Data = []byte("dependencies: {apm: [another/repo/skills/external]}")
		},
		"collision": func(repo fstest.MapFS) {
			repo["packages/shared/apm.yml"].Data = []byte("dependencies: {apm: [another/repo/primary]}")
		},
		"cycle": func(repo fstest.MapFS) {
			repo["packages/shared/apm.yml"].Data = []byte("dependencies: {apm: [{path: ../aisdlc-core}]}")
		},
		"unlocked": func(repo fstest.MapFS) { repo["apm.lock.yaml"].Data = []byte("dependencies: []") },
	} {
		t.Run(label, func(t *testing.T) {
			repo := skillRepo()
			mutate(repo)
			if err := PackSkills(repo, io.Discard); err == nil {
				t.Fatal("accepted invalid source")
			}
		})
	}
}

func TestBundleDrift(t *testing.T) {
	bundle := testBundle(t, skillRepo())
	const dir = ".agents/skills"
	project := fstest.MapFS{"apm.lock.yaml": {Data: []byte("unrelated: project")}}
	if err := fs.WalkDir(bundle, ".", func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(bundle, p)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		project[dir+"/"+p] = &fstest.MapFile{Data: data, Mode: info.Mode()}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	project[dir+"/third-party/SKILL.md"] = &fstest.MapFile{Data: []byte("unmanaged")}
	project[dir+"/third-party/"+marker] = &fstest.MapFile{Data: []byte("not a receipt")}
	if err := checkSkills(bundle, project, dir); err != nil {
		t.Fatal(err)
	}
	// A valid local marker from the previous release cannot vouch for files
	// in a different CLI, even when all the expected names are present.
	next := skillRepo()
	next["src/skills/primary/bin/run"].Mode = 0644
	if err := checkSkills(testBundle(t, next), project, dir); err == nil {
		t.Error("accepted the old executable bit and a stale marker")
	}
	entry := dir + "/primary/SKILL.md"
	file := project[entry]
	delete(project, entry)
	if err := checkSkills(bundle, project, dir); err == nil || !strings.Contains(err.Error(), entry) {
		t.Errorf("expected the missing entry point in the diagnostic: %v", err)
	}
	project[entry] = file
	for _, name := range []string{"external/SKILL.md", "primary/.sdd-bundle", "primary/bin/run", "other/SKILL.md", "other/extra", "retired/.sdd-bundle"} {
		p := dir + "/" + name
		original := project[p]
		if original == nil {
			project[p] = project[dir+"/primary/"+marker]
		} else {
			project[p] = &fstest.MapFile{Data: []byte("edit")}
		}
		if err := checkSkills(bundle, project, dir); err == nil || !strings.Contains(err.Error(), strings.Split(name, "/")[0]) {
			t.Errorf("undetected drift in %s: %v", name, err)
		}
		if original == nil {
			delete(project, p)
		} else {
			project[p] = original
		}
	}
}

// Only real directory replacement can demonstrate that an executable stays
// executable, an existing symlink is not followed, and an unchanged skill
// keeps its inode. Exercise all three with one isolated local installation.
func TestInstallSkills(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, skillsDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside")
	if err := os.WriteFile(outside, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "primary")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "unrelated"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	repo := skillRepo()
	bundle := testBundle(t, repo)
	var diag bytes.Buffer
	install := func() {
		t.Helper()
		diag.Reset()
		if err := installSkills(bundle, root, &diag); err != nil {
			t.Fatal(err)
		}
		if err := checkSkills(bundle, os.DirFS(root), skillsDir); err != nil {
			t.Fatal(err)
		}
	}
	install()
	if !strings.Contains(diag.String(), "primary") {
		t.Fatalf("missing conflict warning: %s", &diag)
	}
	script := filepath.Join(dir, "primary/bin/run")
	before, err := os.Stat(script)
	if err != nil || before.Mode()&0111 == 0 {
		t.Fatalf("executable: %v %v", before, err)
	}
	install()
	if diag.Len() != 0 {
		t.Fatalf("spurious warning: %s", &diag)
	}
	// A bad archive must fail before a conflicting directory is removed.
	corrupt := fstest.MapFS{
		"primary/SKILL.md":  {Data: []byte("bad payload")},
		"primary/" + marker: {Data: []byte("sha256:" + strings.Repeat("0", 64) + "\n")},
	}
	if err := installSkills(corrupt, root, &diag); err == nil {
		t.Fatal("accepted a corrupt replacement")
	}
	if err := checkSkills(bundle, os.DirFS(root), skillsDir); err != nil {
		t.Fatalf("corrupt replacement changed the original installation: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other/SKILL.md"), []byte("modified"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "external"), filepath.Join(dir, "retired")); err != nil {
		t.Fatal(err)
	}
	repo["src/skills/other/SKILL.md"].Data = []byte("replacement")
	bundle = testBundle(t, repo)
	install()
	if !strings.Contains(diag.String(), "other") {
		t.Fatalf("missing edit warning: %s", &diag)
	}
	if _, err := os.Lstat(filepath.Join(dir, "retired")); !os.IsNotExist(err) {
		t.Fatalf("retired skill remains: %v", err)
	}
	after, err := os.Stat(script)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("replaced unchanged skill")
	}
	for _, file := range []string{outside, filepath.Join(dir, "unrelated")} {
		if data, err := os.ReadFile(file); err != nil || string(data) != "keep" {
			t.Fatalf("changed %s", file)
		}
	}
	if err := os.Rename(dir, dir+"-saved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir+"-saved", dir); err != nil {
		t.Fatal(err)
	}
	if err := installSkills(bundle, root, &diag); err == nil {
		t.Fatal("accepted a redirected destination")
	}
}
