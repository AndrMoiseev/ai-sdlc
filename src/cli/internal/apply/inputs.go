package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func discoverChange(project string) (string, error) {
	parent, err := contained(project, filepath.Join("sdd", "changes"))
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(parent)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	var candidates []string
	for _, entry := range entries {
		id := entry.Name()
		if !workID.MatchString(id) || len(id) > 64 {
			continue
		}
		root, err := contained(parent, id)
		if err != nil {
			return "", err
		}
		if existingFile(filepath.Join(root, "state", "state.yaml")) && spec.HasPlan(root) {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return "", reject("missing_plan", "No plan in sdd/changes")
	}
	if len(candidates) > 1 {
		return "", reject("ambiguous_change", "Select a change: "+strings.Join(candidates, ", "))
	}
	return candidates[0], nil
}

func selectWork(projectRoot string, args mapping) (mapping, error) {
	absolute, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, err
	}
	project, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fileError(err, absolute)
	}
	instruction := object(args["instruction"])
	if !meaningful(instruction["text"]) || !meaningful(instruction["source"]) {
		return nil, reject("execution_instruction", "Record the user's explicit execution instruction and its source")
	}
	if kind, exists := args["work_kind"]; exists && kind != "change" {
		return nil, reject("work_kind", "sdd-spec plans belong in sdd/changes")
	}
	change := str(args["change"])
	if args["change"] == nil {
		change, err = discoverChange(project)
		if err != nil {
			return nil, err
		}
	}
	if !workID.MatchString(change) || len(change) > 64 {
		return nil, fmt.Errorf("change_id must be lowercase-kebab-case, at most 64 characters")
	}
	changeRoot, err := contained(project, filepath.Join("sdd", "changes", change))
	if err != nil {
		return nil, err
	}
	if err := checkPlanState(changeRoot, existingFile); err != nil {
		return nil, err
	}
	return mapping{"schema_version": 2, "project_root": project, "work_kind": "change", "change_id": change, "change_root": changeRoot, "instruction": instruction}, nil
}

func checkPlanState(root string, exists func(string) bool) error {
	original := exists(filepath.Join(root, "state.yaml"))
	nested := exists(filepath.Join(root, "state", "state.yaml"))
	if original || !nested {
		return reject("plan_format", fmt.Sprintf("%s: state.yaml=%t, state/state.yaml=%t. Expected only state/state.yaml", root, original, nested))
	}
	return nil
}

