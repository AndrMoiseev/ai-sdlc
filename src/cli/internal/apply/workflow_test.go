package apply

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

// A reducer fixture cannot prove that a checked Git revision, a child command
// and the SQLite journal still refer to the same worktree across invocations.
// Use one disposable change and simulate only the Herdr transport boundary.
func TestCheckedPlanToLocalDelivery(t *testing.T) {
	root := t.TempDir()
	cwd, err := os.Getwd()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	must(os.Chdir(root))
	t.Cleanup(func() { must(os.Chdir(cwd)) })
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	for _, key := range []string{"SDD_WORKER_ID", "SDD_PROCESS_SESSION_ID", "HC_TERMINAL_ID", "CODEX_THREAD_ID", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(key, "")
		must(os.Unsetenv(key))
	}
	t.Setenv("CODEX_SESSION_ID", "author")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) string { t.Helper(); out, err := gitRun(root, args...); must(err); return out }
	git("init", "-q")
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.org")
	args := []string{"--change", "orders"}
	plan := func(op, body string) {
		t.Helper()
		var out bytes.Buffer
		if spec.Run(op, "dev", args, strings.NewReader(body), &out, io.Discard, nil) != 0 {
			t.Fatalf("%s: %s", op, &out)
		}
	}
	plan("start", `{"assignment":"Export all orders","decisions":[{"type":"decision","context":"Rows","decision":"Export all rows."}]}`)
	const doc = "## REQ-export. Export orders\n\nExport all orders.\n\n```yaml trace\nevents: [J-1]\n```\n\n- `AC-1` Returns all rows.\n\n" +
		"## DEC-file. Write a file\n\nReuse the writer.\n\n```yaml trace\nsources: [writer.go]\nchanges: {modules: {modified: [writer]}}\n```\n\n" +
		"## TASK-file. Update writer\n\nWrite all rows.\n\n```yaml\ncovers: [AC-export-1]\ndepends_on: []\n```\n"
	must(os.WriteFile("sdd/changes/orders/spec.md", []byte(doc), 0600))
	for _, stage := range []string{"requirements", "acceptance", "design", "plan"} {
		plan("check", "")
		plan("progress", fmt.Sprintf(`{"progress":"ready","next_step":"continue","next_stage":%q}`, stage))
	}
	// Only this existing end-to-end fixture can distinguish the base, the
	// uncommitted candidate and a mutation in a separate checkout, and prove
	// that the XML never becomes part of the persisted events.
	const adapter = `set -eu
test "$1" = "$SDD_REPORT_DIR"
case "$(cat orders)" in
base) status=0; body='<testcase name="old"/>' ;;
'all rows') status=0; body='<testcase name="export"/>' ;;
'one row') status=1; body='<testcase name="export"><failure/></testcase>' ;;
*) exit 2 ;;
esac
printf '<testsuite name="writer">%s<testcase name="unselected-private-case"/></testsuite>' "$body" > "$1/result.xml"
exit "$status"
`
	must(os.WriteFile("adapter.sh", []byte(adapter), 0600))
	must(os.WriteFile("orders", []byte("base\n"), 0600))
	git("add", "sdd", "adapter.sh", "orders")
	git("commit", "-qm", "Prepare plan")
	plan("check", "")
	plan("finish", `{"status":"completed","summary":"Done","requirements_complete":true,"assessment":"All criteria"}`)
	call := func(op, body string, want int) object {
		t.Helper()
		var out bytes.Buffer
		code := Run(op, args, strings.NewReader(body), &out, io.Discard)
		if code != want {
			t.Fatalf("%s: code %d, want %d: %s", op, code, want, &out)
		}
		var v object
		must(json.Unmarshal(out.Bytes(), &v))
		if want != 0 {
			return v
		}
		return v["result"].(object)
	}
	start := call("start", `{"action_id":"new","instruction":"Implement orders"}`, 0)
	if start["revision"] != git("rev-parse", "HEAD") || !strings.Contains(start["tasks"].([]any)[0].(object)["description"].(string), "Write all rows") {
		t.Fatal(start)
	}
	call("start", `{"action_id":"new","instruction":"Different plan"}`, 1)
	call("checks", `{"action_id":"list","sources":["CI lint"],"scope":"full","commands":[{"argv":["printf","%s%s","{\"check\":\"all checks\"}",""],"cwd":".","conditions":[],"success":{"check":"all checks"}}]}`, 0)
	const taskID = "TASK-file"
	w := call("prepare", `{"action_id":"tree","task":"TASK-file"}`, 0)
	if old := call("start", `{"instruction":"Implement orders","action_id":"new"}`, 0); old["branch"] != "" {
		t.Fatal("retry changed its original result")
	}
	dir := w["worktree"].(string)
	must(os.WriteFile(filepath.Join(dir, "orders"), []byte("all rows\n"), 0600))
	db, err := processlog.Open(false, true)
	must(err)
	defer db.Close()
	fresh := func(op, id string) *command {
		t.Helper()
		c := &command{db: db, key: processlog.Key{Skill: skill, Project: root, Change: "orders"}, who: currentIdentity(),
			input: input{Op: op, Project: root, Change: "orders", request: request{Action: op + id, Task: taskID, Assignment: id}, Raw: encode(object{"action_id": op + id, "task": taskID, "assignment": id})}}
		must(c.begin())
		return c
	}
	launch := func(role, lens, id string, candidate int64) {
		t.Helper()
		c := fresh("assign", id)
		task := c.tasks[taskID]
		a := &assignment{ID: id, Worker: "worker-" + id, Process: c.process, Revision: c.plan.Revision, assignmentRequest: assignmentRequest{Action: c.Action, Role: role, Task: taskID, Lens: lens, Text: "work", Candidate: candidate}}
		if role == executor {
			a.Reason = "initial"
		}
		must(c.reserve(task, a, agent.ApplySettings{MaxCycles: 3, TimeoutMinutes: 30}, time.Now()))
		_, err := c.append("assignment_requested", a, false, nil)
		must(err)
		_, err = c.append("worker_started", object{"address": "term-" + id}, false, nil)
		must(err)
		_, err = c.finish("assignment_delivered", object{"assignment": id}, nil)
		must(err)
		must(c.commit())
	}
	worker := func(op, id string, body object) object {
		t.Helper()
		c := fresh(op, id)
		c.Project = dir
		c.who = identity{worker: "worker-" + id, terminal: "term-" + id}
		body["action_id"] = c.Action
		body["task"] = taskID
		body["assignment"] = id
		if op == "run" {
			body["checks"] = c.common
		}
		c.Raw = encode(body)
		value, err := c.dispatch()
		must(err)
		must(c.commit())
		var reply object
		must(json.Unmarshal(encode(value), &reply))
		return reply
	}
	closeWorker := func(id string) {
		c := fresh("close", id)
		_, err := c.finish("worker_closed", object{"closed": true}, nil)
		must(err)
		must(c.commit())
	}
	launch(executor, "", "e", 0)
	// First run returns zero from the program but the structured check
	// identifies the wrong coverage. No worker can declare this a pass.
	bad := call("checks", `{"action_id":"wrong","sources":["CI"],"scope":"lint","commands":[{"argv":["printf","%s","{\"check\":\"declaration\"}"],"cwd":".","conditions":[],"success":{"check":"go-imports"}}]}`, 0)
	attempt := fresh("run", "e")
	attempt.Action = "wrong-run"
	attempt.Project = dir
	attempt.who = identity{worker: "worker-e", terminal: "term-e"}
	attempt.Raw = encode(object{"action_id": attempt.Action, "task": taskID, "assignment": "e", "checks": bad["checks"]})
	if _, err := attempt.dispatch(); err == nil || !attempt.completed() {
		t.Fatal("declaration-only command confirmed imports", err)
	}
	must(attempt.commit())
	call("checks", `{"action_id":"full","sources":["CI lint"],"scope":"full","commands":[{"argv":["printf","%s%s","{\"check\":\"all checks\"}",""],"cwd":".","conditions":[],"success":{"check":"all checks"}},{"argv":["sh","adapter.sh","{report_dir}"],"cwd":".","conditions":[],"success":{},"report":{"format":"junit-xml","compare":true}}]}`, 0)
	target := object{"command": 1, "criterion": "AC-export-1", "suite": "writer", "test": "export", "mutation": object{"file": "orders", "find": "all rows", "replace": "one row"}}
	regression := worker("run", "e", object{"targets": []object{target}})
	var summaries []testSummary
	must(json.Unmarshal(encode(regression["tests"]), &summaries))
	if len(summaries) != 1 || summaries[0].Passed != 2 || len(summaries[0].Selected) != 1 || summaries[0].Selected[0].Mutation != "caught" ||
		!summaries[0].Comparison.needsReview() || summaries[0].Comparison.Missing != 1 || summaries[0].Comparison.Added != 1 {
		t.Fatal("missing evidence from experiment", regression)
	}
	version := int64(regression["candidate"].(float64))
	run := int64(regression["run"].(float64))
	worker("report", "e", object{"candidate": version, "outcome": "submitted", "text": "all rows exported", "evidence": []object{{"criterion": "AC-export-1", "expected": "all", "observed": "all", "conditions": "test data", "confirmed": true, "run": run}}})
	closeWorker("e")
	call("confirm", fmt.Sprintf(`{"task":"TASK-file","action_id":"confirm","run":%d,"confirmed":true,"reason":"full CI list"}`, run), 0)
	align := fmt.Sprintf(`{"action_id":"align","task":"TASK-file","candidate":%d}`, version)
	call("align", align, 1)
	for _, lens := range []string{quality, requirements} {
		launch(reviewer, lens, lens, version)
	}
	// Reconstruct the reviewer's materials from SQLite after the temporary
	// reports are gone. The edit must come from the original run request.
	reader := fresh("read", quality)
	reader.Project, reader.Raw = dir, encode(object{})
	reader.who = identity{worker: "worker-" + quality, terminal: "term-" + quality}
	materials, err := reader.read()
	must(err)
	must(reader.commit())
	var review struct {
		Targets    []object  `json:"targets"`
		Regression runResult `json:"regression"`
	}
	must(json.Unmarshal(encode(materials), &review))
	if !bytes.Equal(encode(review.Targets), encode([]object{target})) || !bytes.Equal(encode(review.Regression.Tests), encode(summaries)) {
		t.Fatal("reviewer lost mutation or test summary")
	}
	for _, lens := range []string{quality, requirements} {
		body := object{"candidate": version, "outcome": "submitted", "text": "reviewed", "findings": []finding{}}
		if lens == quality {
			body["test_changes"] = []object{{"command": 1, "reason": "old was renamed to export, both rows checked"}}
		}
		worker("report", lens, body)
		closeWorker(lens)
	}
	call("align", align, 0)
	transfer := fmt.Sprintf(`{"action_id":"move","task":"TASK-file","candidate":%d,"message":"Export orders"}`, version)
	must(os.WriteFile(filepath.Join(dir, "extra"), []byte("post-review edit"), 0600))
	call("transfer", transfer, 1)
	must(os.Remove(filepath.Join(dir, "extra")))
	result := call("transfer", transfer, 0)
	if call("transfer", transfer, 0)["commit"] != result["commit"] || git("rev-parse", "HEAD") != start["base"] {
		t.Fatal("duplicate or misplaced commit")
	}
	accept := fmt.Sprintf(`{"action_id":"accept","commit":%q,"results":[{"criterion":"AC-export-1","outcome":"passed","evidence":"exported all rows","references":[]}]}`, result["commit"])
	failed := call("accept", strings.ReplaceAll(strings.Replace(accept, "passed", "failed", 1), `"accept"`, `"failed"`), 0)
	call("finish", fmt.Sprintf(`{"action_id":"premature","acceptance":%.0f}`, failed["acceptance"]), 1)
	call("add-task", fmt.Sprintf(`{"action_id":"duplicate","acceptance":%.0f,"reason":"try duplicate","addition":{"id":"TASK-file","title":"duplicate","description":"dup","covers":["AC-export-1"],"depends_on":[]}}`, failed["acceptance"]), 2)
	accepted := call("accept", accept, 0)
	call("finish", fmt.Sprintf(`{"action_id":"finish","acceptance":%.0f}`, accepted["acceptance"]), 0)
	view := call("read", `{"after":0}`, 0)
	if data := string(encode(view)); strings.Contains(data, "unselected-private-case") || strings.Contains(data, "sdd-reports-") || !strings.Contains(data, `"mutation":"caught"`) {
		t.Fatal("journal lost selected evidence or retained intermediate reports")
	}
	events := view["events"].([]any)
	if view["delivered"] != true || events[0].(object)["skill"] != "sdd-spec" || events[len(events)-1].(object)["type"] != "plan_delivered" {
		t.Fatal("lost shared history")
	}
}
