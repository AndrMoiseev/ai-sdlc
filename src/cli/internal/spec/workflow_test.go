package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
)

func TestNamedRequests(t *testing.T) {
	for _, tc := range []struct{ args, body string }{
		{"start --change ../orders", "{}"}, {"start --change orders", `{"assignment":" "}`},
		{"start --change orders", `{"assignment":"new","state":{}}`}, {"start --change orders", "{} {}"},
		{"ask --change orders", `{"text":null}`},
		{"decide --change orders", `{"decisions":[{"id":"J-1"}]}`},
		{"read --change orders --events --review R-1", ""}, {"read --change orders --link spec.md", ""},
		{"read --change orders --links --event J-1", ""}, {"read --change orders --links --events", ""},
		{"read --change orders --links --review R-1", ""}, {"read --change orders --links --assignment A-1", ""},
		{"read --file spec.md --link spec.md --links", ""}, {"read --change orders --links --after 0", ""},
		{"read --file spec.md --change orders", ""}, {"read --change orders --after 0", ""},
		{"check --change orders --stage invalid", ""}, {"report --change orders", "{}"},
		{"review start --change orders", `{"request":"review","scope":"plan","findings":[]}`},
	} {
		var out bytes.Buffer
		args := strings.Fields(tc.args)
		if code := Run(args[0], "dev", args[1:], strings.NewReader(tc.body), &out, io.Discard, nil); code != 2 || !strings.Contains(out.String(), `"code":"invalid_request"`) {
			t.Errorf("%s %s: %d %s", tc.args, tc.body, code, &out)
		}
	}
}

func TestHookMetadata(t *testing.T) {
	const secret = "DO_NOT_LOG"
	for _, tc := range []struct{ event, extra, want string }{
		{"PostToolUse", `"tool_name":"Bash","tool_response":"чёт"`, `"response_bytes":6`},
		{"PostToolUse", `"tool_response":{"output":"DO_NOT_LOG","exit_code":7}`, `"exit_code":7`},
		{"UserPromptSubmit", `"prompt":"DO_NOT_LOG"`, `"message_bytes":10`},
		{"Stop", `"last_assistant_message":"DO_NOT_LOG","stop_hook_active":false`, `"stop_hook_active":false`},
		{"PostModelRequest", `"status":"completed","token_usage":{"input_tokens":12,"extra":"DO_NOT_LOG"}`, `"input_tokens":12`},
		{"PostModelRequest", `"status":"failed","error":"DO_NOT_LOG"`, `"token_usage":null`},
		{"PreCompact", `"trigger":"manual"`, `"trigger":"manual"`},
	} {
		var h codexHook
		err := json.Unmarshal([]byte(`{"tool_input":{"command":"DO_NOT_LOG"},`+tc.extra+`}`), &h)
		if err != nil {
			t.Fatal(err)
		}
		h.Name = tc.event
		got, _ := json.Marshal(h.metadata())
		if strings.Contains(string(got), secret) || !strings.Contains(string(got), tc.want) {
			t.Errorf("%s: %s", tc.event, got)
		}
	}
}

func TestArchitectAssessment(t *testing.T) {
	report := agentReport{Status: "complete", Text: "Concurrent refunds can overlap. Model the reservation.", Limitations: []string{}, Facts: []fact{{Text: "Two writers", Sources: []string{"refund.go"}}}, Gaps: []string{}}
	if err := report.validate(architectRole, nil); err != nil {
		t.Fatal(err)
	}
	report.Findings = []finding{}
	if err := report.validate(architectRole, nil); err == nil {
		t.Fatal("architect issued a review verdict")
	}
}

