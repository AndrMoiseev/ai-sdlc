package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectHookFiles(t *testing.T) {
	// Only a real file can reveal a rewrite on a no-op or a write through a
	// project symlink. Test the rest of the merge rules in memory below.
	project := resolve(t.TempDir())
	path := filepath.Join(project, codexPath)
	check := func(command string, ifPresent bool, state string) {
		t.Helper()
		got := codexHooks(project, command, ifPresent)
		if got.State != state {
			t.Fatalf("%s: want %s, got %+v", command, state, got)
		}
	}
	check("status", false, "missing")
	check("install", true, "missing")
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatal("an unconfigured project should remain untouched")
	}
	check("install", false, "installed")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	check("install", false, "installed")
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("reinstalled an unchanged file", err)
	}
	check("uninstall", false, "missing")
	if err := os.Symlink("../user.json", path); err != nil {
		t.Fatal(err)
	}
	check("install", false, "conflict")
	if _, err := os.Readlink(path); err != nil {
		t.Fatal("replaced the symlink", err)
	}
	if _, err := os.Stat(filepath.Join(project, "user.json")); !os.IsNotExist(err) {
		t.Fatal("wrote through the symlink")
	}
}

func codexDocument(t *testing.T, raw []byte) object {
	t.Helper()
	value, err := decodeJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	return asObject(value)
}

func TestCodexHookPlan(t *testing.T) {
	template := codexDocument(t, codexTemplate)
	want := asObject(template["hooks"])
	if len(want) != 12 {
		t.Fatal(keys(want))
	}
	titles := map[string]bool{}
	for event, groups := range want {
		group := asObject(array(groups)[0])
		handler := asObject(array(group["hooks"])[0])
		title := asString(handler["statusMessage"])
		if !strings.HasPrefix(title, "Журнал SDD · ") || titles[title] {
			t.Fatalf("missing or duplicate title for %s: %q", event, title)
		}
		titles[title] = true
	}
	plan := func(doc object, uninstall bool, state string) hookStatus {
		t.Helper()
		var status hookStatus
		if err := status.planCodex(doc, want, uninstall); err != nil || status.State != state {
			t.Fatalf("want %s, got %+v, error %v", state, status, err)
		}
		return status
	}

	doc := object{}
	if s := plan(doc, false, "missing"); len(s.Missing) != 12 || !reflect.DeepEqual(doc, template) {
		t.Fatal(s, doc)
	}
	before := jsonText(doc, false, nil)
	if s := plan(doc, false, "installed"); s.Installed != 12 || before != jsonText(doc, false, nil) {
		t.Fatal(s, doc)
	}
	// Keep the entire set of commands, changing only the displayed titles.
	doc = codexDocument(t, codexTemplate)
	hooks := asObject(doc["hooks"])
	for _, event := range []string{"Stop", "SessionStart"} {
		group := asObject(array(hooks[event])[0])
		handler := asObject(array(group["hooks"])[0])
		if event == "Stop" {
			delete(handler, "statusMessage")
		} else {
			handler["statusMessage"] = "SDD"
		}
	}
	if s := plan(doc, false, "outdated"); s.Installed != 12 || len(s.Missing) != 0 ||
		!reflect.DeepEqual(s.Renamed, []string{"SessionStart", "Stop"}) || !reflect.DeepEqual(doc, template) {
		t.Fatal(s, doc)
	}
	plan(doc, true, "installed")
	if len(doc) != 0 {
		t.Fatal(doc)
	}
	plan(doc, true, "missing")
}

func TestCodexHookMerge(t *testing.T) {
	want := asObject(codexDocument(t, codexTemplate)["hooks"])
	doc := codexDocument(t, []byte(`{
		"extra": {"number": 9007199254740993},
		"hooks": {
			"Stop": [
				{"hooks": [
					{"type":"command","command":"echo before","statusMessage":"Other hook"},
					{"type":"command","command":"mise exec -- sdd hook codex"},
					{"type":"command","command":"echo after"}
				]},
				{"hooks":[{"type":"command","command":"mise exec -- sdd hook codex"}]}
			],
			"Retired": [{"hooks":[{"type":"command","command":"mise exec -- sdd hook codex"}]}],
			"PreToolUse": [{"matcher":"Edit","hooks":[{"type":"command","command":"mise exec -- sdd hook codex-extra"}]}]
		}
	}`))
	var status hookStatus
	if err := status.planCodex(doc, want, false); err != nil || status.State != "outdated" ||
		status.Installed != 1 || len(status.Missing) != 11 || !reflect.DeepEqual(status.Obsolete, []string{"Retired"}) ||
		!reflect.DeepEqual(status.Duplicates, []string{"Stop"}) {
		t.Fatal(status, err)
	}
	status = hookStatus{}
	if err := status.planCodex(doc, want, true); err != nil || status.State != "installed" {
		t.Fatal(status, err)
	}
	expected := codexDocument(t, []byte(`{
		"extra": {"number": 9007199254740993},
		"hooks": {
			"Stop": [{"hooks":[{"type":"command","command":"echo before","statusMessage":"Other hook"},{"type":"command","command":"echo after"}]}],
			"PreToolUse": [{"matcher":"Edit","hooks":[{"type":"command","command":"mise exec -- sdd hook codex-extra"}]}]
		}
	}`))
	if !reflect.DeepEqual(doc, expected) {
		t.Fatal(doc)
	}
}

func TestCodexHookConflicts(t *testing.T) {
	want := asObject(codexDocument(t, codexTemplate)["hooks"])
	for _, raw := range []string{
		`{"hooks":null}`,
		`{"hooks":{"Stop":{}}}`,
		`{"hooks":{"Stop":[{}]}}`,
		`{"hooks":{"Stop":[{"hooks":[null]}]}}`,
		`{"hooks":{"Stop":[{"hooks":[{"type":"command"}]}]}}`,
		`{"hooks":{"Stop":[{"matcher":"x","hooks":[{"type":"command","command":"mise exec -- sdd hook codex"}]}]}}`,
		`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"mise exec -- sdd hook codex","timeout":4}]}]}}`,
		`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"mise exec -- sdd hook codex","statusMessage":false}]}]}}`,
	} {
		var status hookStatus
		if err := status.planCodex(codexDocument(t, []byte(raw)), want, false); err == nil {
			t.Errorf("unsafe configuration accepted: %s", raw)
		}
	}
}
