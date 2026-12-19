package spec2

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

const firstEvent = `{"id":"J-1","type":"decision","actor":"user","recorded_by":"orchestrator","question_id":"Q-1","context":"Which rows?","answer":"All","decision":"Export all rows."}` + "\n"

const snapshot = `stage: requirements
assignment: Export
progress: Scenarios ready
next_step: Check examples
open_questions: {}
last_event: J-1
trace:
  REQ-export: {events: [J-1]}
`

const requirement = "## REQ-export. Add export\n\nExport all rows or explain the error.\n\n"
const active = "- `AC-1` Returns all rows.\n- `AC-3` Reports invalid dates.\n\n"
const retired = "Удалённые критерии — `AC-2`, `AC-4`.\n\n"
const design = "## DEC-file. Write a file\n\nReuse the existing writer.\n\n"
const plan = "## TASK-file. Export orders\n\nUpdate the writer.\n\n```yaml\n" + `covers: [AC-export-1, AC-export-3]
depends_on: []
verification:
  - criteria: [AC-export-1, AC-export-3]
    test_description: Match the rows and check the date error.
` + "```\n"

func example() map[string][]byte {
	return map[string][]byte{
		"spec.md":   []byte(requirement + active + retired + design + plan),
		statePath:   []byte(snapshot + "  DEC-file: {sources: [writer.go]}\n"),
		journalPath: []byte(firstEvent),
	}
}

func expectError(t *testing.T, content map[string][]byte, stage, part string) {
	t.Helper()
	if _, err := checkBundle(content, stage); err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("expected %q at %s, got %v", part, stage, err)
	}
}

