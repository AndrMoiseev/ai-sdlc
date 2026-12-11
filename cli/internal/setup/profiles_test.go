package setup

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/cli/internal/agent"
)

// Setup writes project settings and native Codex TOML separately. A real
// temporary project catches mismatches between those files and the resolver.
func TestSwitchSharedProfileCLI(t *testing.T) {
	project, user := t.TempDir(), t.TempDir()
	t.Setenv("CODEX_HOME", user)
	roles := object{}
	for _, role := range roleNames {
		roles[role] = object{"action": "set", "value": "team"}
	}
	planFor := func(decision object) (object, error) {
		snapshot, err := inspectProject(project, filepath.Join(user, "agents"), []string{"team"})
		if err != nil {
			return nil, err
		}
		return makePlan(object{"inspection": snapshot, "roles": roles, "agents": object{"team": decision}})
	}
	apply := func(decision object, wantWrites int) {
		t.Helper()
		plan, err := planFor(decision)
		if err != nil {
			t.Fatal(err)
		}
		row := asObject(asObject(planSummary(plan)["selected_agents"])["team"])
		if row["cli"] != decision["cli"] || !slices.Equal(stringsIn(row["args"]), stringsIn(decision["args"])) ||
			len(plan["operations"].([]object)) != wantWrites {
			t.Fatal(row, plan["operations"])
		}
		if err := applyOperations(project, plan, replaceFile); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"chat", "--label", "team review", "", "*.md", "--label", "team review"}
	custom := object{"cli": "my-agent", "args": args}
	apply(custom, 1)
	apply(custom, 0)
	if _, err := os.Stat(filepath.Join(project, ".codex")); !os.IsNotExist(err) {
		t.Fatal("custom CLI should require only project settings", err)
	}
	const reviewerRole = "sdd-apply.reviewer"
	selection, err := agent.Resolve(project, reviewerRole, object{"parent_model": "parent", "parent_effort": "high"})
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
	if err := agent.ValidateSelection(asObject(record), project, reviewerRole, "herdr"); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{reviewerRole, "sdd-spec.reviewer"} {
		result, err := agent.Resolve(project, role, object{})
		if err != nil {
			t.Fatal(role, err)
		}
		profile := result["launch"].(agent.Profile)
		if profile.CLI != "my-agent" || !slices.Equal(profile.Args, args) {
			t.Fatal(role, result, err)
		}
	}
	apply(object{"cli": "my-agent", "args": []any{}}, 1)
	apply(object{"cli": "my-agent"}, 0)
	if err := agent.ValidateSelection(asObject(record), project, reviewerRole, "herdr"); err == nil {
		t.Fatal("registered a worker after changing only the arguments")
	}
	if _, err := planFor(object{"cli": "my-agent", "args": "chat --quiet"}); err == nil {
		t.Fatal("accepted a command line as args")
	}
	codex := object{"cli": "codex", "model": object{"action": "set", "value": "selected"},
		"effort": object{"action": "set", "value": "high"}}
	apply(codex, 2)
	profile, _, err := agent.ReadProfile(project, "team", "", "")
	if err != nil || profile.CLI != "codex" || profile.Model != "selected" || profile.Effort != "high" {
		t.Fatal(profile, err)
	}
	if err := agent.ValidateSelection(asObject(record), project, reviewerRole, "herdr"); err == nil {
		t.Fatal("registered a worker after switching the profile CLI")
	}
	apply(object{"cli": "my-agent"}, 1)
	profile, _, err = agent.ReadProfile(project, "team", "parent", "low")
	if err != nil || profile.CLI != "my-agent" || len(profile.Args) != 0 || profile.Model != "" || profile.Effort != "" {
		t.Fatal(profile, err)
	}
}
