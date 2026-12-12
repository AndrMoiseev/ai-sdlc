package setup

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

func TestProfileDecisionsOnly(t *testing.T) {
	if _, err := parseArguments("inspect-roles", commands["inspect-roles"], []string{"--names", "other"}); err == nil {
		t.Fatal("inspection accepted a project-supplied profile name")
	}
	names := keys(agent.ProfilePresets())
	choices := object{}
	for _, name := range names {
		choices[name] = object{"cli": "my-agent"}
	}
	request := object{"inspection": object{}, "agents": choices}
	if _, err := profileDecisions(request, names); err != nil {
		t.Fatal(err)
	}
	request["roles"] = object{"sdd-spec.explorer": "sdd-editor"}
	if _, err := profileDecisions(request, names); err == nil {
		t.Fatal("accepted project role assignments")
	}
	delete(request, "roles")
	choices["other"] = object{"cli": "my-agent"}
	if _, err := profileDecisions(request, names); err == nil {
		t.Fatal("accepted an extra profile")
	}
	delete(choices, "other")
	delete(choices, "sdd-explorer")
	if _, err := profileDecisions(request, names); err == nil {
		t.Fatal("accepted a missing profile")
	}
}

func TestSettingsForReconfiguration(t *testing.T) {
	defaults := map[string]agent.Command{}
	for name := range agent.ProfilePresets() {
		defaults[name] = agent.Command{CLI: agent.CodexCLI}
	}
	s := parseSettings(settingsPath, nil)
	if _, changed := s.renderProfiles(defaults); changed || s.Reconfigure || s.Source != nil {
		t.Fatal("a new project needs no format warning", s)
	}
	for _, raw := range []string{
		"", "{", "[]", "\xff", `{"schema_version":42}`, `{"schema_version":1,"setup":false}`,
		`{"schema_version":1,"setup":{"completed_steps":["roles","roles"]}}`,
		`{"schema_version":1,"subagents":{"extra":true,"profiles":{"sdd-reviewer":{"cli":"custom"}}}}`,
	} {
		s := parseSettings(settingsPath, []byte(raw))
		if !s.Reconfigure || s.Source["sha256"] != digest([]byte(raw)) || len(s.CompletedSteps) != 0 {
			t.Fatalf("expected defaults and original evidence for %q, got %+v", raw, s)
		}
		after, changed := s.renderProfiles(defaults)
		if !changed {
			t.Fatal("choosing all defaults should replace incompatible settings")
		}
		fresh := parseSettings(s.path, []byte(after))
		if _, changed := fresh.renderProfiles(defaults); changed || fresh.Reconfigure || len(fresh.Profiles) != 0 {
			t.Fatal("default settings are not reusable", fresh)
		}
	}
}

