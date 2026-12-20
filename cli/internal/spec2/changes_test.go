package spec2

import (
	"reflect"
	"strings"
	"testing"
)

func TestChangeOverview(t *testing.T) {
	const first = "changes:\n  modules: {modified: [writer], added: [reports]}\n  api: {removed: ['GET /orders/export']}\n" +
		"  x-Интерфейс: {modified: ['Экран отчёта']}\n"
	const second = "### DEC-data. Persist reports\n\nKeep reports in the database.\n\n" +
		"```yaml trace\nevents: [J-1]\nchanges:\n  tables: {added: [reports]}\n  modules: {modified: [writer]}\n```\n\n"
	const sample = "#### Когда показывать кнопку\n\nAfter download.\n\n```yaml\nchanges: {modules: {removed: [writer]}}\n```\n\n"
	want := ChangeOverview{
		"x-Интерфейс": {"Экран отчёта": {"modified", []string{"DEC-file"}}},
		"modules":     {"reports": {"added", []string{"DEC-file"}}, "writer": {"modified", []string{"DEC-file", "DEC-data"}}},
		"tables":      {"reports": {"added", []string{"DEC-data"}}},
		"api":         {"GET /orders/export": {"removed", []string{"DEC-file"}}},
	}
	for _, file := range []string{"spec.md", "design.md"} {
		content := example()
		content["spec.md"] = []byte(requirement + active)
		content[file] = append(content[file], strings.Replace(design, fileChanges, first, 1)+sample+second...)
		content["spec.md"] = append(content["spec.md"], plan...)
		content["context.md"] = []byte(design)
		report := mustCheck(t, content, "plan")
		if !reflect.DeepEqual(report.Changes, want) {
			t.Fatalf("%s: wrong index: %#v", file, report.Changes)
		}
		delete(content, statePath)
		delete(content, journalPath)
		view, err := readSpec(content, "")
		if err != nil || len(view.Warnings) > 0 || !reflect.DeepEqual(view.Changes, want) {
			t.Fatalf("%s: %v, %+v", file, err, view)
		}
		for _, section := range view.Sections {
			if section.ID == "DEC-file" && (section.Basis.Changes["api"]["removed"][0] != "GET /orders/export" ||
				len(section.Parts) != 2 || !strings.Contains(section.Parts[1].Markdown, "Когда показывать кнопку") ||
				!strings.Contains(section.Parts[1].Markdown, "removed: [writer]")) {
				t.Fatalf("metadata and ordinary YAML mixed: %+v", section)
			}
		}
	}
}

func TestChangeValidation(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{"{}", "at least one area"},
		{"{module: {added: [orders]}}", "unknown changes area"},
		{"{x-: {added: [orders]}}", "unknown changes area"},
		{"{'x- ': {added: [orders]}}", "unknown changes area"},
		{"{modules: {}}", "expected added"},
		{"{terms: {renamed: [Report]}}", "unknown operation"},
		{"{files: {removed: []}}", "empty list"},
		{"{queues: {added: exports}}", "expected a list"},
		{"{modules: {added: ['  ']}}", "invalid object name"},
		{"{tables: {modified: [' orders']}}", "invalid object name"},
		{"{api: {modified: [false]}}", "invalid object name"},
		{"{terms: {added: [null]}}", "invalid object name"},
		{"{modules: {added: [a, a]}}", "repeated object"},
		{"{modules: {added: [a], removed: [a]}}", "repeated object"},
	} {
		content := example()
		content["spec.md"] = []byte(strings.Replace(design, fileChanges, "changes: "+tc.value+"\n", 1))
		expectError(t, content, "brief", tc.want)
		view, err := readSpec(content, "")
		if err != nil || len(view.Warnings) != 1 || view.Sections[0].Basis != nil || len(view.Changes) != 0 {
			t.Fatalf("invalid draft %s: %v, %+v", tc.value, err, view)
		}
	}
	content := example()
	for _, doc := range []string{requirement, assumption, constraint} {
		content["spec.md"] = []byte(strings.Replace(doc, "yaml trace\n", "yaml trace\n"+fileChanges, 1))
		expectError(t, content, "brief", "changes belong to decisions")
	}
	content["spec.md"] = []byte(requirement + active + strings.Replace(design, fileChanges, "", 1) + plan)
	mustCheck(t, content, "acceptance")
	for _, stage := range []string{"design", "plan"} {
		expectError(t, content, stage, "DEC-file: missing changes")
	}
}

func TestConflictingObjectChanges(t *testing.T) {
	content := example()
	other := strings.Replace(design, "DEC-file", "DEC-remove", 1)
	content["spec.md"] = []byte(requirement + active + design + strings.Replace(other, "modified", "removed", 1) + plan)
	const want = `changes.modules: conflicting operations for "writer": DEC-file modified, DEC-remove removed`
	expectError(t, content, "brief", want)
	view, err := readSpec(content, "")
	if err != nil || len(view.Warnings) != 1 || view.Warnings[0] != want || len(view.Changes) != 0 ||
		view.Sections[1].Basis == nil || view.Sections[2].Basis == nil {
		t.Fatalf("conflicting draft: %v, %+v", err, view)
	}
}
