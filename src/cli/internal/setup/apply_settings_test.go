package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

func TestApplySettingsChanges(t *testing.T) {
	file := parseSettings("", []byte(`{"schema_version":1,"apply":{"max_cycles":1,"timeout_minutes":45}}`))
	before := identity(file.data)
	for _, key := range []string{"max_cycles", "timeout_minutes"} {
		for _, bad := range []any{json.Number("0"), json.Number("-2"), json.Number("1.5"), "3", true} {
			changed, err := file.setApply(object{key: bad})
			if changed || err == nil || !strings.Contains(err.Error(), "apply."+key+" must be an integer") || identity(file.data) != before {
				t.Fatalf("did not reject %s = %v without changing settings: %v", key, bad, err)
			}
		}
	}
	if _, err := file.setApply(object{"scope": nil}); err == nil {
		t.Fatal("unknown key accepted as a reset")
	}
	if changed, err := file.setApply(object{"max_cycles": nil}); !changed || err != nil ||
		file.Apply.MaxCyclesSource != "default" || file.Apply.TimeoutMinutes != 45 {
		t.Fatal(file.Apply, err)
	}
	if changed, err := file.setApply(object{"timeout_minutes": nil}); !changed || err != nil || file.data["apply"] != nil {
		t.Fatal(file.data, err)
	}
	if changed, err := file.setApply(object{"timeout_minutes": nil}); changed || err != nil {
		t.Fatal("a repeated reset must not create an apply group", err)
	}
	broken := parseSettings("", []byte(`{"schema_version":1,"apply":null}`))
	if changed, err := broken.setApply(object{"max_cycles": nil}); !changed || err != nil || broken.ApplyError != nil {
		t.Fatal("failed to remove an invalid apply group", err)
	}
}

// Only the file round trip can detect a write to the personal file or reuse of
// a saved approval after the project's bytes have changed between CLI calls.
func TestApplySettingsPlanRoundTrip(t *testing.T) {
	project, home, workspace := resolve(t.TempDir()), resolve(t.TempDir()), resolve(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("HOME", home)
	userPath := filepath.Join(home, agent.SettingsPath)
	path := filepath.Join(project, agent.SettingsPath)
	const personal = `{"schema_version":1,"apply":{"max_cycles":6,"timeout_minutes":60}}`
	if err := replaceFile(userPath, []byte(personal)); err != nil {
		t.Fatal(err)
	}
	settings, err := agent.ReadApplySettings(project)
	if err != nil || settings.MaxCycles != 3 || settings.MaxCyclesSource != "default" ||
		settings.TimeoutMinutes != 30 || settings.TimeoutMinutesSource != "default" {
		t.Fatal(settings, err)
	}
	inspection, err := inspectCommand(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("reading defaults wrote project settings", err)
	}
	saved, err := saveResult(inspection, filepath.Join(workspace, "inspection.json"), "inspect-roles")
	if err != nil {
		t.Fatal(err)
	}
	requestPath := filepath.Join(workspace, "request.json")
	request := object{"inspection_file": "inspection.json", "inspection_sha256": saved["sha256"],
		"agents": object{}, "apply": object{"timeout_minutes": 45}}
	if err := replaceFile(requestPath, []byte(jsonText(request, false, nil))); err != nil {
		t.Fatal(err)
	}
	plan, err := planCommand(arguments{"request": {{requestPath}}})
	if err != nil {
		t.Fatal(err)
	}
	planPath := filepath.Join(workspace, "plan.json")
	result, err := saveResult(plan, planPath, "plan-roles")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := applyCommand(arguments{"plan": {{planPath}}}); err != nil {
		t.Fatal(err)
	}
	after, err := inspectCommand(nil)
	want := object{"max_cycles": object{"value": 3, "source": "default"}, "timeout_minutes": object{"value": 45, "source": "project"}}
	if err != nil || !equal(after["apply"], want) || !equal(asObject(result["summary"])["apply"], want) {
		t.Fatal(after, err)
	}
	const broken = `{"schema_version":1,"apply":{"max_cycles":1,"timeout_minutes":0},"subagents":{"profiles":{"sdd-executor":{"cli":"custom"}}}}`
	if err := replaceFile(path, []byte(broken)); err != nil {
		t.Fatal(err)
	}
	if _, err := applyCommand(arguments{"plan": {{planPath}}}); err == nil {
		t.Fatal("used stale settings plan")
	}
	if _, err := agent.ReadApplySettings(project); err == nil || !strings.Contains(err.Error(), "apply.timeout_minutes") {
		t.Fatal("invalid timeout replaced with a default", err)
	}
	snapshot, err := inspectCommand(nil)
	limits := asObject(snapshot["apply"])
	if err != nil || !strings.Contains(asString(limits["error"]), "apply.timeout_minutes") ||
		limits["timeout_minutes"] != nil || len(stringsIn(snapshot["reconfigure_profiles"])) != 0 {
		t.Fatal(snapshot, err)
	}
	progress, err := projectProgress(project, arguments{"complete": {{"ktlint"}}, "check-exit-code": {{"0"}}})
	if err != nil || progress["apply_error"] == nil || progress["reconfigure_profiles"] != nil {
		t.Fatal(progress, err)
	}
	repair := object{"inspection": snapshot, "agents": object{}, "apply": object{"timeout_minutes": json.Number("-1")}}
	if _, err := makePlan(project, repair); err == nil {
		t.Fatal("accepted negative timeout")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != broken {
		t.Fatal("rejected changes modified the file", err)
	}
	repair["apply"] = object{"timeout_minutes": nil}
	fixed, err := makePlan(project, repair)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyOperations(project, fixed, replaceFile); err != nil {
		t.Fatal(err)
	}
	file, err := settingsFile(project)
	if err != nil || file.ApplyError != nil || file.Apply.MaxCycles != 1 || file.Apply.TimeoutMinutesSource != "default" ||
		file.Profiles["sdd-executor"].CLI != "custom" {
		t.Fatal(file, err)
	}
	if raw, err := os.ReadFile(userPath); err != nil || string(raw) != personal {
		t.Fatal("changed personal settings", err)
	}
}
