package spec

import (
	"reflect"
	"strings"
	"testing"
)

func fixtureDecisions(t *testing.T, content map[string][]byte) []*decisionEvent {
	t.Helper()
	_, decisions, err := parseProjection(content[journalPath])
	if err != nil {
		t.Fatal(err)
	}
	return decisions
}

func TestReadBeforeFirstDocument(t *testing.T) {
	spec, err := readSpec(nil, nil)
	if err != nil || spec.Sections == nil || len(spec.Sections)+len(spec.Warnings) != 0 {
		t.Fatalf("expected empty draft, got %+v, %v", spec, err)
	}
	content := map[string][]byte{journalPath: []byte(firstEvent), "spec.md": []byte("  \n")}
	spec, err = readSpec(content, fixtureDecisions(t, content))
	if err != nil || len(spec.Sections) != 0 || spec.EventCount != 1 {
		t.Fatalf("unlinked journal must not populate an empty draft, got %+v, %v", spec, err)
	}
	content["spec.md"] = []byte{0xff}
	if _, err := readSpec(content, nil); err == nil {
		t.Fatal("malformed document treated as a missing draft")
	}
}

func TestReadSummarizesOnlyLinkedDecisions(t *testing.T) {
	content := example()
	content[journalPath] = []byte(strings.Replace(firstEvent, "Export all rows.", "Выгрузить\\nвсе строки. Подробности.", 1) +
		strings.Replace(firstEvent, "J-1", "J-2", 1))
	want := map[string]string{"J-1": "Выгрузить все строки."}
	decisions := fixtureDecisions(t, content)
	view, err := readSpec(content, decisions)
	if err != nil || !reflect.DeepEqual(view.EventSummaries, want) {
		t.Fatalf("expected only the linked decision, got %+v, %v", view, err)
	}
	history := eventHistory(decisions, "J-1")
	if len(history) != 2 || history[0].Decision != "Выгрузить\nвсе строки. Подробности." || history[0].Answer != "All" {
		t.Fatalf("unexpected history: %+v", history)
	}
	if got := decisionSummary(strings.Repeat("а", 155) + " подробно"); got != strings.Repeat("а", 155)+"…" {
		t.Fatalf("caption cut inside a word: %q", got)
	}
}