func TestReviewCoverage(t *testing.T) {
	commit := "same"
	v := materialVersion{Commit: &commit}
	r := &review{reviewSummary: reviewSummary{Version: v}}
	for i, lens := range lenses {
		a := &agentAssignment{ID: fmt.Sprintf("A-%d", i+1), Lens: lens, Version: &v,
			Report: &agentReport{Status: "complete", Findings: []finding{{}}}}
		r.Reports = append(r.Reports, a)
	}
	if got := r.gaps(); !reflect.DeepEqual(got, []string{"judge: no report"}) {
		t.Fatal(got)
	}
	j := judgment{IDs: []string{"A-1/1"}, Problem: "confirmed", Measure: "required", Reason: "gap", Verification: "check"}
	report := agentReport{Status: "complete", Text: "reviewed", Limitations: []string{}, Judgments: []judgment{j}}
	if report.validate(judgeRole, r) == nil {
		t.Fatal("incomplete judgment accepted as complete")
	}
	report.Judgments[0].IDs = []string{"A-1/1", "A-1/1", "A-2/1"}
	if report.validate(judgeRole, r) == nil {
		t.Fatal("duplicate finding accepted")
	}
	report.Judgments[0].IDs = []string{"A-1/1", "A-2/1"}
	if err := report.validate(judgeRole, r); err != nil {
		t.Fatal(err)
	}
	r.Reports = append(r.Reports, &agentAssignment{ID: "A-3", Report: &report, Version: &v})
	if got := r.gaps(); len(got) != 0 {
		t.Fatal(got)
	}
	r.Reports[0].Version = &materialVersion{Commit: &commit, Dirty: true}
	if len(r.gaps()) == 0 {
		t.Fatal("uncommitted inputs cannot be confirmed by Git")
	}
	r.Reports = append(r.Reports, &agentAssignment{ID: "A-4", Lens: lenses[0], Version: &v, Report: r.Reports[0].Report})
	if got := r.gaps(); !reflect.DeepEqual(got, []string{"judge: incomplete finding coverage"}) {
		t.Fatal("a replacement report needs a matching judgment", got)
	}
}

