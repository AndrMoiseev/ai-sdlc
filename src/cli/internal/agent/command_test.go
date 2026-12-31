package agent

import (
	"maps"
	"slices"
	"testing"
)

func TestFixedRoleProfiles(t *testing.T) {
	want := map[string]string{
		"sdd-architect.architect":   "sdd-architect",
		"sdd-spec.architect":        "sdd-architect",
		"sdd-spec.explorer":         "sdd-explorer",
		"sdd-apply-legacy.explorer": "sdd-explorer",
		"sdd-spec.reviewer":         "sdd-spec-reviewer",
		"sdd-spec.judge":            "sdd-judge",
		"sdd-apply.brief-author":    "sdd-executor",
		"sdd-apply.executor":        "sdd-executor",
		"sdd-apply.reviewer":        "sdd-reviewer",
		"sdd-apply.judge":           "sdd-judge",
		"sdd-apply-legacy.executor": "sdd-executor",
		"sdd-apply-legacy.reviewer": "sdd-reviewer",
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
		if !s.Reconfigure || len(s.Profiles) != 0 || ProfileLevels("sdd-explorer", Settings{}, s)["user"].Source != "default" {
			t.Fatalf("expected default commands for %q, got %+v", raw, s)
		}
	}
	s := ParseSettings(fromJSON([]byte(`{"schema_version":1,"extra":true,"subagents":{"profiles":{"sdd-explorer":{"cli":"custom"}}}}`)))
	if s.Reconfigure || s.Profiles["sdd-explorer"].CLI != "custom" || len(s.Profiles) != 1 {
		t.Fatal(s)
	}
}

func TestParseProfile(t *testing.T) {
	for _, fields := range []object{
		{"cli": "/path/to/agent"}, {"cli": "agent --fast"}, {"cli": ""},
		{"cli": "agent", "model": "other"}, {"cli": "agent", "effort": "low"},
		{"cli": "codex", "args": []any{"--quiet"}, "model": nil, "effort": nil},
		{"cli": "codex"}, {"cli": "codex", "model": "model"}, {"cli": "codex", "effort": "low"},
		{"cli": "codex", "model": "bad id", "effort": "low"}, {"cli": "codex", "model": nil, "effort": "bad"},
		{"cli": "codex", "model": 123, "effort": nil}, {"cli": "codex", "model": nil, "effort": ""},
		{"cli": "agent", "args": nil}, {"cli": "agent", "args": "--quiet"},
		{"cli": "agent", "args": []any{42}}, {"cli": "agent", "args": []any{nil}},
		{"cli": "agent", "args": []any{"a\x00b"}},
	} {
		if _, err := ParseProfile(fields); err == nil {
			t.Fatalf("accepted invalid command %#v", fields)
		}
	}
	for _, fields := range []object{{"cli": "agent"}, {"cli": "agent", "args": []any{}}} {
		command, err := ParseProfile(fields)
		if err != nil || len(command.Args) != 0 {
			t.Fatal(command, err)
		}
	}
	command, err := ParseProfile(object{"cli": "agent", "args": []any{"", "--", " a\nb ", "a'b", "*.go"}})
	if err != nil || !slices.Equal(command.Args, []string{"", "--", " a\nb ", "a'b", "*.go"}) {
		t.Fatal(command, err)
	}
}

func TestProfileLevels(t *testing.T) {
	const name = "sdd-executor"
	custom := Profile{CLI: "tool", Args: []string{"run"}}
	preset := defaultProfiles[name]
	if preset.CLI != "codex" || preset.Model != "gpt-6.1-sol" || preset.Effort != "high" {
		t.Fatal(preset)
	}
	for _, tc := range []struct {
		user, project             *Profile
		userSource, projectSource string
		want                      Profile
	}{
		{nil, nil, "default", "default", preset},
		{nil, &custom, "project", "project", custom},
		{&custom, nil, "user", "default", custom},
		{&custom, &preset, "user", "project", custom},
		{&preset, &custom, "user", "project", preset},
		{&preset, &preset, "user", "project", preset},
	} {
		settings := func(p *Profile) Settings {
			if p == nil {
				return Settings{}
			}
			return Settings{Profiles: map[string]Profile{name: *p}}
		}
		levels := ProfileLevels(name, settings(tc.user), settings(tc.project))
		got := levels["user"]
		if got.Source != tc.userSource || levels["project"].Source != tc.projectSource ||
			levels["default"].Source != "default" || got.CLI != tc.want.CLI ||
			got.Model != tc.want.Model || got.Effort != tc.want.Effort || !slices.Equal(got.Args, tc.want.Args) {
			t.Fatal(tc, levels)
		}
	}
}
