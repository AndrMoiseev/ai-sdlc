package herdr

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestReleaseOrder(t *testing.T) {
	versions := []string{"dev", "0.0.0", "1.2.0-rc.2", "1.2.0-rc.10", "1.2.0", "1.9.999", "1.10.0", "2.0.0-rc.1"}
	for i, a := range versions {
		for j, b := range versions {
			got := compareVersion(a, b)
			if (got < 0) != (i < j) || (got == 0) != (i == j) {
				t.Errorf("%s vs %s: %d", a, b, got)
			}
		}
	}
	for _, v := range []string{"", "1.2.3-rc.0", "sdd-v1.2.0", "latest"} {
		if validVersion(v) {
			t.Errorf("accepted %q", v)
		}
	}
}

func TestHome(t *testing.T) {
	t.Setenv("HOME", "/example")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HERDR_APP_HOME", "")
	for _, item := range []struct{ key, value, want string }{
		{"HOME", "/example", "/example/.config/herdr-app"},
		{"XDG_CONFIG_HOME", "/config", "/config/herdr-app"},
		{"HERDR_APP_HOME", "/custom", "/custom"},
		{"HERDR_APP_HOME", "relative", ""},
	} {
		t.Setenv(item.key, item.value)
		got, err := appHome()
		if got != item.want || (item.want == "") != (err != nil) {
			t.Fatalf("%s: %q %v", item.key, got, err)
		}
	}
}

