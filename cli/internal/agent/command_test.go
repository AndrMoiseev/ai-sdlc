package agent

import (
	"maps"
	"slices"
	"testing"
)

func TestFixedRoleProfiles(t *testing.T) {
	want := map[string]string{
		"sdd-spec.architect": "sdd-architect",
		"sdd-spec.explorer":  "sdd-explorer",
		"sdd-apply.explorer": "sdd-explorer",
		"sdd-spec.reviewer":  "sdd-spec-reviewer",
		"sdd-spec.editor":    "sdd-editor",
		"sdd-apply.executor": "sdd-executor",
		"sdd-apply.reviewer": "sdd-reviewer",
	}
	if !maps.Equal(profileByRole, want) {
		t.Fatal(profileByRole)
	}
}

func TestSettingsUseDefaultsOnFormatMismatch(t *testing.T) {
	for _, raw := range []string{
		"", "{", "null", "[]", "{}",
		`{"schema_version":1,"schema_version":1}`,
		`{"schema_version":1} []`,
		`{"schema_version":2,"subagents":{"profiles":{"sdd-explorer":{"cli":"custom"}}}}`,
		`{"schema_version":1,"setup":{"completed_steps":"roles"}}`,
		`{"schema_version":1,"subagents":[]}`,
		`{"schema_version":1,"subagents":{"unexpected":{},"profiles":{"sdd-explorer":{"cli":"custom"}}}}`,
		`{"schema_version":1,"subagents":{"profiles":null}}`,
		`{"schema_version":1,"subagents":{"profiles":{"other":{"cli":"codex"}}}}`,
		`{"schema_version":1,"subagents":{"profiles":{"sdd-spec.explorer":{"cli":"codex"}}}}`,
		`{"schema_version":1,"subagents":{"profiles":{"sdd-explorer":{"cli":"custom"},"sdd-reviewer":{"cli":""}}}}`,
	} {
		s := ParseSettings(fromJSON([]byte(raw)))
		if !s.Reconfigure || len(s.Profiles) != 0 || s.Command("sdd-explorer").CLI != CodexCLI {
			t.Fatalf("expected default commands for %q, got %+v", raw, s)
		}
	}
	s := ParseSettings(fromJSON([]byte(`{"schema_version":1,"extra":true,"subagents":{"profiles":{"sdd-explorer":{"cli":"custom"}}}}`)))
	if s.Reconfigure || s.Command("sdd-explorer").CLI != "custom" || s.Command("sdd-reviewer").CLI != CodexCLI {
		t.Fatal(s)
	}
}

func TestParseCommand(t *testing.T) {
	for _, fields := range []object{
		{"cli": "/path/to/agent"}, {"cli": "agent --fast"}, {"cli": ""},
		{"cli": "agent", "model": "other"}, {"cli": "agent", "effort": "low"},
		{"cli": "codex", "args": []any{"--quiet"}},
		{"cli": "agent", "args": nil}, {"cli": "agent", "args": "--quiet"},
		{"cli": "agent", "args": []any{42}}, {"cli": "agent", "args": []any{nil}},
		{"cli": "agent", "args": []any{"a\x00b"}},
	} {
		if _, err := ParseCommand(fields); err == nil {
			t.Fatalf("accepted invalid command %#v", fields)
		}
	}
	for _, fields := range []object{{"cli": "agent"}, {"cli": "agent", "args": []any{}}} {
		command, err := ParseCommand(fields)
		if err != nil || len(command.Args) != 0 {
			t.Fatal(command, err)
		}
	}
	command, err := ParseCommand(object{"cli": "agent", "args": []any{"", "--", " a\nb ", "a'b", "*.go"}})
	if err != nil || !slices.Equal(command.Args, []string{"", "--", " a\nb ", "a'b", "*.go"}) {
		t.Fatal(command, err)
	}
}
