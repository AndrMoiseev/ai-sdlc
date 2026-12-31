package setup

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

func TestProfileDecisionsOnly(t *testing.T) {
	if _, err := parseArguments("inspect-roles", commands["inspect-roles"], []string{"--names", "other"}); err == nil {
		t.Fatal("inspection accepted a project-supplied profile name")
	}
	if _, err := parseArguments("progress", commands["progress"], []string{"--complete", "roles"}); err == nil {
		t.Fatal("one user's choice must not mark profiles complete for the next user")
	}
	for _, bad := range []object{
		{"action": "set", "profile": object{"cli": "tool"}},
		{"scope": "default", "action": "inherit"},
		{"scope": "user", "action": "inherit", "profile": nil},
		{"scope": "project", "action": "set"},
		{"scope": "user", "action": "set", "profile": object{"cli": "my-agent", "args": "chat --quiet"}},
		{"scope": "user", "action": "set", "profile": object{"cli": "codex", "model": "selected", "effort": "invalid"}},
		{"scope": "project", "action": "set", "profile": object{"cli": "tool"}, "roles": object{}},
	} {
		if _, _, err := profileDecision(bad); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}

func TestSettingsForReconfiguration(t *testing.T) {
	const name = "sdd-reviewer"
	s := parseSettings(agent.SettingsPath, nil)
	if s.setProfile(name, nil) || s.Reconfigure || s.Source != nil {
		t.Fatal("inheriting should not create settings")
	}
	preset := agent.ProfileLevels(name, agent.Settings{}, agent.Settings{})["default"].Profile
	if !s.setProfile(name, &preset) || s.setProfile(name, &preset) || !s.setProfile(name, nil) {
		t.Fatal("explicit preset and inheritance must be different decisions")
	}
	for _, raw := range []string{
		"", "{", "[]", "\xff", `{"schema_version":42}`, `{"schema_version":1,"setup":false}`,
		`{"schema_version":1,"setup":{"completed_steps":["ktlint","ktlint"]}}`,
		`{"schema_version":1,"subagents":{"extra":true,"profiles":{"sdd-reviewer":{"cli":"custom"}}}}`,
	} {
		s := parseSettings(agent.SettingsPath, []byte(raw))
		if !s.Reconfigure || s.Source["sha256"] != digest([]byte(raw)) || len(s.CompletedSteps) != 0 {
			t.Fatalf("expected defaults and original evidence for %q, got %+v", raw, s)
		}
		after := jsonText(s.data, true, s.order)
		fresh := parseSettings(s.path, []byte(after))
		if fresh.Reconfigure || len(fresh.Profiles) != 0 {
			t.Fatal("unusable replacement", after)
		}
	}
}

// Only a file round trip checks that setup and launch use the same two paths
// when the home or project changes between calls.
func TestSwitchSharedProfileCLI(t *testing.T) {
	project, home := resolve(t.TempDir()), resolve(t.TempDir())
	t.Setenv("HOME", home)
	const shared = "sdd-explorer"
	const role = "sdd-apply-legacy.explorer"
	inspect := func() object {
		t.Helper()
		files, err := readProfileFiles(project)
		if err != nil {
			t.Fatal(err)
		}
		return files.inspection()
	}
	planFor := func(choices object) object {
		t.Helper()
		plan, err := makePlan(project, object{"inspection": inspect(), "agents": choices})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	apply := func(decision object, writes int) object {
		t.Helper()
		plan := planFor(object{shared: decision})
		row := asObject(asObject(planSummary(plan)["selected_agents"])[shared])
		if !slices.Equal(stringsIn(row["roles"]), []string{role, "sdd-spec.explorer"}) ||
			row["scope"] != decision["scope"] || len(plan["operations"].([]object)) != writes {
			t.Fatal(row, plan["operations"])
		}
		if err := applyOperations(project, plan, replaceFile); err != nil {
			t.Fatal(err)
		}
		return plan
	}
	checkRow := func(user, local, cli string) {
		t.Helper()
		snapshot := inspect()
		roles := asObject(snapshot["roles"])
		if len(roles) != 12 || roles["sdd-spec.architect"] != "sdd-architect" ||
			roles[role] != shared || roles["sdd-apply.brief-author"] != "sdd-executor" ||
			roles["sdd-spec.explorer"] != shared || len(asObject(snapshot["agents"])) != 6 {
			t.Fatal(roles)
		}
		row := asObject(asObject(snapshot["agents"])[shared])
		for level, source := range map[string]string{"user": user, "project": local, "default": "default"} {
			cell := asObject(row[level])
			if cell["source"] != source || cell["explicit"] != (level == source) {
				t.Fatal(row)
			}
		}
		profile, definition, err := agent.ReadProfile(project, shared, "parent", "low")
		if err != nil || definition["source"] != user || profile.CLI != cli || asObject(row["user"])["cli"] != cli {
			t.Fatal(row, profile, definition, err)
		}
	}
	checkRow("default", "default", "codex")
	snapshot := inspect()
	set := func(scope string, profile object) object {
		return object{"scope": scope, "action": "set", "profile": profile}
	}
	inherit := func(scope string) object { return object{"scope": scope, "action": "inherit"} }
	for _, request := range []object{
		{"inspection": snapshot, "agents": object{}},
		{"inspection": snapshot, "agents": object{"other": inherit("user")}},
		{"inspection": snapshot, "agents": object{shared: inherit("project")}, "roles": object{}},
	} {
		if _, err := makePlan(project, request); err == nil {
			t.Fatal("accepted invalid request", request)
		}
	}
	custom := set("user", object{"cli": "my-agent", "args": []string{"chat", "--label", "team review", "", "*.md"}})
	apply(custom, 1)
	apply(custom, 0)
	checkRow("user", "default", "my-agent")
	if _, err := os.Stat(filepath.Join(project, ".sdd")); !os.IsNotExist(err) {
		t.Fatal("wrote to project", err)
	}
	if p, _, err := agent.ReadProfile(t.TempDir(), shared, "", ""); err != nil || p.CLI != "my-agent" {
		t.Fatal(p, err)
	}
	var recorded object
	for _, explorer := range []string{"sdd-spec.explorer", role} {
		selection, err := agent.Resolve(project, explorer, object{"parent_model": "parent", "parent_effort": "high"})
		if err != nil || len(asObject(selection["resolution"])) != 0 {
			t.Fatal(selection, err)
		}
		p := selection["launch"].(agent.Profile)
		if p.Name != shared || p.CLI != "my-agent" || !slices.Equal(p.Args, []string{"chat", "--label", "team review", "", "*.md"}) {
			t.Fatal(p)
		}
		raw, err := decodeJSON([]byte(jsonText(selection, false, nil)), nil)
		if err != nil {
			t.Fatal(err)
		}
		recorded = asObject(raw)
		if err := agent.ValidateSelection(recorded, project, explorer, "herdr"); err != nil {
			t.Fatal(err)
		}
	}
	apply(set("user", object{"cli": "my-agent", "args": []string{}}), 1)
	apply(set("user", object{"cli": "my-agent"}), 0)
	if err := agent.ValidateSelection(recorded, project, role, "herdr"); err == nil {
		t.Fatal("registered a worker after its personal launch arguments changed")
	}

	stale := planFor(object{shared: inherit("user")})
	codex := set("project", object{"cli": "codex", "model": "selected", "effort": "high"})
	if plan := apply(codex, 1); len(stringsIn(plan["warnings"])) != 1 {
		t.Fatal("missing user override warning")
	}
	checkRow("user", "project", "my-agent")
	if err := applyOperations(project, stale, replaceFile); err == nil {
		t.Fatal("accepted changed project settings")
	}
	stale = planFor(object{shared: inherit("project")})
	t.Setenv("HOME", t.TempDir())
	checkRow("project", "project", "codex")
	if _, err := makePlan(project, asObject(stale["request"])); err == nil {
		t.Fatal("reused another user's inspection")
	}
	t.Setenv("HOME", home)
	apply(inherit("user"), 1)
	if err := applyOperations(project, stale, replaceFile); err == nil {
		t.Fatal("accepted changed user settings")
	}
	checkRow("project", "project", "codex")
	p, _, err := agent.ReadProfile(project, shared, "", "")
	if err != nil || p.Model != "selected" || p.Effort != "high" {
		t.Fatal(p, err)
	}
	apply(inherit("project"), 1)
	checkRow("default", "default", "codex")

	mixed := planFor(object{shared: custom, "sdd-executor": codex})
	if len(mixed["operations"].([]object)) != 2 {
		t.Fatal(mixed)
	}
	failUser := func(path string, b []byte) error {
		if path == filepath.Join(home, agent.SettingsPath) {
			return errors.New("user write failed")
		}
		return replaceFile(path, b)
	}
	if err := applyOperations(project, mixed, failUser); err == nil || !equal(inspect(), asObject(mixed["request"])["inspection"]) {
		t.Fatal("incomplete rollback", err)
	}
	if err := applyOperations(project, mixed, replaceFile); err != nil {
		t.Fatal(err)
	}
	checkRow("user", "default", "my-agent")

	// Reuse the two populated settings files to catch accidental changes to
	// other profiles or writes by the resolver, including on the personal level.
	const judge = "sdd-judge"
	before := asObject(inspect()["agents"])
	judgePlan := planFor(object{judge: set("project", object{"cli": "codex", "model": "chosen-judge", "effort": "low"})})
	if err := applyOperations(project, judgePlan, replaceFile); err != nil {
		t.Fatal(err)
	}
	after := inspect()
	for name, previous := range before {
		if name != judge && !equal(previous, asObject(after["agents"])[name]) {
			t.Fatalf("judge change affected %s", name)
		}
	}
	cell := asObject(asObject(asObject(after["agents"])[judge])["user"])
	selection, err := agent.Resolve(project, "sdd-spec.judge", nil)
	if err != nil {
		t.Fatal(err)
	}
	launch := selection["launch"].(agent.Profile)
	if launch.Name != judge || launch.Model != "chosen-judge" || launch.Effort != "low" ||
		cell["model"] != launch.Model || cell["effort"] != launch.Effort ||
		cell["source"] != "project" || asObject(selection["definition"])["source"] != cell["source"] ||
		!equal(after, inspect()) {
		t.Fatal("profile inspection and read-only launch resolution disagree", cell, selection)
	}

	// An invalid file disables only its own level. Another scope's write cannot repair it.
	const incompatible = `{"schema_version":1,"extra":42,"setup":{"completed_steps":["ktlint"]},"subagents":{"unexpected":true,"profiles":{"sdd-explorer":{"cli":"custom"}}}}`
	path := filepath.Join(project, agent.SettingsPath)
	if err := os.WriteFile(path, []byte(incompatible), 0600); err != nil {
		t.Fatal(err)
	}
	status, err := projectProgress(project, arguments{"complete": {{"detekt"}}, "check-exit-code": {{"0"}}})
	if err != nil || !equal(status["reconfigure_profiles"], []string{"project"}) || !equal(status["completed_steps"], []string{"ktlint"}) {
		t.Fatal(status, err)
	}
	if !equal(inspect()["reconfigure_profiles"], []string{"project"}) {
		t.Fatal(inspect())
	}
	checkRow("user", "default", "my-agent")
	apply(inherit("user"), 1)
	if raw, err := os.ReadFile(path); err != nil || string(raw) != incompatible {
		t.Fatal("unselected file changed", err)
	}
	apply(codex, 1)
	file, err := settingsFile(project)
	if err != nil || file.Reconfigure || file.Profiles[shared].CLI != agent.CodexCLI ||
		!slices.Equal(file.CompletedSteps, []string{"ktlint"}) || !equal(file.data["extra"], 42) {
		t.Fatal(file, err)
	}
}
