package spec

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

const firstEvent = `{"id":"J-1","type":"decision","actor":"user","question_id":"Q-1","context":"Which rows?","answer":"All","decision":"Export all rows."}` + "\n"

const eventLinks = "```yaml trace\nevents: [J-1]\n```\n\n"
const exportIntro = "## REQ-export. Add export\n\nExport all rows or explain the error.\n\n"
const requirement = exportIntro + eventLinks
const active = "- `AC-1` Returns all rows.\n- `AC-3` Reports invalid dates.\n\n"
const retired = "Удалённые критерии — `AC-2`, `AC-4`.\n\n"
const fileChanges = "changes: {modules: {modified: [writer]}}\n"
const design = "## DEC-file. Write a file\n\nReuse the existing writer.\n\n```yaml trace\nsources: [writer.go]\n" + fileChanges + "```\n\n"
const plan = "## TASK-file. Export orders\n\nUpdate the writer.\n\n```yaml\n" + `covers: [AC-export-1, AC-export-3]
depends_on: []
` + "```\n"

func example() map[string][]byte {
	return map[string][]byte{
		"spec.md":   []byte(requirement + active + retired + design + plan),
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

func TestJournalReferencesBelongInTrace(t *testing.T) {
	content := example()
	content["spec.md"] = []byte("# По J-28 и J-29\n\n" + requirement +
		"- `AC-1` См. `J-1`.\n- `AC-3` [J-7](#REQ-export)\n")
	content["design.md"] = []byte(design + "| Область | Решение |\n|---|---|\n| Сайт | (J-10) |\n")
	content["tasks.md"] = []byte("[Выбор](#J-1) и\r\n[ответ][link]\r\n[основание](decisions.jsonl#L3)\n\n" + plan +
		"\n> По **J-4**.\n\n[link]: ./decisions.jsonl#J-2\n")
	for _, stage := range []string{"brief", "plan"} {
		_, err := checkBundle(content, stage)
		for _, want := range []string{"yaml trace", "events", "spec.md:1", "J-28", "J-29",
			"spec.md:11: J-1", "J-7", "design.md:12: J-10", "tasks.md:1: J-1",
			"tasks.md:2: J-2", "tasks.md:3: decisions.jsonl#L3", "J-4"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("expected %q at %s, got %v", want, stage, err)
			}
		}
	}

	content = example()
	content["spec.md"] = append(content["spec.md"], []byte("\nСерии OBJ-1, J-23a. [Выбор](#REQ-export)\n\n"+
		"[Справка](https://example.org/#J-1) <https://example.org/J-17> [Пример](../other/decisions.jsonl#J-1)\n\n"+
		"```json\n{\"id\": \"J-2\"}\n```\n\n    J-3\n\n"+
		"> **Иллюстративный пример из учебного проекта**\n>\n> По J-4 и [ответу](#J-1).\n")...)
	content["context.md"] = []byte("История исследования по J-1.")
	if got := mustCheck(t, content, "plan").ByEvent; !reflect.DeepEqual(got, map[string][]string{"J-1": {"REQ-export"}}) {
		t.Fatalf("unexpected journal links: %v", got)
	}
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
	other := "## REQ-other. Another section\n\nKeep the totals.\n\n" + eventLinks + "- `AC-1` Another result.\n\n"
	renamed := strings.Replace(requirement, "Add export", "Export every order", 1) + active + retired
	for _, spec := range []string{other + renamed, renamed + other} {
		content["spec.md"] = []byte("````markdown\n" + other + "````\n\n" + spec)
		result := mustCheck(t, content, "acceptance")
		if result.NextAcceptance["REQ-export"] != "AC-5" || result.NextAcceptance["REQ-other"] != "AC-2" ||
			!slices.Equal(result.ByEvent["J-1"], []string{"REQ-export", "REQ-other"}) {
			t.Fatalf("moved references: %+v", result)
		}
	}
}

func TestRequirementTreeAndCoverage(t *testing.T) {
	const report = "## REQ-report. Report\n\nImport a file without\nmanual editing.\n\n" +
		"```yaml trace\nevents: [J-1]\ndecisions: [DEC-file]\nscenarios: {Import: [AC-report-1]}\n```\n\n"
	const whole = "- `AC-1` The import succeeds.\n\n"
	const details = "#### REQ-export. Orders\n\nInclude all permitted orders.\n\n" + eventLinks + active + retired +
		"### Dates\n\n#### REQ-format. Dates in CSV\n\nUse the import format.\n\n" +
		"```yaml trace\nsources: [import.go]\n```\n\n- `AC-1` ISO dates.\n\n"
	const email = "## REQ-mail. Stop sending mail\n\nUsers download the file from `REQ-report`.\n\n" +
		"```yaml trace\nevents: [J-1]\ndepends_on: [REQ-report]\n```\n\n- `AC-1` No copy.\n\n"
	content := example()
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
	view, err := readSpec(content, nil)
	if err != nil || view.Sections[0].Summary != "Import a file without\nmanual editing." ||
		view.Sections[4].Summary != "Users download the file from [REQ-report](#REQ-report)." ||
		!slices.Equal(view.Sections[4].Basis.DependsOn, []string{"REQ-report"}) {
		t.Fatalf("requirement summary or dependency: %+v, %v", view, err)
	}
	content["spec.md"] = []byte(body + design + strings.ReplaceAll(fullPlan, ", AC-report-1", ""))
	expectError(t, content, "plan", "no task covers AC-report-1")
	content["spec.md"] = []byte(strings.Replace(body+design, "AC-report-1", "AC-export-1", 1))
	expectError(t, content, "acceptance", "invalid criterion AC-export-1")
}

func TestRequirementsKeepTheirOwnSummaryAndCriteria(t *testing.T) {
	content := example()
	const child = "### REQ-key. Key\n\nA unique key.\n\n" + eventLinks
	content["spec.md"] = []byte("## REQ-export. Orders\n\n" + child + active)
	mustCheck(t, content, "brief")
	expectError(t, content, "requirements", "REQ-export: start")
	view, err := readSpec(content, nil)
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
	const jobLinks = "```yaml trace\nevents: [J-1]\nchanges: {modules: {added: [jobs]}}\n```\n\n"
	const choices = "## Design\n\n### DEC-jobs. Background jobs\n\nRun in the background.\n\n" + jobLinks +
		"#### Cost\n\nAn extra worker.\n\n##### DEC-retry. Retries\n\n" +
		"Retry if the worker\nloses its lease.\n\nAt most three times.\n\n" +
		"```yaml trace\nsources: [worker.go]\nchanges: {reliability: {added: [retries]}}\n```\n\n" +
		"### DEC-file. Store the file\n\nKeep a single result.\n\n" + jobLinks +
		"#### DEC-publish. Publish once\n\nAttempts from `DEC-retry` may overlap.\n\n" +
		"```yaml trace\nsources: [writer.go]\ndepends_on: [DEC-retry]\n" + fileChanges + "```\n\n" +
		"##### DEC-key. Unique key\n\nKeep the first key.\n\n" + jobLinks + "#### Alternatives\n\nUse content IDs.\n\n" +
		"##### DEC-clean. Cleanup\n\nDelete the extra files. See `DEC-retry`.\n\n" + jobLinks
	for _, file := range []string{"design.md", "spec.md"} {
		content := example()
		content["spec.md"] = []byte(strings.Replace(requirement, "[J-1]", "[J-1]\ndecisions: [DEC-file]", 1) + active)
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
		view, err := readSpec(content, nil)
		if err != nil {
			t.Fatal(err)
		}
		sections := map[string]section{}
		for _, section := range view.Sections {
			sections[section.ID] = section
		}
		if sections["DEC-retry"].Summary != "Retry if the worker\nloses its lease." ||
			sections["DEC-publish"].Summary != "Attempts from [DEC-retry](#DEC-retry) may overlap." ||
			!slices.Equal(sections["DEC-publish"].Basis.DependsOn, []string{"DEC-retry"}) {
			t.Fatalf("%s: missing summary or dependency: %+v", file, view)
		}
	}
}

func TestInvalidTraceBlocks(t *testing.T) {
	for _, tc := range []struct{ doc, want string }{
		{"# Brief\n\n" + eventLinks, "place yaml trace"},
		{plan + eventLinks, "place yaml trace"},
		{requirement + "### More\n\n" + eventLinks, "duplicate yaml trace"},
		{design + eventLinks, "duplicate yaml trace"},
		{strings.Replace(requirement, "events:", "event:", 1), "field event"},
		{strings.Replace(requirement, "[J-1]", "[Q-1]", 1), "invalid event"},
		{strings.Replace(design, "writer.go", "''", 1), "empty source"},
		{strings.Replace(design, "sources:", "decisions:", 1), "belong to requirements"},
		{strings.Replace(design, "sources: [writer.go]", "scenarios: {}", 1), "belong to requirements"},
		{exportIntro + "```yaml trace\n```\n", "yaml trace"},
		{exportIntro + "```yaml trace\nevents: [\n```\n", "yaml trace"},
		{exportIntro + "```yaml trace\nevents: [J-1]\n---\nsources: [code]\n```\n", "one YAML document"},
	} {
		content := example()
		content["spec.md"] = []byte(tc.doc)
		expectError(t, content, "brief", tc.want)
		view, err := readSpec(content, nil)
		if err != nil || len(view.Warnings) != 1 || !strings.Contains(view.Warnings[0], tc.want) ||
			len(view.Sections) == 0 || view.Sections[0].Basis != nil {
			t.Fatalf("draft with %q: %+v, %v", tc.doc, view, err)
		}
	}
	content := example()
	content["spec.md"] = []byte(exportIntro + "```yaml\nevents: [J-1]\n```\n")
	expectError(t, content, "requirements", "missing basis")
	content["spec.md"] = []byte(strings.Replace(requirement, "events: [J-1]", "decisions: [DEC-absent]", 1))
	expectError(t, content, "brief", "invalid decision link")
}

func TestInvalidDependenciesInTrace(t *testing.T) {
	content := example()
	setLinks := func(edges map[string]string) {
		var doc strings.Builder
		for _, id := range []string{"REQ-export", "REQ-key", "REQ-mail", "DEC-file", "DEC-key", "DEC-job"} {
			if strings.HasSuffix(id, "-key") {
				doc.WriteString("#")
			}
			doc.WriteString("## " + id + ". Title\n\n")
			if refs := edges[id]; refs != "" {
				doc.WriteString("```yaml trace\ndepends_on: [" + refs + "]\n```\n\n")
			}
		}
		content["spec.md"] = []byte(doc.String())
	}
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
		setLinks(map[string]string{tc.from: tc.to})
		expectError(t, content, "brief", tc.want)
	}
	for _, ref := range []string{"DEC-file", "DEC-key"} {
		setLinks(map[string]string{"DEC-file": "DEC-job", "DEC-job": ref})
		expectError(t, content, "brief", "cycle")
	}
	for _, ref := range []string{"REQ-export", "REQ-key"} {
		setLinks(map[string]string{"REQ-export": "REQ-mail", "REQ-mail": ref})
		expectError(t, content, "brief", "cycle")
	}
}

