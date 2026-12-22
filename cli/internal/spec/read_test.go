package spec

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadBeforeFirstDocument(t *testing.T) {
	spec, err := readSpec(nil, "")
	if err != nil || spec.Sections == nil || len(spec.Sections)+len(spec.Warnings) != 0 {
		t.Fatalf("expected empty draft, got %+v, %v", spec, err)
	}
	content := map[string][]byte{journalPath: []byte(firstEvent), "spec.md": []byte("  \n")}
	spec, err = readSpec(content, "")
	if err != nil || len(spec.Sections) != 0 || spec.EventCount != 1 || len(spec.History) != 0 {
		t.Fatalf("unlinked journal must not populate an empty draft, got %+v, %v", spec, err)
	}
	content["spec.md"] = []byte{0xff}
	if _, err := readSpec(content, ""); err == nil {
		t.Fatal("malformed document treated as a missing draft")
	}
}

func TestReadOnlyLinksExistingTargets(t *testing.T) {
	content := example()
	content["spec.md"] = []byte("## REQ-export. Export\n\nSee `TASK-file`, `TASK-email` and `J-1`.\n\n" +
		eventLinks + "- `AC-1` See `DEC-file`, `TASK-file`, `AC-export-3` and `J-1`.\n" +
		"- `AC-3` Keep `TASK-export`, `AC-export-2`, `J-2` and `REQ-other`.\n\n" + retired)
	content["design.md"] = []byte(design)
	content["tasks.md"] = []byte(plan)
	mustCheck(t, content, "plan")
	view, err := readSpec(content, "")
	if err != nil {
		t.Fatal(err)
	}
	req := view.Sections[0]
	if req.Summary != "See [TASK-file](#TASK-file), `TASK-email` and [J-1](#J-1)." ||
		req.Parts[0].Markdown != req.Summary ||
		req.Parts[1].Markdown != "See [DEC-file](#DEC-file), [TASK-file](#TASK-file), [AC-export-3](#AC-export-3) and [J-1](#J-1)." ||
		req.Parts[2].Markdown != "Keep `TASK-export`, `AC-export-2`, `J-2` and `REQ-other`." {
		t.Fatalf("wrong destinations: %+v", req)
	}
	delete(content, journalPath)
	delete(content, "tasks.md")
	view, err = readSpec(content, "")
	if err != nil || view.Sections[0].Summary != "See `TASK-file`, `TASK-email` and `J-1`." {
		t.Fatalf("created links to missing documents: %+v, %v", view, err)
	}
}

func TestReadIllustrationIsSeparateFromPlan(t *testing.T) {
	const title = "Иллюстративный пример из учебного плана"
	const path = "../../../skills/sdd-spec/templates/split/tasks.md#task-file"
	content := example()
	quote := "> **" + title + "**\n>\n> `TASK-file`, `J-1`, `AC-export-1`, `AC-demo-1`.\n" +
		"> [`TASK-file`](" + path + ")\n>\n> ## TASK-demo. Example\n>\n> - `AC-1` Ignored.\n\n"
	doc := string(content["spec.md"]) + "\n" + quote + "Continue with `TASK-file`.\n"
	content["spec.md"] = []byte(strings.ReplaceAll(doc, "\n", "\r\n"))
	report := mustCheck(t, content, "plan")
	view, err := readSpec(content, "")
	if err != nil || len(report.Tasks) != 1 || len(view.Sections) != 3 {
		t.Fatalf("example changed plan: %+v, %v", view, err)
	}
	parts := view.Sections[2].Parts
	if len(parts) != 3 || parts[1].Example != title || parts[1].Acceptance != "" ||
		!strings.HasPrefix(parts[1].Markdown, "`TASK-file`, `J-1`, `AC-export-1`, `AC-demo-1`.") ||
		!strings.Contains(parts[1].Markdown, "[`TASK-file` ↗ `skills/sdd-spec/templates/split/tasks.md`]("+path+")") ||
		!strings.HasSuffix(parts[1].Markdown, "- `AC-1` Ignored.") ||
		parts[2].Markdown != "Continue with [TASK-file](#TASK-file)." {
		t.Fatalf("unexpected parts: %+v", parts)
	}
}