func mustCheck(t *testing.T, content map[string][]byte, stage string) *Report {
	t.Helper()
	report, err := checkBundle(content, stage)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestLayoutsAndStableIDs(t *testing.T) {
	compact := mustCheck(t, example(), "plan")
	withProse := example()
	withProse["spec.md"] = append(withProse["spec.md"], []byte("\n- `AC-export-1` Confirm the row count.\n")...)
	mustCheck(t, withProse, "plan")
	withProse["spec.md"] = append(withProse["spec.md"], []byte("\nSee `AC-export-4`.\n")...)
	expectError(t, withProse, "plan", "AC-export-4")
	if compact.NextAcceptance["REQ-export"] != "AC-5" ||
		!slices.Equal(compact.Requirements["REQ-export"], []string{"AC-export-1", "AC-export-3"}) ||
		!slices.Equal(compact.ByEvent["J-1"], []string{"REQ-export"}) {
		t.Fatalf("unexpected report: %+v", compact)
	}
	for _, split := range []string{"design", "tasks", "both"} {
		content := example()
		spec := requirement + active + retired
		if split == "tasks" {
			spec += design
		} else {
			content["design.md"] = []byte(design)
		}
		if split == "design" {
			spec += plan
		} else {
			content["tasks.md"] = []byte(plan)
		}
		content["spec.md"] = []byte(spec)
		content["context.md"] = []byte("## REQ-example. Historical observation")
		result := mustCheck(t, content, "plan")
		if !reflect.DeepEqual(compact.Tasks, result.Tasks) || !slices.Contains(result.Documents, "context.md") {
			t.Fatalf("%s: inconsistent handoff %+v", split, result)
		}
	}
	content := example()
	content[statePath] = []byte(snapshot + "  REQ-other: {events: [J-1]}\n")
	other := "## REQ-other. Another section\n\n- `AC-1` Another result.\n\n"
	renamed := strings.Replace(requirement, "Add export", "Export every order", 1) + active + retired
	for _, spec := range []string{other + renamed, renamed + other} {
		content["spec.md"] = []byte("```markdown\n" + other + "```\n\n" + spec)
		result := mustCheck(t, content, "acceptance")
		if result.NextAcceptance["REQ-export"] != "AC-5" || result.NextAcceptance["REQ-other"] != "AC-2" ||
			!slices.Equal(result.ByEvent["J-1"], []string{"REQ-export", "REQ-other"}) {
			t.Fatalf("moved references: %+v", result)
		}
	}
}

func TestDecisionTreeAndDependencies(t *testing.T) {
	const choices = "## Design\n\n### DEC-jobs. Background jobs\n\nRun in the background.\n\n" +
		"#### Cost\n\nAn extra worker.\n\n##### DEC-retry. Retries\n\n" +
		"Retry if the worker\nloses its lease.\n\nAt most three times.\n\n" +
		"### DEC-file. Store the file\n\nKeep a single result.\n\n" +
		"#### DEC-publish. Publish once\n\nAttempts from `DEC-retry` may overlap.\n\n" +
		"##### DEC-key. Unique key\n\nKeep the first key.\n\n#### Alternatives\n\nUse content IDs.\n\n" +
		"##### DEC-clean. Cleanup\n\nDelete the extra files. See `DEC-retry`.\n\n"
	const trace = `  DEC-jobs: {events: [J-1]}
  DEC-retry: {sources: [worker.go]}
  DEC-file: {events: [J-1]}
  DEC-publish: {sources: [writer.go], depends_on: [DEC-retry]}
  DEC-key: {events: [J-1]}
  DEC-clean: {events: [J-1]}
`
	for _, file := range []string{"design.md", "spec.md"} {
		content := example()
		content[statePath] = []byte(strings.Replace(snapshot, "[J-1]", "[J-1], decisions: [DEC-file]", 1) + trace)
		content["spec.md"] = []byte(requirement + active)
		content[file] = append(content[file], choices...)
		content["spec.md"] = append(content["spec.md"], plan...)
		report := mustCheck(t, content, "plan")
		want := map[string]*Decision{
			"DEC-jobs":    {Children: []string{"DEC-retry"}},
			"DEC-retry":   {Parent: "DEC-jobs", Dependents: []string{"DEC-publish"}},
			"DEC-file":    {Children: []string{"DEC-publish", "DEC-clean"}},
			"DEC-publish": {Parent: "DEC-file", DependsOn: []string{"DEC-retry"}, Children: []string{"DEC-key"}},
			"DEC-key":     {Parent: "DEC-publish"},
			"DEC-clean":   {Parent: "DEC-file"},
		}
		if !reflect.DeepEqual(report.Decisions, want) {
			t.Errorf("%s: wrong decision tree: %v", file, report.Decisions)
		}
		view, err := readSpec(content, "")
		if err != nil {
			t.Fatal(err)
		}
		summaries := map[string]string{}
		for _, section := range view.Sections {
			summaries[section.ID] = section.Summary
		}
		if summaries["DEC-retry"] != "Retry if the worker\nloses its lease." ||
			summaries["DEC-publish"] != "Attempts from [DEC-retry](#DEC-retry) may overlap." ||
			!slices.Equal(view.State.Trace["DEC-publish"].DependsOn, []string{"DEC-retry"}) {
			t.Fatalf("%s: missing summary or dependency: %+v", file, view)
		}
	}
}

func TestInvalidDecisionDependencies(t *testing.T) {
	content := example()
	content["spec.md"] = []byte(requirement + design + "### DEC-key. Key\n\nUse a unique key.\n\n## DEC-job. Job\n\nSubmit once.\n")
	for _, tc := range []struct{ from, to, want string }{
		{"REQ-export", "DEC-key", "belongs to a DEC-"},
		{"DEC-file", "REQ-export", "invalid or duplicate"},
		{"DEC-file", "DEC-file", "invalid or duplicate"},
		{"DEC-file", "DEC-job, DEC-job", "invalid or duplicate"},
		{"DEC-job", "DEC-absent", "DEC-absent"},
		{"DEC-key", "DEC-file", "parent"},
		{"DEC-file", "DEC-key", "cycle"},
	} {
		content[statePath] = []byte(strings.Split(snapshot, "trace:")[0] + "trace:\n  " + tc.from + ": {depends_on: [" + tc.to + "]}\n")
		expectError(t, content, "brief", tc.want)
	}
	for _, ref := range []string{"DEC-file", "DEC-key"} {
		content[statePath] = []byte(snapshot + "  DEC-file: {depends_on: [DEC-job]}\n  DEC-job: {depends_on: [" + ref + "]}\n")
		expectError(t, content, "brief", "cycle")
	}
}

func TestUnfinishedDecisionDoesNotBorrowSummary(t *testing.T) {
	content := example()
	content["spec.md"] = []byte(requirement + active + "## DEC-file. File\n\n### DEC-key. Key\n\nUnique.\n")
	mustCheck(t, content, "acceptance")
	expectError(t, content, "design", "DEC-file: start")
	view, err := readSpec(content, "")
	if err != nil || view.Sections[1].Summary != "" || view.Sections[2].Summary != "Unique." {
		t.Fatalf("draft: %+v, %v", view, err)
	}
}

func TestPlanReferences(t *testing.T) {
	const overview = "| Task | Criterion |\n|---|---|\n| Export | `AC-export-3` |\n\n"
	for _, file := range []string{"spec.md", "tasks.md"} {
		withPlan := func(text string) map[string][]byte {
			content := example()
			content["spec.md"] = []byte(requirement + "See `AC-1`.\n\n" + active + retired + design)
			content[file] = append(content[file], text...)
			return content
		}
		mustCheck(t, withPlan(overview+"Example AC-1\n\n```markdown\n`AC-1` and `AC-export-2`\n```\n\n"+plan), "plan")
		for _, test := range []struct{ name, text, want string }{
			{"local in table", strings.Replace(overview, "AC-export-3", "AC-1", 1) + plan, file + ": invalid reference AC-1"},
			{"removed in table", strings.Replace(overview, "AC-export-3", "AC-export-2", 1) + plan, file + ": invalid reference AC-export-2"},
			{"task title", strings.Replace(plan, "Export orders", "Export `AC-1`", 1), "TASK-file: invalid reference AC-1"},
			{"after tasks", plan + "\n## Appendix\n\nSee `AC-export-2`.\n", file + ": invalid reference AC-export-2"},
			{"overview cannot cover", overview + strings.ReplaceAll(plan, ", AC-export-3", ""), "no task covers AC-export-3"},
		} {
			t.Run(file+"/"+test.name, func(t *testing.T) {
				expectError(t, withPlan(test.text), "plan", test.want)
			})
		}
	}
}

func TestStageCompleteness(t *testing.T) {
	content := example()
	content["spec.md"] = []byte("# Export orders\n")
	content[statePath] = []byte(strings.Split(snapshot, "trace:")[0])
	mustCheck(t, content, "brief")
	expectError(t, content, "requirements", "REQ-")
	content["spec.md"] = []byte(requirement)
	expectError(t, content, "requirements", "basis")
	content[statePath] = []byte(strings.Replace(snapshot, "[J-1]", "[J-1], scenarios: {Success: [], Failure: []}", 1))
	mustCheck(t, content, "")
	content["spec.md"] = []byte(requirement + "- `AC-1` Success.\n")
	content[statePath] = []byte(strings.Replace(string(content[statePath]), "Success: []", "Success: [AC-export-1]", 1))
	mustCheck(t, content, "requirements")
	expectError(t, content, "acceptance", "Failure")
	content["spec.md"] = []byte(requirement + active)
	content[statePath] = []byte(strings.Replace(string(content[statePath]), "Failure: []", "Failure: [AC-export-3]", 1))
	mustCheck(t, content, "acceptance")
	expectError(t, content, "design", "DEC-")
	content["spec.md"] = []byte(requirement + active + design)
	content[statePath] = append(content[statePath], []byte("  DEC-file: {events: [J-1]}\n")...)
	mustCheck(t, content, "design")
	expectError(t, content, "plan", "TASK-")
	content["spec.md"] = []byte(requirement + retired)
	content[statePath] = []byte(snapshot)
	expectError(t, content, "acceptance", "no active")
	if next := mustCheck(t, content, "requirements").NextAcceptance["REQ-export"]; next != "AC-5" {
		t.Fatal(next)
	}
}

func TestInvalidLinks(t *testing.T) {
	for _, test := range []struct{ old, new, want string }{
		{"`AC-3`", "`AC-1`", "duplicate"},
		{"`AC-4`", "`AC-1`", "duplicate"},
		{"AC-export-3", "AC-3", "AC-3"},
		{"AC-export-3", "AC-export-4", "AC-export-4"},
		{"AC-export-3", "AC-other-3", "AC-other-3"},
		{"criteria: [AC-export-1, AC-export-3]", "criteria: [AC-export-1]", "no verification"},
		{"criteria: [AC-export-1, AC-export-3]", "criteria: [AC-export-2]", "outside covers"},
		{", AC-export-3", "", "no task covers"},
		{"depends_on: []", "depends_on: [TASK-missing]", "dependency"},
		{"depends_on: []", "depends_on: [TASK-file]", "cycle"},
		{design, design + design, "duplicate"},
		{plan, plan + plan, "duplicate"},
		{"test_description:", "extra_field:", "extra_field"},
	} {
		content := example()
		content["spec.md"] = []byte(strings.ReplaceAll(string(content["spec.md"]), test.old, test.new))
		expectError(t, content, "plan", test.want)
	}
	content := example()
	content["spec.md"] = []byte(strings.Replace(plan, "depends_on: []", "depends_on: [TASK-two]", 1) +
		strings.NewReplacer("TASK-file.", "TASK-two.", "depends_on: []", "depends_on: [TASK-file]").Replace(plan) +
		design + requirement + active)
	expectError(t, content, "plan", "cycle")
}

func TestStaleDecisionsAtEveryStage(t *testing.T) {
	for _, stage := range stages {
		content := example()
		content[statePath] = []byte(strings.Replace(string(content[statePath]), "[J-1]", "[J-9]", 1))
		expectError(t, content, stage, "J-9")
		for _, kind := range []string{"revision", "cancellation"} {
			content = example()
			mustCheck(t, content, stage)
			replacement := strings.NewReplacer(`"J-1"`, `"J-2"`, `"type":"decision"`, `"type":"`+kind+`","supersedes":"J-1"`).Replace(firstEvent)
			content[journalPath] = []byte(firstEvent + replacement)
			expectError(t, content, stage, "superseded")
			content[statePath] = []byte(strings.ReplaceAll(string(content[statePath]), "J-1", "J-2"))
			if kind == "cancellation" {
				expectError(t, content, stage, "missing decision")
				continue
			}
			mustCheck(t, content, stage)
			// Cancelling a replacement must not revive its predecessor.
			cancel := strings.NewReplacer(`"J-2"`, `"J-3"`, `"J-1"`, `"J-2"`, `"revision"`, `"cancellation"`).Replace(replacement)
			content[journalPath] = []byte(firstEvent + replacement + cancel)
			content[statePath] = []byte(strings.Replace(snapshot, "last_event: J-1", "last_event: J-3", 1))
			expectError(t, content, stage, "superseded")
		}
	}
}