func TestUnfinishedDecisionDoesNotBorrowSummary(t *testing.T) {
	content := example()
	content["spec.md"] = []byte(requirement + active + "## DEC-file. File\n\n### DEC-key. Key\n\nUnique.\n")
	mustCheck(t, content, "acceptance")
	expectError(t, content, "design", "DEC-file: start")
	view, err := readSpec(content, nil)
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
	mustCheck(t, content, "brief")
	expectError(t, content, "requirements", "REQ-")
	content["spec.md"] = []byte(exportIntro)
	expectError(t, content, "requirements", "basis")
	partial := strings.Replace(requirement, "[J-1]", "[J-1]\nscenarios: {Success: [], Failure: []}", 1)
	content["spec.md"] = []byte(partial)
	mustCheck(t, content, "requirements")
	partial = strings.Replace(partial, "Success: []", "Success: [AC-export-1]", 1)
	content["spec.md"] = []byte(partial + "- `AC-1` Success.\n")
	mustCheck(t, content, "requirements")
	expectError(t, content, "acceptance", "Failure")
	content["spec.md"] = []byte(strings.Replace(partial, "Failure: []", "Failure: [AC-export-3]", 1) + active)
	mustCheck(t, content, "acceptance")
	expectError(t, content, "design", "DEC-")
	content["spec.md"] = append(content["spec.md"], design...)
	mustCheck(t, content, "design")
	expectError(t, content, "plan", "TASK-")
	content["spec.md"] = []byte(requirement + retired)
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
		{"covers: [AC-export-1, AC-export-3]", "covers: []", "expected covers"},
		{"depends_on: []", "", "depends_on"},
		{", AC-export-3", "", "no task covers"},
		{"depends_on: []", "depends_on: [TASK-missing]", "dependency"},
		{"depends_on: []", "depends_on: [TASK-file]", "cycle"},
		{design, design + design, "duplicate"},
		{plan, plan + plan, "duplicate"},
		{"depends_on:", "extra_field:", "extra_field"},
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

func TestInvariantsInCheckedPlan(t *testing.T) {
	const inv = "INV-export-access"
	const title = "## " + inv + ". Export access\n\n"
	const rule = "Every export contains only rows of the current account."
	const label = "**Контрпримеры**\n\n"
	const cases = "- The export contains another account's row.\n- A retry returns\n  a foreign file `A  B.csv`.\n\n"
	const trace = "```yaml trace\nsources: [access.go]\ndecisions: [DEC-file]\n```\n\n"
	const section = title + rule + "\n\n" + trace + label + cases
	content := example()
	req := strings.Replace(requirement, "[J-1]", "[J-1]\ndepends_on: ["+inv+"]", 1)
	source := req + active + section + design + strings.Replace(plan, "AC-export-3]", "AC-export-3, "+inv+"]", 1)
	content["spec.md"] = []byte(source)
	rep := mustCheck(t, content, "plan")
	entry := rep.Requirements[inv]
	if entry == nil || entry.Parent != "" || len(entry.Criteria) != 0 || !slices.Equal(entry.Dependents, []string{"REQ-export"}) ||
		!slices.Equal(entry.Decisions, []string{"DEC-file"}) || !slices.Equal(rep.BySource["access.go"], []string{inv}) ||
		rep.NextAcceptance[inv] != "" || rep.NextAcceptance["REQ-export"] != "AC-4" {
		t.Fatalf("incorrect invariant trace: %+v", rep)
	}
	view, err := readSpec(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	index := view.planSources()
	if index.CriterionOwners[inv] != inv || index.Requirements[inv] != "Export access" || index.CriterionOwners["AC-export-1"] != "REQ-export" {
		t.Fatalf("wrong sources: %+v", index)
	}
	p, err := extractPlan(content)
	if err != nil || p.Criteria[inv] != rule ||
		!slices.Equal(p.Counterexamples[inv], []string{"The export contains another account's row.", "A retry returns a foreign file `A  B.csv`."}) {
		t.Fatalf("incomplete handoff: %+v, %v", p, err)
	}
	const project = "# " + inv + ". Access\n\n" + rule + "\n\n" + label + cases
	if err := p.CheckInvariant(inv, []byte(project)); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		strings.Replace(project, inv, "INV-other", 1), strings.Replace(project, rule, "All rows.", 1),
		strings.Replace(project, cases, "- Different.\n", 1), project + "Unreviewed exception.", "# " + inv + ". Missing",
	} {
		if err := p.CheckInvariant(inv, []byte(invalid)); err == nil {
			t.Fatalf("accepted a different rule: %s", invalid)
		}
	}
	for _, tc := range []struct{ old, replacement, want string }{
		{title, "#" + title, "separate"},
		{title, section + title, "duplicate"},
		{rule, "", "summary"},
		{trace, "", "missing basis"},
		{trace, strings.Replace(trace, "decisions:", "models: [Orders, Orders]\ndecisions:", 1), "duplicate model"},
		{trace, strings.Replace(trace, "decisions:", "models: [../Orders]\ndecisions:", 1), "invalid"},
		{req, strings.Replace(req, "events:", "models: [Orders]\nevents:", 1), "models belong"},
		{trace, strings.Replace(trace, "decisions:", "depends_on: [REQ-export]\ndecisions:", 1), "cycle"},
		{trace, trace + "- `AC-1` Misplaced.\n\n", "local"},
		{active, "", "no active AC"},
		{label, "", "counterexamples"},
		{cases, "", "counterexample"},
		{cases, "-\n\n", "counterexample"},
		{cases, "- Same.\n- Same.\n\n", "counterexample"},
		{cases, cases + label + cases, "duplicate"},
		{cases, "- `AC-1` misplaced.\n\n", "counterexample"},
		{", " + inv, "", "no task covers " + inv},
		{", " + inv, ", INV-missing", "INV-missing"},
		{"depends_on: [" + inv, "depends_on: [INV-missing", "INV-missing"},
	} {
		content["spec.md"] = []byte(strings.Replace(source, tc.old, tc.replacement, 1))
		expectError(t, content, "plan", tc.want)
	}
	content["spec.md"] = []byte(title + rule + "\n\n" + eventLinks)
	mustCheck(t, content, "requirements")
	expectError(t, content, "acceptance", "counterexamples")
	content["spec.md"] = []byte(section + design + strings.Replace(plan, "AC-export-1, AC-export-3", inv, 1))
	mustCheck(t, content, "plan")
}

func TestOptionalTaskVerification(t *testing.T) {
	const check = "verification:\n  - criteria: [AC-export-1]\n    test_description: Compare exported rows."
	content := example()
	source := strings.Replace(string(content["spec.md"]), "depends_on: []", "depends_on: []\n"+check, 1)
	content["spec.md"] = []byte(source)
	// The other criterion is covered by the task without a prescribed check.
	report := mustCheck(t, content, "plan")
	if len(report.Tasks[0].Verification) != 1 || len(report.Tasks[0].Covers) != 2 {
		t.Fatalf("lost task details: %+v", report.Tasks)
	}
	content["spec.md"] = []byte(strings.Replace(source, "criteria: [AC-export-1]", "criteria: [AC-export-2]", 1))
	expectError(t, content, "plan", "outside covers")
	content["spec.md"] = []byte(strings.Replace(source, "Compare exported rows.", "''", 1))
	expectError(t, content, "plan", "test_description")
}

func TestStaleDecisionsAtEveryStage(t *testing.T) {
	for _, stage := range stages {
		content := example()
		content["spec.md"] = []byte(strings.Replace(string(content["spec.md"]), "[J-1]", "[J-9]", 1))
		expectError(t, content, stage, "J-9")
		for _, kind := range []string{"revision", "cancellation"} {
			content = example()
			mustCheck(t, content, stage)
			replacement := strings.NewReplacer(`"J-1"`, `"J-2"`, `"type":"decision"`, `"type":"`+kind+`","supersedes":"J-1"`).Replace(firstEvent)
			content[journalPath] = []byte(firstEvent + replacement)
			expectError(t, content, stage, "superseded")
			content["spec.md"] = []byte(strings.ReplaceAll(string(content["spec.md"]), "J-1", "J-2"))
			if kind == "cancellation" {
				expectError(t, content, stage, "missing decision")
				continue
			}
			mustCheck(t, content, stage)
			// Cancelling a replacement must not revive its predecessor.
			cancel := strings.NewReplacer(`"J-2"`, `"J-3"`, `"J-1"`, `"J-2"`, `"revision"`, `"cancellation"`).Replace(replacement)
			content[journalPath] = []byte(firstEvent + replacement + cancel)
			content["spec.md"] = example()["spec.md"]
			expectError(t, content, stage, "superseded")
		}
	}
}
