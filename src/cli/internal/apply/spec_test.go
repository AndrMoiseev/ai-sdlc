package apply

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

func TestPlanStateSelection(t *testing.T) {
	for _, stateFiles := range []string{"", "state.yaml", "state/state.yaml", "state.yaml state/state.yaml"} {
		exists := func(name string) bool { return includes(strings.Fields(stateFiles), name) }
		err := checkPlanState(".", exists)
		if stateFiles == "state/state.yaml" {
			if err != nil {
				t.Error(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "state.yaml=") || !strings.Contains(err.Error(), "state/state.yaml=") {
			t.Errorf("files=%q: %v", stateFiles, err)
		}
	}
}

// The real index, task worktree and persisted role packets are coupled by Git
// identities and evidence hashes. No in-memory adapter tests whether those hashes
// survive reopening the execution, transferring the commit and accepting it.
// Only the role replies are fixtures. No agent or terminal session is started.
func TestSpecExecution(t *testing.T) {
	for _, layout := range []string{"compact", "split"} {
		t.Run(layout, func(t *testing.T) { exerciseSpecExecution(t, layout) })
	}
}

func exerciseSpecExecution(t *testing.T, layout string) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, text string) {
		t.Helper()
		must(os.WriteFile(name, []byte(text), 0o644))
	}
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	must(err)
	t.Setenv("HOME", workspace)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	project := filepath.Join(workspace, "project")
	change := filepath.Join(project, "sdd/changes/export")
	directory := filepath.Join(change, "execution")
	must(os.MkdirAll(filepath.Join(change, "state"), 0o755))
	old, err := os.Getwd()
	must(err)
	must(os.Chdir(project))
	t.Cleanup(func() { must(os.Chdir(old)) })
	git := func(args ...string) {
		t.Helper()
		_, err := gitText(project, args...)
		must(err)
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "fixture@example.org")
	git("config", "user.name", "Fixture")
	write(".gitignore", "/sdd/changes/*/execution/\n")
	write("header.txt", "Name\n")
	info := "# Export\n\n## REQ-export. Export rows\n\nKeep the header and include every row.\n\n" +
		"```yaml trace\nevents: [J-1]\ndecisions: [DEC-rows]\n```\n\n" +
		"- `AC-1` Keep Name as the header.\n- `AC-2` Include the last row.\n- `AC-3` Name the file.\n\n"
	design := "## DEC-rows. Process rows\n\nWrite the rows in order.\n\n```yaml trace\nevents: [J-1]\nchanges: {modules: {modified: [writer]}}\n```\n\n"
	plan := "## TASK-rows. Write all rows\n\nKeep the header.\n\n```yaml\n" +
		"covers: [AC-export-1, AC-export-2]\ndepends_on: []\nverification:\n" +
		"  - {criteria: [AC-export-1], test_description: Check the Name header}\n" +
		"  - {criteria: [AC-export-2], test_description: Check the last row}\n```\n\n" +
		"## TASK-file. Name the output file\n\nUse the rows.\n\n```yaml\n" +
		"covers: [AC-export-3]\ndepends_on: [TASK-rows]\nverification:\n" +
		"  - {criteria: [AC-export-3], test_description: Check the file name}\n```\n"
	source := "spec.md"
	documents := []string{source}
	if layout == "compact" {
		info += design + plan
	} else {
		source = "tasks.md"
		documents = append(documents, "design.md", source)
		write(filepath.Join(change, "design.md"), design)
		write(filepath.Join(change, source), plan)
	}
	write(filepath.Join(change, "spec.md"), info)
	write(filepath.Join(change, "state/journal.jsonl"),
		`{"id":"J-1","type":"decision","actor":"user","recorded_by":"orchestrator","question_id":"Q-1","context":"Export all rows","answer":"Implement export","decision":"Keep the header"}`+"\n")
	stateFile := filepath.Join(change, "state/state.yaml")
	setQuestions := func(questions string) {
		write(stateFile, "stage: plan\nassignment: Export\nprogress: Ready\nnext_step: Implement\nlast_event: J-1\n"+
			"review: No review requested\nchecks: Plan checked\nopen_questions: "+questions+"\n")
	}
	args := mapping{"instruction": mapping{"text": "Implement export", "source": "J-1"}, "isolation": true}
	initialize := func() error {
		_, err := dispatch("initialize", args, io.Discard)
		return err
	}
	validatePlan := func() error {
		_, err := dispatch("validate", mapping{"instruction": args["instruction"]}, io.Discard)
		return err
	}
	setQuestions("{Q-2: 'Which file name?'}")
	git("add", ".")
	git("commit", "-qm", "Export plan with an open question")
	if err := validatePlan(); err == nil || !strings.Contains(err.Error(), "Q-2") {
		t.Fatalf("validation missed the open question: %v", err)
	}
	if err := initialize(); err == nil || !strings.Contains(err.Error(), "Q-2") {
		t.Fatalf("open question: %v", err)
	}
	if _, err := os.Stat(directory); !os.IsNotExist(err) {
		t.Fatal("rejected admission created execution state")
	}
	setQuestions("{}")
	git("add", ".")
	git("commit", "-qm", "Export plan")
	must(validatePlan())
	if _, err := os.Stat(directory); !os.IsNotExist(err) {
		t.Fatal("validation created execution state")
	}
	must(initialize())
	read := func() mapping {
		t.Helper()
		execution, err := openExecution(directory)
		must(err)
		state, err := execution.readState()
		must(err)
		return state
	}
	state := read()
	const taskID = "TASK-rows"
	if fmt.Sprint(available(state)) != "[TASK-rows]" || digest(object(state["basis"])["instruction"]) != digest(args["instruction"]) {
		t.Fatal("lost dependency or execution instruction")
	}
	event := func(kind string, payload mapping, refusal ...string) mapping {
		t.Helper()
		var task any = taskID
		if kind == "resume" {
			task = nil
		}
		e := mapping{"type": kind, "event_id": fmt.Sprintf("e%d", intValue(state["revision"])), "run_id": state["run_id"],
			"expected_revision": state["revision"], "task_id": task, "payload": payload}
		out, err := applyEvent(directory, e)
		if len(refusal) != 0 {
			if r, ok := err.(rejection); !ok || r.code != refusal[0] {
				t.Fatalf("%s expected %s, got %v", kind, refusal[0], err)
			}
			return nil
		}
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		state = read()
		return object(out)
	}
	task := func() mapping { return object(object(state["tasks"])[taskID]) }
	event("worktree_create", mapping{"workspace": workspace})
	registry := mapping{"inventory": mapping{"instructions": []any{}, "ci": []any{}}, "additional": []any{
		mapping{"id": "header", "source": source, "criteria": []any{"AC-export-1"}, "location": "header.txt", "run": mapping{"command": []any{"grep", "-x", "Name", "header.txt"}}},
	}}
	event("checks_register", registry, "criteria_uncovered")
	registry["additional"] = append(array(registry["additional"]),
		mapping{"id": "last", "source": source, "criteria": []any{"AC-export-2"}, "location": "last.txt", "run": mapping{"setup_required": "Add the last row"}})
	event("checks_register", registry)

	register := func(id, kind string) mapping {
		t.Helper()
		selection, err := agent.Resolve(project, "sdd-apply."+kind, mapping{"parent_model": "test-model"})
		must(err)
		capabilities := mapping{"fresh_context": true}
		p := mapping{"role_id": id, "kind": kind, "context_id": id, "host": "herdr", "fresh": true, "launch_ref": "fixture",
			"agent_selection": checkClone(selection), "capabilities": capabilities}
		switch kind {
		case "reviewer":
			p["lens_id"] = id
		case "explorer":
			observations := mapping{}
			for _, key := range []string{"launch", "read", "write_artifacts", "run_command"} {
				observations[key] = mapping{"available": true, "trace": "fixture"}
			}
			capabilities["observations"] = observations
			basis, err := explorerBasis(state, task(), "checks", id)
			must(err)
			p["assignment"] = mapping{"id": id, "kind": "checks", "stage": id, "basis": basis, "check_ids": []any{"header", "last"},
				"scope": mapping{"project": project, "work": "export", "task": taskID}, "read_scope": []any{"task"}, "outputs": []any{"log"},
				"limits": mapping{"timeout": 10}, "registry_revision": basis["registry_revision"]}
		}
		result := event("role_register", p)
		raw, err := readJSON(str(result["packet"]))
		must(err)
		packet := object(raw)
		sources := object(packet["sources"])
		for _, name := range documents {
			if sources[name] != filepath.Join(change, name) {
				t.Fatalf("missing %s: %v", name, sources)
			}
		}
		if len(sources) != len(documents) || len(array(object(packet["task"])["verification"])) != 2 || packet["spec_review"] != "No review requested" {
			t.Fatalf("wrong task packet for %s", id)
		}
		return packet
	}
	finish := func(id string) { event("role_result", mapping{"role_id": id, "result": "DONE", "trace": "fixture"}) }
	run := func(stage, want string) {
		t.Helper()
		register(stage, "explorer")
		out := event("check_run", mapping{"role_id": stage, "stage": stage, "timeout": 10})
		if out["outcome"] != want {
			t.Fatalf("%s: %v", stage, out)
		}
		finish(stage)
	}
	register("author", "executor")
	event("start", mapping{"role_id": "author", "paths": []any{"last.txt"}})
	run("baseline", "baseline_recorded")
	write(filepath.Join(str(object(task()["worktree"])["path"]), "last.txt"), "Last\n")
	event("check_setup", mapping{"check_id": "last", "description": "Check added row", "command": []any{"grep", "-x", "Last", "last.txt"}})
	finish("author")
	event("candidate", mapping{})
	run("independent", "passed")
	verification := object(register("verification", "reviewer")["verification"])
	register("code", "reviewer")
	for _, lens := range []string{"code", "verification"} {
		event("review_start", mapping{"role_id": lens})
	}
	before := digest(task())
	event("resume", mapping{"host_trace": "restored session", "live_contexts": []any{"code", "verification"}})
	if before != digest(task()) || intValue(task()["review_rounds_started"]) != 1 || len(array(task()["evidence"])) != 2 || state["status"] != "active" {
		t.Fatal("resume lost the active task phase, evidence or review budget")
	}
	conclusion := mapping{"role_id": "verification", "stage": "independent", "basis": verification["basis"], "evidence_refs": verification["evidence_refs"],
		"trace": "fixture", "limitations": []any{}, "criteria_results": []any{mapping{"criterion_id": "AC-export-1", "outcome": "passed", "reason": "header", "references": []any{"header"}}}}
	event("verification_result", conclusion, "verification_criteria")
	conclusion["criteria_results"] = append(array(conclusion["criteria_results"]), mapping{"criterion_id": "AC-export-2", "outcome": "passed", "reason": "last row", "references": []any{"last"}})
	event("verification_result", conclusion)
	event("review_result", mapping{"role_id": "verification", "verdict": "pass", "trace": "fixture", "test_integrity": "Both assertions checked", "findings": []any{}})
	event("review_result", mapping{"role_id": "code", "verdict": "pass", "trace": "fixture", "findings": []any{}})
	// Even two passing reviews and one successful command cannot replace
	// independent execution evidence for the other required command.
	incomplete := copyMapping(task())
	incomplete["evidence"] = array(task()["evidence"])[:1]
	checkedSource := object(object(verification["basis"])["source"])
	if _, err := requirePassedAtSource(state, incomplete, checkedSource, directory, "independent"); err == nil {
		t.Fatal("accepted incomplete independent evidence")
	} else if r, ok := err.(rejection); !ok || r.code != "required_checks" {
		t.Fatalf("expected required_checks, got %v", err)
	}
	for _, kind := range []string{"transfer", "integrate", "candidate", "commit", "accept"} {
		event(kind, mapping{})
	}
	if task()["status"] != "accepted" || fmt.Sprint(available(state)) != "[TASK-file]" {
		t.Fatalf("task not accepted or dependency lost: %v", task()["status"])
	}
}
