package setup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Compare-and-set and preservation of other project settings exercise the same
// locked file replacement as setup. Stub the executable/server availability probe.
func TestConfigureAuditSession(t *testing.T) {
	root, err := projectDirectory(t.TempDir(), "expected project directory")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, ".sdd", "settings.json")
	if err := replaceFile(target, []byte(`{"schema_version":1,"subagents":{"roles":{}},"other":42}`)); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "request.json")
	args := arguments{"request": {{path}}}
	selected := object{"adapter": "herdr", "sandbox": "workspace-write", "model": "model-a"}
	probe := func() (map[string]string, error) { return map[string]string{"codex": "codex", "herdr": "herdr"}, nil }
	for _, tc := range []struct {
		previous, selection any
		wantError           bool
	}{
		{nil, selected, false}, {nil, selected, true}, {selected, nil, false},
	} {
		request := object{"previous": tc.previous, "selection": tc.selection}
		if err := os.WriteFile(path, []byte(jsonText(request, false, nil)), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := configureSessionWith(root, args, probe)
		if (err != nil) != tc.wantError {
			t.Fatalf("configure %v: %v", request, err)
		}
		_, _, settings, _, err := settingsFile(root)
		if err != nil || !equal(settings["other"], 42) || settings["subagents"] == nil {
			t.Fatal(settings, err)
		}
		if !tc.wantError && !equal(settings["agent_session"], tc.selection) {
			t.Fatal(settings)
		}
	}
	if err := os.WriteFile(path, []byte(jsonText(object{"previous": nil, "selection": selected}, false, nil)), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = configureSessionWith(root, args, func() (map[string]string, error) { return nil, errors.New("no server") })
	if err == nil {
		t.Fatal("configured unreachable server")
	}
	_, _, settings, _, err := settingsFile(root)
	if err != nil || settings["agent_session"] != nil {
		t.Fatal(settings, err)
	}
}
