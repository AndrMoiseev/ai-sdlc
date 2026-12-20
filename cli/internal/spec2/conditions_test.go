package spec2

import (
	"slices"
	"strings"
	"testing"
)

const constraint = "### CON-import. Importer\n\nThe format is fixed by the client.\n\n" +
	"```yaml trace\nevents: [J-1]\nsources: [import.conf, 'context.md#дата-в-csv']\n```\n\n"
const assumption = "### ASM-order. Order\n\nThe importer may accept unsorted rows.\n\n" +
	"```yaml trace\nimpact: Sort the rows.\nverification: Import reversed rows.\n```\n\n"

func TestConditionsLinkSourcesToBothTrees(t *testing.T) {
	const links = "constraints: [CON-import]\nassumptions: [ASM-order]"
	const context = "# Research\n\n## Дата в CSV?\n\nRead import.conf.\n"
	for _, file := range []string{"spec.md", "design.md"} {
		content := example()
		content["context.md"] = []byte(context)
		doc := "## Constraints\n\n" + constraint + "## Assumptions\n\n" + assumption +
			strings.Replace(requirement, "events: [J-1]", links, 1) + active
		content["spec.md"] = []byte(doc)
		choice := strings.Replace(design, "sources: [writer.go]", links, 1)
		choice = strings.Replace(choice, "Reuse", "Given `CON-import` and `ASM-order`, reuse", 1)
		content[file] = append(content[file], choice...)
		content["spec.md"] = append(content["spec.md"], plan...)
		r := mustCheck(t, content, "plan")
		c, a := r.Constraints["CON-import"], r.Assumptions["ASM-order"]
		want := []string{"DEC-file", "REQ-export"}
		if c == nil || a == nil || !slices.Equal(c.UsedBy, want) || !slices.Equal(a.UsedBy, want) ||
			!slices.Equal(c.Events, []string{"J-1"}) || !slices.Equal(c.Sources, []string{"import.conf", "context.md#дата-в-csv"}) ||
			!slices.Equal(r.ByEvent["J-1"], []string{"CON-import"}) || !slices.Equal(r.BySource["import.conf"], []string{"CON-import"}) ||
			a.Impact != "Sort the rows." || a.Verification != "Import reversed rows." {
			t.Fatalf("missing conditions or origins: %+v", r)
		}
		for _, rel := range []*Relations{&r.Requirements["REQ-export"].Relations, r.Decisions["DEC-file"]} {
			if !slices.Equal(rel.Constraints, []string{"CON-import"}) || !slices.Equal(rel.Assumptions, []string{"ASM-order"}) ||
				rel.Parent != "" || len(rel.DependsOn) != 0 {
				t.Fatalf("%s: wrong links: %+v", file, rel)
			}
		}
		delete(content, statePath)
		delete(content, journalPath)
		view, err := readSpec(content, "")
		if err != nil || len(view.Warnings) > 0 {
			t.Fatalf("%s: %v, %+v", file, err, view)
		}
		sections := map[string]section{}
		for _, s := range view.Sections {
			sections[s.ID] = s
		}
		if sections["CON-import"].Summary != "The format is fixed by the client." ||
			sections["ASM-order"].Basis.Impact != a.Impact || len(sections["ASM-order"].Parts) != 1 ||
			!strings.Contains(sections["DEC-file"].Summary, "[CON-import](#CON-import) and [ASM-order](#ASM-order)") {
			t.Fatalf("%s: incorrect article: %+v", file, sections)
		}
	}
}

