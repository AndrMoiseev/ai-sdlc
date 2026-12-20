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
		!slices.Equal(compact.Requirements["REQ-export"].Criteria, []string{"AC-export-1", "AC-export-3"}) ||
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
	other := "## REQ-other. Another section\n\nKeep the totals.\n\n- `AC-1` Another result.\n\n"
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

func TestRequirementTreeAndCoverage(t *testing.T) {
	const report = "## REQ-report. Report\n\nImport a file without\nmanual editing.\n\n"
	const whole = "- `AC-1` The import succeeds.\n\n"
	const details = "#### REQ-export. Orders\n\nInclude all permitted orders.\n\n" + active + retired +
		"### Dates\n\n#### REQ-format. Dates in CSV\n\nUse the import format.\n\n- `AC-1` ISO dates.\n\n"
	const email = "## REQ-mail. Stop sending mail\n\nUsers download the file from `REQ-report`.\n\n- `AC-1` No copy.\n\n"
	content := example()
	content[statePath] = []byte(snapshot + `  REQ-report: {events: [J-1], decisions: [DEC-file], scenarios: {Import: [AC-report-1]}}
  REQ-format: {sources: [import.go]}
  REQ-mail: {events: [J-1], depends_on: [REQ-report]}
  DEC-file: {sources: [writer.go]}
`)
	fullPlan := strings.ReplaceAll(plan, "AC-export-3", "AC-export-3, AC-report-1, AC-format-1, AC-mail-1")
	body := report + whole + details + email
	content["spec.md"] = []byte(body + design + fullPlan)
	result := mustCheck(t, content, "plan")
	want := map[string]*Requirement{
		"REQ-report": {Relations: Relations{Children: []string{"REQ-export", "REQ-format"}, Dependents: []string{"REQ-mail"}},
			Criteria: []string{"AC-report-1"}, Decisions: []string{"DEC-file"}},
		"REQ-export": {Relations: Relations{Parent: "REQ-report"}, Criteria: []string{"AC-export-1", "AC-export-3"}},
		"REQ-format": {Relations: Relations{Parent: "REQ-report"}, Criteria: []string{"AC-format-1"}},
		"REQ-mail":   {Relations: Relations{DependsOn: []string{"REQ-report"}}, Criteria: []string{"AC-mail-1"}},
	}
	if !reflect.DeepEqual(result.Requirements, want) || result.NextAcceptance["REQ-report"] != "AC-2" ||
		result.NextAcceptance["REQ-export"] != "AC-5" {
		t.Fatalf("wrong requirements or local numbering: %+v", result)
	}
	view, err := readSpec(content, "")
	if err != nil || view.Sections[0].Summary != "Import a file without\nmanual editing." ||
		view.Sections[4].Summary != "Users download the file from [REQ-report](#REQ-report)." ||
		!slices.Equal(view.State.Trace["REQ-mail"].DependsOn, []string{"REQ-report"}) {
		t.Fatalf("requirement summary or dependency: %+v, %v", view, err)
	}
	content["spec.md"] = []byte(body + design + strings.ReplaceAll(fullPlan, ", AC-report-1", ""))
	expectError(t, content, "plan", "no task covers AC-report-1")
	content[statePath] = []byte(strings.Replace(string(content[statePath]), "AC-report-1", "AC-export-1", 1))
	expectError(t, content, "acceptance", "invalid criterion AC-export-1")
}

func TestRequirementsKeepTheirOwnSummaryAndCriteria(t *testing.T) {
	content := example()
	content[statePath] = []byte(snapshot + "  REQ-key: {events: [J-1]}\n")
	const child = "### REQ-key. Key\n\nA unique key.\n\n"
	content["spec.md"] = []byte("## REQ-export. Orders\n\n" + child + active)
	mustCheck(t, content, "brief")
	expectError(t, content, "requirements", "REQ-export: start")
	view, err := readSpec(content, "")
	if err != nil || view.Sections[0].Summary != "" || view.Sections[1].Summary != "A unique key." {
		t.Fatalf("draft: %+v, %v", view, err)
	}
	content["spec.md"] = []byte(requirement + child + active)
	mustCheck(t, content, "requirements")
	expectError(t, content, "acceptance", "REQ-export: no active")
	content["spec.md"] = []byte(requirement + active + child)
	expectError(t, content, "acceptance", "REQ-key: no active")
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
		want := map[string]*Relations{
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

func TestInvalidDependenciesInTrace(t *testing.T) {
	content := example()
	content["spec.md"] = []byte(requirement + "### REQ-key. Unique order\n\n## REQ-mail. Notifications\n\n" +
		design + "### DEC-key. Key\n\nUse a unique key.\n\n## DEC-job. Job\n\nSubmit once.\n")
	for _, tc := range []struct{ from, to, want string }{
		{"REQ-export", "DEC-key", "invalid or duplicate"},
		{"REQ-export", "TASK-file", "invalid or duplicate"},
		{"REQ-export", "REQ-export", "invalid or duplicate"},
		{"REQ-export", "REQ-mail, REQ-mail", "invalid or duplicate"},
		{"REQ-key", "REQ-absent", "REQ-absent"},
		{"REQ-key", "REQ-export", "parent"},
		{"REQ-export", "REQ-key", "cycle"},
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
	for _, ref := range []string{"REQ-export", "REQ-key"} {
		content[statePath] = []byte(strings.Split(snapshot, "trace:")[0] +
			"trace:\n  REQ-export: {depends_on: [REQ-mail]}\n  REQ-mail: {depends_on: [" + ref + "]}\n")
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