func TestReadOnlyLinksExistingTargets(t *testing.T) {
	content := example()
	content["spec.md"] = []byte("## REQ-export. Export\n\nSee `TASK-file`, `TASK-email` and `J-1`.\n\n" +
		eventLinks + "- `AC-1` See `DEC-file`, `TASK-file`, `AC-export-3` and `J-1`.\n" +
		"- `AC-3` Keep `TASK-export`, `AC-export-2`, `J-2` and `REQ-other`.\n\n" + retired)
	content["design.md"] = []byte(design)
	content["tasks.md"] = []byte(plan)
	expectError(t, content, "plan", "yaml trace")
	view, err := readSpec(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := view.Sections[0]
	if req.Summary != "See [TASK-file](#TASK-file), `TASK-email` and `J-1`." ||
		req.Parts[0].Markdown != req.Summary ||
		req.Parts[1].Markdown != "See [DEC-file](#DEC-file), [TASK-file](#TASK-file), [AC-export-3](#AC-export-3) and `J-1`." ||
		req.Parts[2].Markdown != "Keep `TASK-export`, `AC-export-2`, `J-2` and `REQ-other`." {
		t.Fatalf("wrong destinations: %+v", req)
	}
	delete(content, journalPath)
	delete(content, "tasks.md")
	view, err = readSpec(content, nil)
	if err != nil || view.Sections[0].Summary != "See `TASK-file`, `TASK-email` and `J-1`." {
		t.Fatalf("created links to missing documents: %+v, %v", view, err)
	}
}

func TestReadIllustrationIsSeparateFromPlan(t *testing.T) {
	const title = "Иллюстративный пример из учебного плана"
	const path = "../../../src/skills/sdd-change/templates/split/tasks.md#task-file"
	content := example()
	quote := "> **" + title + "**\n>\n> `TASK-file`, `J-1`, `AC-export-1`, `AC-demo-1`.\n" +
		"> [`TASK-file`](" + path + ")\n>\n> ## TASK-demo. Example\n>\n> - `AC-1` Ignored.\n\n"
	doc := string(content["spec.md"]) + "\n" + quote + "Continue with `TASK-file`.\n"
	content["spec.md"] = []byte(strings.ReplaceAll(doc, "\n", "\r\n"))
	report := mustCheck(t, content, "plan")
	view, err := readSpec(content, nil)
	if err != nil || len(report.Tasks) != 1 || len(view.Sections) != 3 {
		t.Fatalf("example changed plan: %+v, %v", view, err)
	}
	parts := view.Sections[2].Parts
	if len(parts) != 3 || parts[1].Example != title || parts[1].Acceptance != "" ||
		!strings.HasPrefix(parts[1].Markdown, "`TASK-file`, `J-1`, `AC-export-1`, `AC-demo-1`.") ||
		!strings.Contains(parts[1].Markdown, "[`TASK-file`]("+path+")") ||
		!strings.HasSuffix(parts[1].Markdown, "- `AC-1` Ignored.") ||
		parts[2].Markdown != "Continue with [TASK-file](#TASK-file)." {
		t.Fatalf("unexpected parts: %+v", parts)
	}
}

func TestReadPreservesLinkCaptionsAndResolvesReferences(t *testing.T) {
	content := map[string][]byte{"spec.md": []byte(
		"# One\n\n[Local](./design.md#dec-file) [event](decisions.jsonl#J-1) [other][ref]\n\n" +
			"[`DEC-file`](https://example.org/a_(b)#section) <https://example.org/x>\n\n" +
			"`[example](other.md)`\n\n```md\n[demo](other.md)\n```\n\n" +
			"# Two\n\n[ref]: ../other/design.md#dec-file\n"), "design.md": []byte(design), journalPath: []byte(firstEvent)}
	view, err := readSpec(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := view.Sections[0].Parts[0].Markdown
	want := "[Local](./design.md#dec-file) [event](decisions.jsonl#J-1) [other](<../other/design.md#dec-file>)\n\n" +
		"[`DEC-file`](https://example.org/a_(b)#section) <https://example.org/x>\n\n" +
		"`[example](other.md)`\n\n```md\n[demo](other.md)\n```"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReadSeparatesPlainLinkCaptionsFromDestinations(t *testing.T) {
	const file = "../../../src/cli/internal/legacy/apply/inputs.go#L129-L158"
	const site = "https://example.org/docs?q=1&lang=ru#result"
	const raw = "См. [запуск](" + file + ") и [результат](" + site + ")."
	markdown, blocks := displayMarkdown(raw, nil, nil)
	if markdown != raw || len(blocks) != 1 || blockText(blocks[0]) != "См. запуск и результат." {
		t.Fatalf("unexpected captions in %q: %+v", markdown, blocks)
	}
	var links []string
	for _, run := range blocks[0].Runs {
		if run.Link != "" {
			links = append(links, run.Link)
		}
	}
	if !reflect.DeepEqual(links, []string{file, site}) {
		t.Fatalf("lost destinations: %v", links)
	}
}

func TestReadHighlightsDisplayedMarkdown(t *testing.T) {
	const intro = "🧭 [**Правило**][ref] и `REQ-order`: **ровно 2** отзыва, `review`."
	const body = "## REQ-order. Приёмка\r\n\r\n" + intro + "\r\n\r\n" +
		"- `AC-1` Оставить **`draft`** и ``a`b``, *курсив* и \\*\\*текст\\*\\*.\r\n\r\n" +
		"~~~md\n**пример** и `code`\n~~~\n\n    **тоже код**\n\n" +
		"![**рисунок**](image.png) [`ссылка`](#req-order) __конец__\n\n" +
		"## Ссылки\n\n[ref]: https://example.org/book\n"
	view, err := readSpec(map[string][]byte{"spec.md": []byte(body)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := view.Sections[0]
	visible := func(blocks []readingBlock) []textRun {
		var got []textRun
		for _, block := range blocks {
			for _, run := range block.Runs {
				if run.Link == "" && (run.Code || run.Strong || run.Italic) {
					got = append(got, run)
				}
			}
		}
		return got
	}
	if len(req.Parts) != 3 || !strings.Contains(req.Summary, "[**Правило**](<https://example.org/book>)") ||
		!strings.Contains(req.Summary, "[REQ-order](#REQ-order)") {
		t.Fatalf("wrong article: %+v", req)
	}
	wanted := []textRun{{Text: "ровно 2", Strong: true}, {Text: "review", Code: true}}
	if !reflect.DeepEqual(visible(req.SummaryBlocks), wanted) || !reflect.DeepEqual(visible(req.Parts[0].Blocks), wanted) {
		t.Fatalf("wrong summary: %+v", req.SummaryBlocks)
	}
	links := map[string]string{}
	for _, run := range req.SummaryBlocks[0].Runs {
		if run.Link != "" {
			links[run.Text] = run.Link
		}
	}
	if len(links) != 2 || links["Правило"] != "https://example.org/book" || links["REQ-order"] != "#REQ-order" {
		t.Fatalf("lost destinations: %v", links)
	}
	wantAC := []textRun{{Text: "draft", Code: true, Strong: true}, {Text: "a`b", Code: true}, {Text: "курсив", Italic: true}}
	if got := visible(req.Parts[1].Blocks); !reflect.DeepEqual(got, wantAC) {
		t.Fatalf("wrong criterion: %+v", got)
	}
	last := req.Parts[2].Blocks
	if len(last) != 3 || last[0].Code == nil || last[0].Code.Text != "**пример** и `code`" ||
		!strings.Contains(last[1].Markdown, "    **тоже код**") ||
		!reflect.DeepEqual(visible(last), []textRun{{Text: "конец", Strong: true}}) {
		t.Fatalf("wrong code or link handling: %+v", last)
	}
}

func TestReadingBlocks(t *testing.T) {
	if got := readingBlocks("~~~\n**пример** и [ссылка](#intro)\n~~~"); got != nil {
		t.Fatalf("unexpected accents: %+v", got)
	}
	raw := "3. **Шаг**\\\n   второй ряд\n4. `код` и &amp; \\*текст\\*\n\n" +
		"| Имя | Итог |\n|---|---|\n| `id` | [файл](#file) |\n| № | |\n\n" +
		"~~~md\n**пример**\n~~~\n\nПосле <b>**конец**</b>."
	blocks := readingBlocks(raw)
	if len(blocks) != 5 || blocks[0].Marker != "3." || blocks[1].Marker != "4." ||
		!reflect.DeepEqual(blocks[3].Code, &codeBlock{Language: "md", Text: "**пример**"}) {
		t.Fatalf("wrong blocks: %+v", blocks)
	}
	if blockText(blocks[0]) != "Шаг\nвторой ряд" || blockText(blocks[1]) != "код и & *текст*" || blockText(blocks[4]) != "После <b>конец</b>." {
		t.Fatalf("lost inline text: %+v", blocks)
	}
	rows := blocks[2].Rows
	if len(rows) != 3 || rows[1][0][0] != (textRun{Text: "id", Code: true}) || rows[1][1][0].Link != "#file" {
		t.Fatalf("wrong table: %+v", rows)
	}
}

func blockText(block readingBlock) string {
	var text string
	for _, r := range block.Runs {
		text += r.Text
	}
	return text
}

func TestReadFencedCode(t *testing.T) {
	const label = "Иллюстративный пример из контракта"
	const payload = "{\"change\":\"sdd-apply2\",\"status\":\"not_started\"}"
	const source = "# Пример\n\n> **" + label + "**\n>\n> Ответ сервера.\n>\n> ```json\n> " +
		payload + "\n> ```\n\n~~~go\nfunc main() {}\n~~~"
	view, err := readSpec(map[string][]byte{"spec.md": []byte(source)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	parts := view.Sections[0].Parts
	if len(parts) != 2 || parts[0].Example != label || len(parts[0].Blocks) != 2 ||
		!reflect.DeepEqual(parts[0].Blocks[1].Code, &codeBlock{"json", payload}) ||
		!reflect.DeepEqual(parts[1].Blocks, []readingBlock{{Code: &codeBlock{"go", "func main() {}"}}}) {
		t.Fatalf("lost code or example boundary: %+v", parts)
	}
	// The parser must keep literal Markdown inside a longer fence, even
	// when the next block is a draft without a closing line.
	const raw = "````md title\r\n```\r\n  ![x](img) <b>**x**</b>\r\n````\r\n" +
		"После кода.\r\n~~~yaml\r\nkey:\r\n  value: true  "
	blocks := readingBlocks(raw)
	if len(blocks) != 3 || blockText(blocks[1]) != "После кода." ||
		!reflect.DeepEqual(blocks[0].Code, &codeBlock{"md", "```\n  ![x](img) <b>**x**</b>"}) ||
		!reflect.DeepEqual(blocks[2].Code, &codeBlock{"yaml", "key:\n  value: true  "}) {
		t.Fatalf("unexpected code blocks: %+v", blocks)
	}
}

func TestReadSectionsAndCoverage(t *testing.T) {
	for _, split := range []bool{false, true} {
		content := example()
		intro := "# Заказы\n\n[Скачать](#req-export-add-export)\n\n" +
			"> ## REQ-fake. Example\n> - `AC-export-1` Example\n\n" +
			"````md\n" + requirement + active + "````\n\n"
		req := exportIntro + "### Ответ\n\n" + eventLinks + active + retired
		tasks := strings.Replace(plan, "Update the writer.", "See `AC-export-3` and [the file format](#DEC-file).", 1)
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
		spec, err := readSpec(content, fixtureDecisions(t, content))
		if err != nil {
			t.Fatal(err)
		}
		if len(spec.Sections) != 5 || spec.Sections[0].Title != "Заказы" || spec.Sections[4].ID != "" {
			t.Fatalf("unexpected sections: %+v", spec.Sections)
		}
		want := &PlanSources{
			Requirements:    map[string]string{"REQ-export": "Add export"},
			Decisions:       map[string]string{"DEC-file": "Write a file"},
			CriterionOwners: map[string]string{"AC-export-1": "REQ-export", "AC-export-3": "REQ-export"},
		}
		if got := spec.planSources(); !reflect.DeepEqual(got, want) {
			t.Fatalf("plan sources include an example or a retired criterion: %+v", got)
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
			task.Parts[0].Markdown != "See [AC-export-3](#AC-export-3) and [the file format](#DEC-file)." ||
			task.Parts[1].Markdown != "Keep this paragraph." {
			t.Fatalf("task body or coverage lost: %+v", task)
		}
		if spec.EventCount != 1 || spec.EventSummaries["J-1"] != "Export all rows." ||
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
	delete(content, journalPath)
	view, err := readSpec(content, nil)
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
	wantLinks := []sectionLinks{
		{File: "spec.md", ID: req.ID, Title: req.Title, Events: []string{"J-1"}},
		{File: "spec.md", ID: task.ID, Title: task.Title, Events: []string{}},
		{File: "design.md", ID: dec.ID, Title: dec.Title, Events: []string{}},
		{File: "context.md", Title: context.Title, Events: []string{}},
	}
	if got := view.decisionLinks().Sections; !reflect.DeepEqual(got, wantLinks) {
		t.Fatalf("examples or context counted as decision links: %+v", got)
	}
}

func TestDecisionLinksKeepDraftWarnings(t *testing.T) {
	content := map[string][]byte{
		"spec.md":   []byte(exportIntro + "```yaml trace\nevents: [J-1\n```\n"),
		"design.md": []byte(strings.Replace(design, "sources: [writer.go]", "events: [J-1, J-2]", 1)),
	}
	view, err := readSpec(content, nil)
	if err != nil {
		t.Fatal(err)
	}
	links := view.decisionLinks()
	if len(links.Warnings) != 1 || !reflect.DeepEqual(links.Warnings, view.Warnings) ||
		len(links.Sections) != 2 || !reflect.DeepEqual(links.Sections[0].Events, []string{}) ||
		!reflect.DeepEqual(links.Sections[1].Events, []string{"J-1", "J-2"}) {
		t.Fatalf("expected warning and remaining links, got %+v", links)
	}
}

func TestReadDraftWithoutMisleadingHistory(t *testing.T) {
	content := map[string][]byte{"spec.md": []byte("Заказы\r\n======\r\n\r\nТекст\r\n\r\n" +
		requirement + "- `AC-1` Один\n  результат.\n\n## REQ-date-range. Период\n\n- `AC-1` Другой.")}
	spec, err := readSpec(content, nil)
	if err != nil || len(spec.Sections) != 3 || spec.Sections[0].Parts[0].Markdown != "Текст" ||
		spec.Sections[1].Parts[1].Acceptance != "AC-export-1" ||
		!strings.Contains(spec.Sections[1].Parts[1].Markdown, "результат.") ||
		spec.Sections[2].Parts[0].Acceptance != "AC-date-range-1" {
		t.Fatalf("reading draft: %+v %v", spec, err)
	}
}

func TestReadLinkedHistory(t *testing.T) {
	content := example()
	content[journalPath] = []byte(firstEvent + `{"id":"J-2","type":"revision","actor":"user","question_id":"Q-2","context":"Split?","answer":"Yes","decision":"First part","supersedes":"J-1"}
{"id":"J-3","type":"decision","actor":"orchestrator","context":"Unrelated","decision":"New","reason":"Rule","scope":"Other"}
{"id":"J-4","type":"revision","actor":"user","question_id":"Q-3","context":"Other?","answer":"You decide","decision":"Delegate","delegates":["Q-4"],"scope":"Second part","supersedes":"J-1"}
{"id":"J-5","type":"decision","actor":"orchestrator","question_id":"Q-4","context":"How?","decision":"Reuse","reason":"Simpler","scope":"File"}
{"id":"J-6","type":"cancellation","actor":"user","question_id":"Q-5","context":"Keep?","answer":"No","decision":"Drop","supersedes":"J-5"}
{"id":"J-7","type":"decision","actor":"orchestrator","question_id":"Q-2","context":"Follow-up","decision":"Yes","reason":"Code","scope":"File"}
`)
	decisions := fixtureDecisions(t, content)
	spec, err := readSpec(content, decisions)
	if err != nil || len(spec.Warnings) != 0 || spec.EventCount != 7 ||
		spec.QuestionEvents["Q-2"] != "J-7" {
		t.Fatalf("expected latest decision per question, got %+v, %v", spec, err)
	}
	chain := []string{"J-1", "J-2", "J-4", "J-5", "J-6", "J-7"}
	for start, want := range map[string][]string{"J-7": chain, "J-6": chain, "J-4": chain, "J-3": {"J-3"}, "J-9": nil} {
		var got []string
		for _, event := range eventHistory(decisions, start) {
			got = append(got, event.ID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("history of %s: got %v, want %v", start, got, want)
		}
	}
}