func file(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

func TestInstallationRecord(t *testing.T) {
	files := fstest.MapFS{"main.js": file("original"), "mod.json": file("{}"), "fonts/a.ttf": file("font")}
	hashes, err := fileHashes(files)
	if err != nil {
		t.Fatal(err)
	}
	old := HerdrMod{Name: "sdd-test", Version: "1.0.0", Files: hashes}
	raw, _ := json.Marshal(old)
	files[receipt] = &fstest.MapFile{Data: raw}
	files["jsconfig.json"] = file("personal")
	files["gpui-kit.d.ts"] = file("generated")
	for _, tc := range []struct{ version, state string }{
		{"1.0.0", "current"}, {"0.9.9", "newer"}, {"dev", "newer"}, {"1.1.0", "outdated"}, {"", "outside-bundle"},
	} {
		want := old
		want.Version = tc.version
		got, err := inspect(files, want)
		if err != nil || got.State != tc.state {
			t.Fatalf("%s: %+v %v", tc.version, got, err)
		}
	}
	// A CLI moved to a different path must refresh the reader even when
	// the version and the JavaScript files are unchanged.
	moved := old
	moved.Reader = "/example/bin/sdd"
	if got, err := inspect(files, moved); err != nil || got.State != "outdated" {
		t.Fatalf("stale reader: %+v %v", got, err)
	}
	delete(files, "fonts/a.ttf")
	files["main.js"] = file("edited")
	files["local.txt"] = file("added")
	got, err := inspect(files, old)
	if err != nil || got.State != "modified" || strings.Join(got.Changes, ",") != "fonts/a.ttf,local.txt,main.js" {
		t.Fatalf("%+v %v", got, err)
	}
	files[receipt] = file("{}")
	if _, err := inspect(files, old); err == nil {
		t.Fatal("accepted invalid ownership record")
	}
	delete(files, receipt)
	if got, err := inspect(files, old); err != nil || got.State != "unmanaged" {
		t.Fatalf("%+v %v", got, err)
	}
}

// Real directories are needed here: MapFS cannot model rename over an
// installation, directory locks, or a user's symlink in another mod's slot.
func TestInstallBundle(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "mods")
	makeBundle := func(name string) fstest.MapFS {
		return fstest.MapFS{
			"mods/" + name + "/mod.json": file("{}"), "mods/" + name + "/main.js": file(name),
			"mods/sdd-shared/mod.json": file("{}"), "mods/sdd-shared/main.js": file("shared"),
			"mods/sdd-spec/mod.json": file("{}"), "mods/sdd-spec/main.js": file("spec"),
			"mods/sdd-modules/mod.json": file("{}"), "mods/sdd-modules/main.js": file("modules"),
			"mods/sdd-presentation/mod.json": file("{}"), "mods/sdd-presentation/main.js": file("slides"),
			"shared/compose.js":                   file("question form"),
			"mods/" + name + "/shared/compose.js": file("own form"),
		}
	}
	original, next := makeBundle("sdd-deck"), makeBundle("sdd-deck-v2")
	install := func(bundle fstest.MapFS, version, command string) {
		t.Helper()
		if err := run(bundle, home, version, command, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, value string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != value {
			t.Fatalf("%s: %q %v", name, got, err)
		}
	}
	install(original, "1.0.0", "install")
	install(original, "1.0.0", "install")
	const generated = "sdd-presentation/shared/gpui-kit.d.ts"
	if err := os.WriteFile(filepath.Join(dir, generated), []byte("generated"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sdd-shared/jsconfig.json"), []byte("editor"), 0600); err != nil {
		t.Fatal(err)
	}
	next["mods/sdd-shared/main.js"] = file("new shared")
	next["shared/compose.js"] = file("updated form")
	install(next, "2.0.0", "install")
	install(original, "1.0.0", "install")
	check("sdd-deck/main.js", "sdd-deck")
	check("sdd-deck/shared/compose.js", "own form")
	check("sdd-spec/shared/compose.js", "updated form")
	check("sdd-modules/shared/compose.js", "updated form")
	check("sdd-presentation/shared/compose.js", "updated form")
	check(generated, "generated")
	check("sdd-deck-v2/main.js", "sdd-deck-v2")
	check("sdd-shared/main.js", "new shared")
	check("sdd-shared/jsconfig.json", "editor")
	if info, err := os.Stat(filepath.Join(dir, "sdd-shared/jsconfig.json")); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("editor file permissions changed: %v %v", info, err)
	}
	var out bytes.Buffer
	if err := run(next, home, "2.0.0", "status", &out); err != nil || !strings.Contains(out.String(), "outside-bundle") {
		t.Fatal(err, out.String())
	}
	install(original, "1.0.0", "uninstall")
	check("sdd-deck-v2/main.js", "sdd-deck-v2")
	check("sdd-shared/main.js", "new shared")
	if err := os.Symlink(filepath.Join(dir, "sdd-deck-v2"), filepath.Join(dir, "sdd-deck")); err != nil {
		t.Fatal(err)
	}
	if err := run(original, home, "3.0.0", "install", io.Discard); err == nil {
		t.Fatal("overwrote symlink")
	}
	check("sdd-deck-v2/main.js", "sdd-deck-v2")
	if err := os.WriteFile(filepath.Join(dir, "sdd-shared/main.js"), []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"install", "uninstall"} {
		if err := run(next, home, "3.0.0", op, io.Discard); err == nil {
			t.Fatal("ignored changes")
		}
		check("sdd-shared/main.js", "local")
		check("sdd-deck-v2/main.js", "sdd-deck-v2")
	}
	if err := os.WriteFile(filepath.Join(dir, "sdd-shared/main.js"), []byte("new shared"), 0644); err != nil {
		t.Fatal(err)
	}
	install(next, "2.0.0", "uninstall")
	check(generated, "generated")
	if s, err := readStatus(dir, HerdrMod{Name: "sdd-presentation"}); err != nil || s.State != "missing" {
		t.Fatalf("only the generated editor file remains, got %+v %v", s, err)
	}
	check("sdd-shared/jsconfig.json", "editor")
	if s, err := readStatus(dir, HerdrMod{Name: "sdd-shared"}); err != nil || s.State != "missing" {
		t.Fatalf("expected no mod after uninstall, got %+v %v", s, err)
	}
}