// A shared database, atomic rename failures and Git's staged/untracked state
// span CLI invocations. A mock of one file or an in-memory reducer cannot
// verify these boundaries. All Herdr calls stay behind the test adapter.
func TestPreparation(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("HOME", home)
	for _, key := range []string{"CODEX_THREAD_ID", "CODEX_TOOL_CALL_ID", "HC_TERMINAL_ID", "SDD_WORKER_ID", "SDD_PROCESS_SESSION_ID", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(key, "")
		if strings.HasPrefix(key, "GIT_") {
			os.Unsetenv(key)
		}
	}
	t.Setenv("CODEX_SESSION_ID", "author")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=a@example.org", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-q")
	var terminalWorker string
	run := func(args, body, want string) object {
		t.Helper()
		var out bytes.Buffer
		words := strings.Fields(args)
		if !strings.Contains(args, "--file") && !strings.Contains(args, "--change") {
			words = append(words, "--change", "orders")
		}
		code := Run(words[0], "dev", words[1:], strings.NewReader(body), &out, io.Discard, func(address string) (string, error) { return terminalWorker, nil })
		var reply object
		must(json.Unmarshal(out.Bytes(), &reply))
		if want == "" && code != 0 || want != "" && (code == 0 || reply["error"].(object)["code"] != want) {
			t.Fatalf("%s %s: exit %d, want %q: %s", args, body, code, want, &out)
		}
		if reply["ok"] != (code == 0) {
			t.Fatal(reply)
		}
		return reply
	}
	ok := func(args, body string) object { t.Helper(); return run(args, body, "")["result"].(object) }
	state := func() object { t.Helper(); return ok("read", "")["state"].(object) }
	events := func() []any { t.Helper(); return ok("read --events", "")["events"].([]any) }
	hook := func(name, session string) {
		t.Helper()
		must(CodexHook(strings.NewReader(fmt.Sprintf(`{"hook_event_name":%q,"session_id":%q,"turn_id":"turn","tool_use_id":"tool","prompt":"secret"}`, name, session))))
	}
	hook("UserPromptSubmit", "author")
	if ok("read", "")["history_available"] != false {
		t.Fatal("unexpected local history")
	}
	if links := ok("read --links", ""); links["state"] != nil || links["history_available"] != false || !reflect.DeepEqual(links["sections"], []any{}) {
		t.Fatal("unexpected draft", links)
	}
	if _, err := os.Stat(filepath.Join(home, ".sdd")); !os.IsNotExist(err) {
		t.Fatal("reading created local storage")
	}
	const dir = "sdd/changes/orders"
	const doc = dir + "/spec.md"
	const projection = dir + "/decisions.jsonl"
	start := ok("start", `{"assignment":"Export all orders.","decisions":[{"type":"decision","context":"Rows","decision":"All orders."}]}`)
	if start["state"].(object)["stage"] != "brief" {
		t.Fatal(start)
	}
	run("start --change other", `{"assignment":"other"}`, "conflict")
	n := len(events())
	if ok("start", "{}")["process_session_id"] != start["process_session_id"] || len(events()) != n {
		t.Fatal("start duplicated history")
	}
	if _, err := os.Stat(dir + "/state"); !os.IsNotExist(err) {
		t.Fatal("created a state directory")
	}
	if file := ok("read --file "+doc, ""); file["event_count"] != float64(1) || file["history_available"] != true {
		t.Fatal(file)
	}
	run("check", "", "check_failed")
	if state()["check"].(object)["passed"] != false {
		t.Fatal("failed check lost")
	}
	ok("ask", `{"text":"Delivery?","context":"Access"}`)
	run("progress", `{"progress":"x","next_step":"y"}`, "conflict")
	hook("Stop", "author")
	hook("UserPromptSubmit", "somebody-else")
	if last := events()[len(events())-1].(object); last["type"] != "Stop" || last["stage"] != "brief" || last["session_id"] != "author" {
		t.Fatal(last)
	}
	ok("finish", `{"status":"paused","summary":"Later","next_step":"Ask"}`)
	n = len(events())
	hook("PreToolUse", "author")
	if len(events()) != n {
		t.Fatal("hook recorded during pause")
	}
	if ok("start", "{}")["state"].(object)["status"] != "waiting" {
		t.Fatal("selected question lost")
	}
	ok("decide", `{"actor":"user","answer":"CSV","decisions":[{"type":"decision","context":"format","decision":"CSV"}]}`)
	if state()["next_question"] != "Q-1" {
		t.Fatal("unrelated answer ended the wait")
	}
	n = len(events())
	run("decide", `{"actor":"user","answer":"yes","decisions":[{"type":"decision","context":"a","decision":"b"},{"type":"revision","context":"c","decision":"d","supersedes":"J-99"}]}`, "conflict")
	if len(events()) != n {
		t.Fatal("rejected action logged partial changes")
	}
	// Force a projection failure after a successful multi-event transaction.
	must(os.Rename(projection, projection+".bak"))
	must(os.Mkdir(projection, 0700))
	reply := run("decide", `{"actor":"user","answer":"Download, discuss access later","decisions":[{"type":"decision","context":"delivery","decision":"download","question_id":"Q-1"}],"questions":[{"question_id":"Q-1","status":"partial","text":"Who?"}]}`, "projection_failed")
	if len(reply["event_ids"].([]any)) != 4 || state()["status"] != "active" || ok("read", "")["warnings"] == nil {
		t.Fatal(reply)
	}
	if links := ok("read --links", ""); links["warnings"] == nil || links["event_count"] != float64(3) {
		t.Fatal("lost projection warning or local decisions", links)
	}
	history := events()
	batch := history[n:]
	cursor := fmt.Sprintf("read --events --after %.0f", history[n-1].(object)["id"])
	if !reflect.DeepEqual(ok(cursor, "")["events"], batch) {
		t.Fatal("cursor did not return precisely the new events")
	}
	for i, e := range batch {
		if e.(object)["action_id"] != batch[0].(object)["action_id"] || e.(object)["id"] != reply["event_ids"].([]any)[i] {
			t.Fatal(batch)
		}
	}
	must(os.Remove(projection))
	run("check", "", "check_failed")
	ok("start", "{}")
	data, err := os.ReadFile(projection)
	must(err)
	if bytes.Count(data, []byte("\n")) != 3 || bytes.Contains(data, []byte("session_id")) || !bytes.Contains(data, []byte("discuss access later")) {
		t.Fatal(string(data))
	}
	must(os.Remove(projection + ".bak"))
	ok("ask", `{"question_id":"Q-1","text":"Who?","context":"Privacy"}`)
	ok("decide", `{"actor":"user","answer":"Your call","decisions":[{"type":"decision","context":"recipient","decision":"Delegate","delegates":["Q-1"],"scope":"author"}],"questions":[{"question_id":"Q-1","status":"deferred"}]}`)
	run("decide", `{"actor":"orchestrator","decisions":[{"type":"decision","context":"recipient","decision":"author","scope":"author","reason":"privacy","delegated_by":"J-3","question_id":"Q-1"}]}`, "conflict")
	ok("decide", `{"actor":"orchestrator","decisions":[{"type":"decision","context":"recipient","decision":"author","scope":"author","reason":"privacy","delegated_by":"J-4","question_id":"Q-1"}],"questions":[{"question_id":"Q-1","status":"closed","reason":"Resolved"}]}`)
	ok("decide", `{"actor":"user","answer":"XML","decisions":[{"type":"revision","context":"format","decision":"XML","supersedes":"J-2"}]}`)
	if !reflect.DeepEqual(state()["decision_ids"], []any{"J-1", "J-3", "J-4", "J-5", "J-6"}) {
		t.Fatal(state())
	}
	must(os.WriteFile(doc, example()["spec.md"], 0600))
	links := ok("read --links", "")
	if !reflect.DeepEqual(links, ok("read --file "+doc+" --links", "")) || !reflect.DeepEqual(links["state"], state()) ||
		links["event_summaries"] != nil || links["changes"] != nil || links["history_available"] != true {
		t.Fatal("inconsistent decision links", links)
	}
	sections := links["sections"].([]any)
	if len(sections) != 3 || !reflect.DeepEqual(sections[0].(object)["events"], []any{"J-1"}) ||
		!reflect.DeepEqual(sections[2].(object)["events"], []any{}) || sections[0].(object)["parts"] != nil {
		t.Fatal("expected compact links for all sections", sections)
	}
	for _, stage := range stages[1:] {
		ok("check", "")
		ok("progress", fmt.Sprintf(`{"progress":"ready","next_step":"continue","next_stage":%q}`, stage))
	}
	ok("check", "")
	git("add", "sdd")
	git("commit", "-qm", "Plan")
	t.Setenv("CODEX_SESSION_ID", "second")
	run("check", "", "conflict")
	ok("start", "{}")
	n = len(events())
	hook("PostModelRequest", "author")
	if len(events()) != n {
		t.Fatal("previous author still active")
	}
	ok("check", "")
	ok("review start", `{"request":"Review plan","scope":"All"}`)
	// Simulate the actual transport boundary, without opening any terminal.
	for i, role := range []string{reviewerRole, reviewerRole, judgeRole} {
		address := fmt.Sprintf("t%d", i+1)
		terminalWorker = "worker-" + address
		profile := agent.Profile{Name: agent.RoleProfiles()[role], CLI: "codex"}
		call := AgentAction{Role: role, Review: "R-1"}
		if role == reviewerRole {
			call.Lens = lenses[i]
		}
		project, err := filepath.EvalSymlinks(root)
		must(err)
		must(call.Request(project, terminalWorker, profile))
		t.Setenv("SDD_PROCESS_SESSION_ID", call.Session)
		t.Setenv("SDD_WORKER_ID", terminalWorker)
		hook("SessionStart", address)
		t.Setenv("SDD_PROCESS_SESSION_ID", "")
		t.Setenv("SDD_WORKER_ID", "")
		must(call.Started(address))
		send := AgentAction{}
		must(send.Before("send-assignment", terminalWorker, address, call.Session, "Inspect"))
		must(send.Observed("assignment_delivered", object{"terminal_address": address}))
		hook("PreModelRequest", address)
		if e := events()[len(events())-1].(object); e["assignment_id"] != send.Assignment || e["role"] != role {
			t.Fatal(e)
		}
		t.Setenv("HC_TERMINAL_ID", address)
		t.Setenv("CODEX_SESSION_ID", address)
		if role == reviewerRole {
			t.Setenv("HC_TERMINAL_ID", "")
			run("read --events", "", "conflict")
			run("start", "{}", "conflict")
			t.Setenv("HC_TERMINAL_ID", address)
			run("read --review R-1", "", "conflict")
			if view := ok("read --links", "")["state"].(object); view["review"] != nil || len(view["agents"].([]any)) != 0 || !reflect.DeepEqual(view, state()) {
				t.Fatal("reviewer received privileged state", view)
			}
			if i == 1 {
				run("read --assignment A-1", "", "conflict")
			}
		} else if len(ok("read --review R-1", "")["review"].(object)["reports"].([]any)) != 2 {
			t.Fatal("missing reports")
		}
		body := []string{
			`{"status":"complete","text":"missing","limitations":[],"findings":[{"location":"AC","basis":"J-1","problem":"gap","impact":"risk","measure":"fix","verification":"check"}]}`,
			`{"status":"complete","text":"clear","limitations":[],"findings":[]}`,
			`{"status":"complete","text":"agreed","limitations":[],"judgments":[{"finding_ids":["A-1/1"],"problem":"confirmed","measure":"required","reason":"gap","verification":"check"}]}`,
		}[i]
		op := "report --assignment " + send.Assignment
		ok(op, body)
		run(op, body, "conflict")
		t.Setenv("HC_TERMINAL_ID", "")
		t.Setenv("CODEX_SESSION_ID", "second")
		closeCall := AgentAction{}
		must(closeCall.Before("close-session", terminalWorker, address, call.Session, ""))
		must(closeCall.Observed("worker_closed", object{}))
	}
	const finish = `{"status":"completed","summary":"Done","requirements_complete":true,"assessment":"All criteria"}`
	run("finish", finish, "conflict")
	const outcomes = `{"review_id":"R-1","summary":"Review","limitations":[],"outcomes":[{"finding_id":"A-1/1","status":"open","reason":"gap"}]}`
	if r := ok("review finish", outcomes); r["status"] != "complete" {
		t.Fatal(r)
	}
	run("finish", finish, "conflict")
	pending := strings.Replace(outcomes, `"open"`, `"pending_user","question_id":"Q-1"`, 1)
	run("review finish", pending, "conflict")
	ok("decide", `{"actor":"orchestrator","questions":[{"question_id":"Q-1","status":"open","text":"Confirm?"}]}`)
	ok("review finish", pending)
	ok("decide", `{"actor":"user","answer":"Confirmed","questions":[{"question_id":"Q-1","status":"closed","reason":"Confirmed"}]}`)
	run("finish", finish, "conflict")
	ok("review finish", strings.Replace(outcomes, `"open"`, `"fixed","verification":"checked"`, 1))
	if got := ok("read --review R-1", "")["review"].(object)["outcomes"].([]any); len(got) != 1 || got[0].(object)["status"] != "fixed" {
		t.Fatal(got)
	}
	must(os.WriteFile(doc, []byte("# Incomplete"), 0600))
	if draft := ok("read --links", "")["sections"].([]any); len(draft) != 1 || draft[0].(object)["title"] != "Incomplete" {
		t.Fatal("stale sections after editing the draft", draft)
	}
	run("finish", finish, "check_failed")
	if state()["status"] != "active" {
		t.Fatal(state())
	}
	must(os.WriteFile(doc, example()["spec.md"], 0600))
	if r := ok("finish", finish); r["ready"] != true || state()["ready"] != true {
		t.Fatal(r, state())
	}
	// Reuse the ready change to check Git status outside its Markdown directory.
	for _, name := range []string{"invariants", "models"} {
		folder := filepath.Join("sdd", name)
		must(os.MkdirAll(folder, 0700))
		file := filepath.Join(folder, "unreviewed")
		must(os.WriteFile(file, []byte("changed"), 0600))
		if state()["ready"] != false {
			t.Fatal("stale plan after project input changed", name)
		}
		must(os.Remove(file))
		if state()["ready"] != true {
			t.Fatal("readiness did not recover", name)
		}
	}
	must(os.WriteFile(".gitignore", []byte("sdd/changes/orders/*.md\n"), 0600))
	must(os.WriteFile(dir+"/context.md", []byte("new"), 0600))
	if state()["ready"] != false {
		t.Fatal("Git cannot attest to ignored inputs")
	}
	must(os.Remove(".gitignore"))
	if state()["ready"] != false {
		t.Fatal("new file did not invalidate readiness")
	}
	git("add", "sdd")
	// A clean working tree can also have different plan contents at HEAD.
	if state()["ready"] != false {
		t.Fatal("staged file did not invalidate readiness")
	}
	git("commit", "-qm", "Additional context")
	if state()["ready"] != false {
		t.Fatal("committed edits should invalidate readiness")
	}
	must(os.WriteFile(dir+"/context.md", []byte("draft"), 0600))
	ok("start", `{"assignment":"Recheck"}`)
	ok("finish", finish)
	if state()["ready"] != nil || state()["ready_reason"] == nil {
		t.Fatal("dirty completion should be unknown")
	}
	// The next author may inspect and close an old worker. A late report
	// from the previous session must not be attributed to the new one.
	ok("start", `{"assignment":"Investigate"}`)
	project, err := filepath.EvalSymlinks(root)
	must(err)
	terminalWorker = "old"
	explorer := AgentAction{Role: explorerRole}
	must(explorer.Request(project, terminalWorker, agent.Profile{Name: agent.RoleProfiles()[explorerRole]}))
	must(explorer.Started("t4"))
	send := AgentAction{}
	must(send.Before("send-assignment", terminalWorker, "t4", explorer.Session, "Investigate"))
	t.Setenv("CODEX_SESSION_ID", "third")
	ok("start", "{}")
	t.Setenv("HC_TERMINAL_ID", "t4")
	run("report --assignment "+send.Assignment, `{"status":"complete","text":"Done","facts":[],"gaps":[],"limitations":[]}`, "conflict")
	t.Setenv("HC_TERMINAL_ID", "")
	closeCall := AgentAction{}
	must(closeCall.Before("close-session", terminalWorker, "t4", explorer.Session, ""))
	must(closeCall.Observed("worker_closed", object{}))
	current := ok("read --links", "")
	t.Setenv("HOME", t.TempDir())
	if view := ok("read --file "+doc, ""); view["state"] != nil || view["history_available"] != false {
		t.Fatal(view)
	}
	if view := ok("read --links", ""); view["state"] != nil || view["history_available"] != false ||
		!reflect.DeepEqual(view["sections"], current["sections"]) || !reflect.DeepEqual(view["question_events"], current["question_events"]) {
		t.Fatal("lost document links or projected questions without local history", view)
	}
	if history := ok("read --event J-2", "")["history"].([]any); len(history) != 2 {
		t.Fatal(history)
	}
	run("start", `{"assignment":"other"}`, "conflict")
	run("read --events", "", "not_found")
	must(os.WriteFile(projection, []byte(firstEvent+"{"), 0600))
	view := ok("read --file "+doc, "")
	if view["warnings"] == nil || view["event_summaries"] != nil || view["event_count"] != nil || len(view["sections"].([]any)) == 0 {
		t.Fatal("an incomplete projection should leave the document readable without misleading captions", view)
	}
}