func TestConditionsInBrief(t *testing.T) {
	content := example()
	content["spec.md"] = []byte(constraint)
	expectError(t, content, "brief", "missing research source")
	content["context.md"] = []byte("```md\n## Дата в CSV\n```")
	expectError(t, content, "brief", "missing research source")
	content["context.md"] = []byte("## Дата в CSV\n\nChecked.")
	mustCheck(t, content, "brief")
	for _, tc := range []struct{ doc, want string }{
		{constraint + constraint, "duplicate CON-import"},
		{"## CON-123. Invalid", "expected a heading"},
		{"## CON-date. Date\n\n" + eventLinks, "summary paragraph"},
		{"## CON-format. Format\n\nFixed.", "events or sources"},
		{"## ASM-check. Check\n\nUnknown.", "impact and verification"},
		{strings.Replace(assumption, "Sort the rows.", "'  '", 1), "impact and verification"},
		{strings.Replace(assumption, "verification:", "other:", 1), "field other"},
		{strings.Replace(assumption, "Import reversed rows.", "''", 1), "impact and verification"},
		{strings.Replace(constraint, "J-1", "J-8", 1), "missing decision J-8"},
		{strings.Replace(constraint, "events:", "assumptions:", 1), "only requirements and decisions"},
		{strings.Replace(assumption, "impact:", "depends_on: []\nimpact:", 1), "only requirements and decisions"},
		{strings.Replace(requirement, "events:", "impact: Bad\nevents:", 1), "belong to assumptions"},
		{requirement + assumption, "separate"},
		{constraint + "#### REQ-one. First", "separate"},
		{constraint + "#" + assumption, "separate"},
		{exportIntro + "```yaml trace\nconstraints: [CON-absent]\n```", "missing constraint"},
		{exportIntro + "```yaml trace\nassumptions: [ASM-absent]\n```", "missing assumption"},
		{exportIntro + "```yaml trace\nconstraints: [ASM-order]\n```", "invalid or duplicate CON"},
		{exportIntro + "```yaml trace\nassumptions: [ASM-order, ASM-order]\n```", "invalid or duplicate ASM"},
		{exportIntro + "```yaml trace\ndepends_on: [CON-import]\n```", "invalid or duplicate REQ"},
	} {
		content["spec.md"] = []byte(tc.doc)
		expectError(t, content, "brief", tc.want)
	}
	content["spec.md"] = []byte(assumption + exportIntro + "```yaml trace\nassumptions: [ASM-order]\n```")
	expectError(t, content, "requirements", "missing basis")
	content["spec.md"] = []byte(requirement)
	content["design.md"] = []byte(constraint)
	expectError(t, content, "brief", "place CON-import in spec.md")
}

func TestConditionOrigins(t *testing.T) {
	content := example()
	const intro = "## CON-import. Importer\n\nOnly CSV is supported.\n\n"
	content["spec.md"] = []byte(intro + eventLinks)
	mustCheck(t, content, "brief")
	revision := strings.NewReplacer(`"J-1"`, `"J-2"`, `"type":"decision"`, `"type":"revision","supersedes":"J-1"`).Replace(firstEvent)
	content[journalPath] = []byte(firstEvent + revision)
	content[statePath] = []byte(strings.Replace(snapshot, "J-1", "J-2", 1))
	// A second source does not silently validate a superseded answer.
	content["context.md"] = []byte("## Date format\n\nOld.\n\n## Date format\n\nNew.")
	content["spec.md"] = []byte(intro + "```yaml trace\nevents: [J-1]\nsources: [format.conf]\n```")
	expectError(t, content, "brief", "CON-import: decision J-1 superseded by J-2")
	content["spec.md"] = []byte(intro + "```yaml trace\nsources: ['./context.md#date-format-1']\n```")
	mustCheck(t, content, "brief")
	content["context.md"] = []byte("## Date format\n\nOnly one.")
	expectError(t, content, "brief", "missing research source")
}

func TestRecheckAfterResearch(t *testing.T) {
	content := example()
	doc := assumption + strings.Replace(requirement, "events:", "assumptions: [ASM-order]\nevents:", 1)
	content["spec.md"] = []byte(doc)
	mustCheck(t, content, "requirements")
	content["spec.md"] = []byte(strings.TrimPrefix(doc, assumption))
	expectError(t, content, "requirements", "missing assumption ASM-order")
	content["spec.md"] = []byte("## CON-order. Order\n\nExternal importer requires sorting.\n\n" +
		"```yaml trace\nsources: [import.conf]\n```\n\n" +
		strings.Replace(requirement, "events:", "constraints: [CON-order]\nevents:", 1))
	r := mustCheck(t, content, "requirements")
	if len(r.Assumptions) != 0 || !slices.Equal(r.Constraints["CON-order"].UsedBy, []string{"REQ-export"}) {
		t.Fatal(r)
	}
	// A supported implementation option can justify the decision directly.
	content["context.md"] = []byte("## Reversed rows\n\nAll records imported.")
	content["spec.md"] = []byte(requirement + active +
		strings.Replace(design, "writer.go", "context.md#reversed-rows", 1))
	r = mustCheck(t, content, "design")
	if len(r.Assumptions)+len(r.Constraints) != 0 || !slices.Equal(r.BySource["context.md#reversed-rows"], []string{"DEC-file"}) {
		t.Fatal(r)
	}
}