func validate(projectRoot string, args mapping) (mapping, error) {
	basis, err := selectWork(projectRoot, args)
	if err != nil {
		return nil, err
	}
	root := str(basis["change_root"])
	head, err := gitText(root, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	report, err := spec.Check(root, "plan")
	if err != nil {
		return nil, reject("spec_check", err.Error())
	}
	if len(report.OpenQuestions) != 0 {
		return nil, reject("open_questions", fmt.Sprintf("Resolve all open questions before execution: %v", report.OpenQuestions))
	}
	// Ignored documents can be present in a clean tree but unavailable to task worktrees.
	files := append([]string{"ls-files", "--error-unmatch", "--", "state/state.yaml", "state/journal.jsonl"}, report.Documents...)
	if _, err := gitBytes(root, files...); err != nil {
		return nil, err
	}
	if err := admitSource(basis, head); err != nil {
		return nil, err
	}
	tasks := make([]any, 0, len(report.Tasks))
	for index, task := range report.Tasks {
		verification := make([]any, 0, len(task.Verification))
		for _, check := range task.Verification {
			verification = append(verification, mapping{"criteria": check.Criteria, "test_description": check.TestDescription})
		}
		tasks = append(tasks, mapping{"id": task.ID, "number": index + 1, "title": task.Title,
			"depends_on": task.DependsOn, "covers": task.Covers, "verification": verification})
	}
	basis["document_paths"], basis["tasks"] = report.Documents, tasks
	basis["spec_review"], basis["spec_checks"] = report.Review, report.Checks
	return basis, nil
}

func admitSource(basis mapping, head string) error {
	project := str(basis["project_root"])
	normative, err := filepath.Rel(project, str(basis["change_root"]))
	if err != nil {
		return err
	}
	unmerged, err := gitText(project, "ls-files", "--unmerged")
	if err != nil {
		return err
	}
	if unmerged != "" {
		return reject("unmerged_index", "Resolve the existing Git conflict before execution")
	}
	source, err := gitStatus(project, []string{filepath.ToSlash(filepath.Join(normative, "execution"))}, false)
	if err != nil {
		return err
	}
	if !truth(source["branch"]) {
		return reject("git_failed", "Execution requires a named branch")
	}
	for _, ident := range []string{"GIT_AUTHOR_IDENT", "GIT_COMMITTER_IDENT"} {
		if _, err := gitText(project, "var", ident); err != nil {
			return err
		}
	}
	if source["head"] != head || len(stringArray(source["dirty_paths"])) != 0 {
		return reject("checkpoint_changed", "Checkpoint changed during admission; inspect and retry")
	}
	basis["head"], basis["branch"] = source["head"], source["branch"]
	return nil
}

func newTask(plan mapping) mapping {
	return mapping{"plan": plan, "status": "pending", "attempt": 0, "evidence": []any{}, "verification_results": []any{},
		"reviews": []any{}, "commits": []any{}, "blockers": []any{}, "review_limit": 3, "review_rounds_started": 0,
		"review_rounds_completed": 0, "active_review": nil, "test_repair_limit": 5, "test_repair_cycles_started": 0,
		"active_repair": nil, "repair_cycles": []any{}, "budget_decisions": []any{}, "checks": []any{}, "worktree": nil,
		"roles": []any{}, "paths": []any{}}
}

func initialize(args mapping) (any, error) {
	if args["isolation"] != true {
		return nil, reject("isolation_required", "Execution requires verified task worktree isolation")
	}
	basis, err := validate(".", args)
	if err != nil {
		return nil, err
	}
	directory, err := executionPath(basis)
	if err != nil {
		return nil, err
	}
	if filepath.Dir(directory) != str(basis["change_root"]) {
		return nil, reject("change_root", "Input root mismatch")
	}
	e := &execution{directory: directory}
	_, err = withLock(directory, func() (any, error) {
		if _, err := os.Stat(filepath.Join(directory, "state.json")); err == nil {
			return nil, reject("already_started", "Use resume for existing execution")
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		run, err := randomID()
		if err != nil {
			return nil, err
		}
		tasks := mapping{}
		for _, record := range array(basis["tasks"]) {
			task := object(record)
			tasks[str(task["id"])] = newTask(task)
		}
		state := mapping{"schema_version": 3, "change_id": basis["change_id"], "run_id": run, "revision": 0, "status": "active",
			"basis": basis, "tasks": tasks, "roles": mapping{}, "event_head": nil, "event_index": nil,
			"blockers": []any{}, "updated_at": now(), "final": nil, "execution_head": basis["head"]}
		state["baseline"], err = snapshot(state, "")
		if err != nil {
			return nil, err
		}
		packed, err := e.pack(basis, "", true)
		if err != nil {
			return nil, err
		}
		if err := writeJSON(filepath.Join(directory, "runs", run, "input.json"), packed); err != nil {
			return nil, err
		}
		return nil, e.save(state)
	})
	if err != nil {
		return nil, err
	}
	opened, err := openExecution(directory)
	if err != nil {
		return nil, err
	}
	if _, err := opened.render(); err != nil {
		return nil, err
	}
	return opened.manifest, nil
}

func (e *execution) resolveAgent(args mapping) (any, error) {
	kind, err := fieldString(args, "kind")
	if err != nil {
		return nil, err
	}
	basis, err := e.openReference(e.manifest["basis"])
	if err != nil {
		return nil, err
	}
	options := mapping{}
	for _, name := range []string{"parent_model", "parent_effort"} {
		if value, exists := args[name]; exists {
			options[name] = value
		}
	}
	return agent.Resolve(str(object(basis)["project_root"]), "sdd-apply."+kind, options)
}