// Setup writes project settings and native Codex TOML separately. A real
// temporary project catches mismatches between those files and the resolver.
func TestSwitchSharedProfileCLI(t *testing.T) {
	project, user := t.TempDir(), t.TempDir()
	t.Setenv("CODEX_HOME", user)
	const shared = "sdd-explorer"
	const role = "sdd-apply.explorer"
	choices := object{}
	for name := range agent.ProfilePresets() {
		choices[name] = object{"cli": "other-agent"}
	}
	planFor := func(decision object) (object, error) {
		snapshot, err := inspectProject(project, filepath.Join(user, "agents"))
		if err != nil {
			return nil, err
		}
		roles := asObject(snapshot["roles"])
		if len(roles) != 7 || roles[role] != shared || roles["sdd-spec.explorer"] != shared || len(asObject(snapshot["agents"])) != 6 {
			t.Fatal("unexpected role profiles", snapshot)
		}
		choices[shared] = decision
		return makePlan(object{"inspection": snapshot, "agents": choices})
	}
	apply := func(decision object, wantWrites int) object {
		t.Helper()
		plan, err := planFor(decision)
		if err != nil {
			t.Fatal(err)
		}
		row := asObject(asObject(planSummary(plan)["selected_agents"])[shared])
		if row["cli"] != decision["cli"] || !slices.Equal(stringsIn(row["args"]), stringsIn(decision["args"])) ||
			!slices.Equal(stringsIn(row["roles"]), []string{"sdd-spec.explorer", role}) ||
			len(plan["operations"].([]object)) != wantWrites {
			t.Fatal(row, plan["operations"])
		}
		if err := applyOperations(project, plan, replaceFile); err != nil {
			t.Fatal(err)
		}
		return plan
	}
	args := []string{"chat", "--label", "team review", "", "*.md", "--label", "team review"}
	custom := object{"cli": "my-agent", "args": args}
	apply(custom, 1)
	unchanged := apply(custom, 0)
	request := asObject(unchanged["request"])
	snapshot := asObject(request["inspection"])
	asObject(snapshot["roles"])[role] = "sdd-editor"
	if _, err := makePlan(request); err == nil {
		t.Fatal("accepted a modified role binding from an inspection")
	}
	if _, err := os.Stat(filepath.Join(project, ".codex")); !os.IsNotExist(err) {
		t.Fatal("custom CLI should require only project settings", err)
	}
	selection, err := agent.Resolve(project, role, object{"parent_model": "parent", "parent_effort": "high"})
	if err != nil {
		t.Fatal(err)
	}
	if len(asObject(selection["resolution"])) != 0 {
		t.Fatal("custom profile recorded parent model settings")
	}
	// Registration uses exactly the public JSON returned to the orchestrator.
	record, err := decodeJSON([]byte(jsonText(selection, false, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.ValidateSelection(asObject(record), project, role, "herdr"); err != nil {
		t.Fatal(err)
	}
	for _, explorer := range []string{role, "sdd-spec.explorer"} {
		result, err := agent.Resolve(project, explorer, object{})
		if err != nil {
			t.Fatal(explorer, err)
		}
		profile := result["launch"].(agent.Profile)
		if profile.Name != shared || profile.CLI != "my-agent" || !slices.Equal(profile.Args, args) {
			t.Fatal(explorer, result, err)
		}
	}
	apply(object{"cli": "my-agent", "args": []any{}}, 1)
	apply(object{"cli": "my-agent"}, 0)
	if err := agent.ValidateSelection(asObject(record), project, role, "herdr"); err == nil {
		t.Fatal("registered a worker after changing only the arguments")
	}
	if _, err := planFor(object{"cli": "my-agent", "args": "chat --quiet"}); err == nil {
		t.Fatal("accepted a command line as args")
	}
	codex := object{"cli": "codex", "model": object{"action": "set", "value": "selected"},
		"effort": object{"action": "set", "value": "high"}}
	apply(codex, 2)
	profile, _, err := agent.ReadProfile(project, shared, "", "")
	if err != nil || profile.CLI != "codex" || profile.Model != "selected" || profile.Effort != "high" {
		t.Fatal(profile, err)
	}
	if err := agent.ValidateSelection(asObject(record), project, role, "herdr"); err == nil {
		t.Fatal("registered a worker after switching the profile CLI")
	}
	apply(object{"cli": "my-agent"}, 1)
	profile, _, err = agent.ReadProfile(project, shared, "parent", "low")
	if err != nil || profile.CLI != "my-agent" || len(profile.Args) != 0 || profile.Model != "" || profile.Effort != "" {
		t.Fatal(profile, err)
	}

	// A previously completed step must still offer setup when the format no
	// longer matches. Only applying the normal plan may replace the file.
	const incompatible = `{"schema_version":1,"extra":42,"setup":{"completed_steps":["ktlint","roles"]},"subagents":{"unexpected":true,"profiles":{"sdd-explorer":{"cli":"custom"}}}}`
	path := filepath.Join(project, settingsPath)
	if err := os.WriteFile(path, []byte(incompatible), 0600); err != nil {
		t.Fatal(err)
	}
	status, err := projectProgress(project, arguments{"complete": {{"roles"}}})
	if err != nil || status["reconfigure_profiles"] != true || !slices.Equal(stringsIn(status["completed_steps"]), []string{"ktlint"}) {
		t.Fatal(status, err)
	}
	plan, err := planFor(codex)
	if err != nil || asObject(asObject(plan["request"])["inspection"])["reconfigure_profiles"] != true {
		t.Fatal(plan, err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != incompatible {
		t.Fatal("setup changed settings before apply", err)
	}
	profile, _, err = agent.ReadProfile(project, shared, "", "")
	if err != nil || profile.CLI != agent.CodexCLI || profile.Model != "selected" {
		t.Fatal(profile, err)
	}
	apply(codex, 1)
	file, err := settingsFile(project)
	if err != nil || file.Reconfigure || file.Command(shared).CLI != agent.CodexCLI ||
		!slices.Equal(file.CompletedSteps, []string{"ktlint"}) || !equal(file.data["extra"], 42) {
		t.Fatal(file, err)
	}
}