func TestReadMarksExternalLinksWithoutChangingTheirTargets(t *testing.T) {
	content := map[string][]byte{"spec.md": []byte(
		"# One\n\n[Local](./design.md#dec-file) [event](state/journal.jsonl#J-1) [other][ref]\n\n" +
			"[`DEC-file`](https://example.org/a_(b)#section) <https://example.org/x>\n\n" +
			"`[example](other.md)`\n\n```md\n[demo](other.md)\n```\n\n" +
			"# Two\n\n[ref]: ../other/design.md#dec-file\n"), "design.md": []byte(design), journalPath: []byte(firstEvent)}
	view, err := readSpec(content, "")
	if err != nil {
		t.Fatal(err)
	}
	got := view.Sections[0].Parts[0].Markdown
	want := "[Local](./design.md#dec-file) [event](state/journal.jsonl#J-1) [other ↗ `../other/design.md`](<../other/design.md#dec-file>)\n\n" +
		"[`DEC-file` ↗ `example.org`](https://example.org/a_(b)#section) ↗ <https://example.org/x>\n\n" +
		"`[example](other.md)`\n\n```md\n[demo](other.md)\n```"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReadSectionsAndCoverage(t *testing.T) {
	for _, split := range []bool{false, true} {
		content := example()
		intro := "# Заказы\n\n[Скачать](#req-export-add-export)\n\n" +
			"> ## REQ-fake. Example\n> - `AC-export-1` Example\n\n" +
			"````md\n" + requirement + active + "````\n\n"
		req := exportIntro + "### Ответ\n\n" + eventLinks + active + retired
		tasks := strings.Replace(plan, "Update the writer.", "See `AC-export-3`, `DEC-file` and [`J-1`](#example).", 1)
		tasks = strings.ReplaceAll(tasks, "```", "~~~") + "\nKeep this paragraph.\n"
		content["spec.md"] = []byte(intro + req)
		if split {
			content["design.md"] = []byte(design)
			content["tasks.md"] = []byte(tasks)
		} else {
			content["spec.md"] = append(content["spec.md"], []byte(design+tasks)...)
		}
		content["context.md"] = []byte(requirement + active)
		report := mustCheck(t, content, "plan")
		spec, err := readSpec(content, "J-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(spec.Sections) != 5 || spec.Sections[0].Title != "Заказы" || spec.Sections[4].ID != "" {
			t.Fatalf("unexpected sections: %+v", spec.Sections)
		}
		r := spec.Sections[1]
		if r.ID != "REQ-export" || len(r.Parts) != 4 || len(r.Anchors) != 1 ||
			r.Parts[1].Markdown != "Returns all rows." || r.Parts[3].Acceptance != "" ||
			!strings.Contains(r.Parts[3].Markdown, "Удалённые критерии") ||
			!reflect.DeepEqual([]string{r.Parts[1].Acceptance, r.Parts[2].Acceptance}, report.Requirements[r.ID].Criteria) {
			t.Fatalf("wrong active criteria: %+v", r)
		}
		task := spec.Sections[3]
		if !reflect.DeepEqual(task.Task, &report.Tasks[0]) || len(task.Parts) != 2 ||
			task.Parts[0].Markdown != "See [AC-export-3](#AC-export-3), [DEC-file](#DEC-file) and [`J-1`](#example)." ||
			task.Parts[1].Markdown != "Keep this paragraph." {
			t.Fatalf("task body or coverage lost: %+v", task)
		}
		if len(spec.History) != 1 || spec.History[0].Answer != "All" ||
			r.Basis.Events[0] != "J-1" || len(spec.Warnings) > 0 {
			t.Fatalf("lost decision: %+v", spec)
		}
	}
}

func TestReadLinksWithoutProcessFiles(t *testing.T) {
	const sample = "```yaml\nevents: [J-42]\n```\n\n> ```yaml trace\n> events: [J-43]\n> ```\n\n"
	const links = "~~~yaml trace\nevents: [J-1]\ndecisions: [DEC-file]\nscenarios: {All: [AC-export-1]}\n~~~\n\n"
	content := example()
	content["spec.md"] = []byte(strings.ReplaceAll(exportIntro+sample+links+"After.\n\n"+active+plan, "\n", "\r\n"))
	content["design.md"] = []byte(design)
	content["context.md"] = []byte(requirement)
	report := mustCheck(t, content, "plan")
	delete(content, statePath)
	delete(content, journalPath)
	view, err := readSpec(content, "")
	if err != nil || len(view.Sections) != 4 || view.State != nil || len(view.Warnings) > 0 {
		t.Fatalf("reading Markdown alone: %+v, %v", view, err)
	}
	req, task, dec, context := view.Sections[0], view.Sections[1], view.Sections[2], view.Sections[3]
	want := &basis{Events: []string{"J-1"}, Decisions: []string{"DEC-file"}, Scenarios: map[string][]string{"All": {"AC-export-1"}}}
	if !reflect.DeepEqual(req.Basis, want) || !reflect.DeepEqual(req.Basis.Decisions, report.Requirements[req.ID].Decisions) ||
		!reflect.DeepEqual(dec.Basis, &basis{Sources: []string{"writer.go"}, Changes: changes{"modules": {"modified": {"writer"}}}}) ||
		!reflect.DeepEqual(task.Task, &report.Tasks[0]) {
		t.Fatalf("missing section links: %+v", view.Sections)
	}
	if len(req.Parts) != 4 || !strings.Contains(req.Parts[0].Markdown, "J-42") || !strings.Contains(req.Parts[0].Markdown, "J-43") ||
		strings.Contains(req.Parts[0].Markdown, "J-1") || req.Parts[1].Markdown != "After." || req.Parts[2].Acceptance != "AC-export-1" ||
		context.Basis != nil || !strings.Contains(context.Parts[0].Markdown, "yaml trace") {
		t.Fatalf("example, metadata or criteria in wrong part: %+v", view.Sections)
	}
}

func TestReadDraftWithoutMisleadingHistory(t *testing.T) {
	content := map[string][]byte{"spec.md": []byte("Заказы\r\n======\r\n\r\nТекст\r\n\r\n" +
		requirement + "- `AC-1` Один\n  результат.\n\n## REQ-date-range. Период\n\n- `AC-1` Другой.")}
	spec, err := readSpec(content, "")
	if err != nil || len(spec.Sections) != 3 || spec.Sections[0].Parts[0].Markdown != "Текст" ||
		spec.Sections[1].Parts[1].Acceptance != "AC-export-1" ||
		!strings.Contains(spec.Sections[1].Parts[1].Markdown, "результат.") ||
		spec.Sections[2].Parts[0].Acceptance != "AC-date-range-1" {
		t.Fatalf("reading draft: %+v %v", spec, err)
	}
	content[statePath] = []byte(strings.Replace(snapshot, "last_event: J-1", "last_event: J-2", 1))
	content[journalPath] = []byte(firstEvent)
	spec, err = readSpec(content, "J-1")
	if err != nil || len(spec.Warnings) != 1 || len(spec.History) != 1 {
		t.Fatalf("expected a visible discrepancy: %+v %v", spec, err)
	}
	content[journalPath] = append(content[journalPath], '{')
	spec, err = readSpec(content, "J-1")
	if err != nil || len(spec.Warnings) != 1 || len(spec.History) != 0 || spec.EventCount != 0 || len(spec.Sections) != 3 {
		t.Fatalf("incomplete journal: %+v %v", spec, err)
	}
}

func TestReadLinkedHistory(t *testing.T) {
	content := example()
	content[statePath] = []byte(strings.NewReplacer(
		"last_event: J-1", "last_event: J-7",
		"open_questions: {}", "open_questions: {Q-2: 'How?'}",
	).Replace(snapshot))
	content[journalPath] = []byte(firstEvent + `{"id":"J-2","type":"revision","actor":"user","recorded_by":"orchestrator","question_id":"Q-2","context":"Split?","answer":"Yes","decision":"First part","supersedes":"J-1"}
{"id":"J-3","type":"note","actor":"architect","recorded_by":"orchestrator","context":"Unrelated"}
{"id":"J-4","type":"revision","actor":"user","recorded_by":"orchestrator","question_id":"Q-3","context":"Other?","answer":"You decide","decision":"Delegate","delegates":["Q-4"],"scope":"Second part","supersedes":"J-1"}
{"id":"J-5","type":"decision","actor":"architect","recorded_by":"orchestrator","question_id":"Q-4","context":"How?","decision":"Reuse","reason":"Simpler","scope":"File"}
{"id":"J-6","type":"cancellation","actor":"user","recorded_by":"orchestrator","question_id":"Q-5","context":"Keep?","answer":"No","decision":"Drop","supersedes":"J-5"}
{"id":"J-7","type":"note","actor":"orchestrator","recorded_by":"orchestrator","question_id":"Q-2","context":"Follow-up"}
`)
	spec, err := readSpec(content, "")
	if err != nil || len(spec.Warnings) != 0 || spec.EventCount != 7 || len(spec.History) != 0 ||
		!reflect.DeepEqual(spec.QuestionEvents, map[string]string{"Q-2": "J-7"}) {
		t.Fatalf("expected only links for open questions, got %+v, %v", spec, err)
	}
	chain := []string{"J-1", "J-2", "J-4", "J-5", "J-6", "J-7"}
	for start, want := range map[string][]string{"J-7": chain, "J-6": chain, "J-4": chain, "J-3": {"J-3"}, "J-9": nil} {
		spec, err := readSpec(content, start)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, event := range spec.History {
			got = append(got, event.ID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("history of %s: got %v, want %v", start, got, want)
		}
	}
}
