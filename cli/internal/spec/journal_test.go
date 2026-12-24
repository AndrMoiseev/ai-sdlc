package spec

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEventContract(t *testing.T) {
	for _, data := range []string{
		`{"actor":"user","type":"decision","context":"Question","question_id":"Q-1","decision":"Lost answer"}`,
		`{"actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","scope":"Module"}`,
		`{"actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":[]}`,
		`{"actor":"orchestrator","type":"note","context":"CLI check","supersedes":"J-1"}`,
		`{"actor":"architect","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
		firstEvent + firstEvent,
	} {
		if _, err := parseEvent([]byte(data)); err == nil {
			t.Fatal(data)
		}
	}
	for _, data := range []string{
		`{"actor":"user","type":"decision","context":"Choice","question_id":"Q-1","answer":"Decide","decision":"Delegate","scope":"Order","delegates":["Q-2","Q-3"]}`,
		`{"actor":"orchestrator","type":"decision","context":"Code","decision":"Extract","reason":"Reuse","scope":"Order"}`,
		`{"actor":"orchestrator","type":"note","context":"CLI check"}`,
	} {
		if _, err := parseEvent([]byte(data)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStateContract(t *testing.T) {
	for _, bad := range []string{
		strings.Replace(snapshot, "{}", "[]", 1),
		strings.Replace(snapshot, "open_questions", "questions", 1),
		snapshot + "trace: {}\n",
		snapshot + "next_question: Q-4\n",
		snapshot + "---\nignored: true\n",
		strings.Replace(snapshot, "J-1", "5", 1),
	} {
		if _, err := readState([]byte(bad)); err == nil {
			t.Fatal(bad)
		}
	}
}

// Only actual appends and snapshot replacement expose accidental truncation,
// cross-file writes and symlink redirects. The rule combinations use memory.
func TestPersistAndResume(t *testing.T) {
	project := t.TempDir()
	request := filepath.Join(project, "request")
	run := func(command, data string) error {
		t.Helper()
		if err := os.WriteFile(request, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := execute(project, command, "orders", "", request)
		return err
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	root := filepath.Join(project, "sdd/changes/orders")
	read := func(name string) []byte {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, name))
		must(err)
		return raw
	}
	event := `{"actor":"user","type":"decision","question_id":"Q-1","context":"Which rows?","answer":"All","decision":"All rows"}`
	must(run("append-event", event))
	original := read(journalPath)
	must(run("save-state", snapshot))
	must(os.WriteFile(filepath.Join(root, "spec.md"), []byte(requirement), 0600))
	must(run("check", ""))
	must(run("save-state", strings.Replace(snapshot, "Check examples", "Await answer", 1)))
	if !bytes.Equal(original, read(journalPath)) || !bytes.Contains(read(statePath), []byte("Await answer")) {
		t.Fatal("state update affected the wrong file")
	}
	saved := read(statePath)
	if err := run("save-state", "stage: invalid"); err == nil || !bytes.Equal(saved, read(statePath)) {
		t.Fatal("invalid snapshot replaced state")
	}
	for _, kind := range []string{"revision", "cancellation"} {
		for _, link := range []string{"", `"supersedes":"J-9",`} {
			invalid := strings.Replace(event, `"type":"decision",`, `"type":"`+kind+`",`+link, 1)
			if err := run("append-event", invalid); err == nil || !bytes.Equal(read(journalPath), original) {
				t.Fatalf("%s %s changed journal or succeeded", kind, link)
			}
		}
	}
	answer := " Keep the header.\n\n" + strings.Repeat("Строки. ", 800) + "\r\n"
	var revision map[string]string
	must(json.Unmarshal([]byte(event), &revision))
	revision["type"], revision["supersedes"], revision["answer"] = "revision", "J-1", answer
	for _, decision := range []string{"Keep header", "Export all rows"} {
		revision["decision"] = decision
		raw, err := json.Marshal(revision)
		must(err)
		must(run("append-event", string(raw)))
	}
	must(run("append-event", `{"actor":"orchestrator","type":"note","context":"Ready"}`))
	raw := read(journalPath)
	lines := bytes.Split(raw, []byte("\n"))
	if !bytes.HasPrefix(raw, original) || len(lines) != 5 || !bytes.Equal(saved, read(statePath)) {
		t.Fatal("journal not append-only")
	}
	var second decisionEvent
	must(json.Unmarshal(lines[1], &second))
	if second.ID != "J-2" || second.Answer != answer || second.Actor != "user" || second.RecordedBy != "orchestrator" {
		t.Fatal("lost event identity or verbatim answer")
	}
	if err := run("check", ""); err == nil || !strings.Contains(err.Error(), "superseded") {
		t.Fatalf("stale reference: %v", err)
	}
	reconciled := strings.NewReplacer("last_event: J-1", "last_event: J-4", "open_questions: {}", "open_questions: {Q-3: 'Include date?'}\nnext_question: Q-3").Replace(snapshot)
	must(run("save-state", reconciled))
	must(os.WriteFile(filepath.Join(root, "spec.md"), []byte(strings.Replace(requirement, "[J-1]", "[J-2, J-3]", 1)), 0600))
	report, err := Check(root, "")
	must(err)
	if report.OpenQuestions["Q-3"] != "Include date?" || report.LastEvent != "J-4" {
		t.Fatal(report)
	}
	if err := run("append-event", strings.Replace(event, `"type":"decision"`, `"type":"revision","supersedes":"J-4"`, 1)); err == nil || !bytes.Equal(raw, read(journalPath)) {
		t.Fatal("accepted a note as a decision")
	}
	must(os.Symlink(root, filepath.Join(project, "sdd/changes/redirect")))
	if _, err := execute(project, "save-state", "redirect", "", request); err == nil || !strings.Contains(err.Error(), "directory") {
		t.Fatalf("redirect: %v", err)
	}
	// Only the OS can resolve a real symlink across the project boundary.
	must(os.Symlink(filepath.Dir(project), filepath.Join(root, "outside")))
	must(os.WriteFile(filepath.Join(root, "review.md"), []byte("[Outside](outside)"), 0600))
	if err := run("check", ""); err == nil || !strings.Contains(err.Error(), "review.md:1: \"outside\": link leaves the project") {
		t.Fatalf("check followed a symlink: %v", err)
	}
	if _, err := Preview(filepath.Join(root, "spec.md"), "outside"); err == nil || !strings.Contains(err.Error(), "leaves the project") {
		t.Fatalf("preview followed a symlink: %v", err)
	}
}
