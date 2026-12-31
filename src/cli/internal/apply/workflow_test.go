package apply

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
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
	const doc = "## INV-export-complete. Export integrity\n\nEvery successful export contains all rows.\n\n```yaml trace\nevents: [J-1]\nmodels: [Orders]\n```\n\n**Контрпримеры**\n\n- Only the first row is returned.\n\n" +
		"## DEC-file. Write a file\n\nReuse the writer.\n\n```yaml trace\nsources: [writer.go]\nchanges: {modules: {modified: [writer]}}\n```\n\n" +
		"## TASK-file. Update writer\n\nWrite all rows.\n\n```yaml\ncovers: [INV-export-complete]\ndepends_on: []\n```\n"
	must(os.WriteFile("sdd/changes/orders/spec.md", []byte(doc), 0600))
	// This existing Git fixture exercises pinning the exact proposed tree, not just a model name.
	const modelPath = "models/Orders"
	model := map[string]string{
		"Orders.tla": "---- MODULE Orders ----\nVARIABLE rows\nInit == rows = {1,2}\nNext == UNCHANGED rows\nComplete == rows = {1,2}\n====\n",
		"Orders.cfg": "INIT Init\nNEXT Next\nINVARIANT Complete\n",
		"README.md":  "INV-export-complete: test fixture, not verified.",
	}
	writeModel := func(base string) {
		t.Helper()
		must(os.MkdirAll(filepath.Join(base, modelPath), 0700))
		for name, value := range model {
			must(os.WriteFile(filepath.Join(base, modelPath, name), []byte(value), 0600))
		}
	}
	// Until the proposed copy is complete it must not inherit files from the project model.
	writeModel("sdd")
	must(os.MkdirAll("sdd/changes/orders/models/Orders", 0700))
	var diagnostic bytes.Buffer
	if spec.Run("check", "dev", append(args, "--stage", "design"), strings.NewReader(""), &diagnostic, io.Discard, nil) != 1 || !strings.Contains(diagnostic.String(), "Orders.tla") {
		t.Fatal("accepted incomplete replacement model", diagnostic.String())
	}
	model["README.md"] = "INV-export-complete: new version, not verified."
	writeModel("sdd/changes/orders")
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
'all rows'|'few rows') status=0; body='<testcase name="export"/>' ;;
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
	reportCommand := `{"argv":["sh","adapter.sh","{report_dir}"],"cwd":".","conditions":[],"success":{},"report":{"format":"junit-xml","compare":true}}`
	call("checks", `{"action_id":"list","sources":["CI"],"scope":"full","commands":[`+reportCommand+`]}`, 0)
	const taskID = "TASK-file"
	w := call("prepare", `{"action_id":"tree","task":"TASK-file"}`, 0)
	if old := call("start", `{"instruction":"Implement orders","action_id":"new"}`, 0); old["branch"] != "" {
		t.Fatal("retry changed its original result")
	}
	dir := w["worktree"].(string)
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
		if lens == requirements {
			a.BriefID = task.Brief.ID
		}
		must(c.reserve(task, a, agent.ApplySettings{MaxCycles: 3, TimeoutMinutes: 30}, time.Now()))
		if a.reviewsTests() {
			must(a.planTestTree(root, task))
			must(a.prepareTestTree(root, task))
			if a.directory(task) == task.Worktree {
				t.Fatal("review shares executor worktree")
			}
		}
		if a.preparesBrief() {
			a.InputTree, _, err = gitSnapshot(root, task.gitWorktree)
			must(err)
		}
		address := "term-" + id
		if lens == requirements && candidate != 0 {
			if a.Worker != "worker-first" || a.Address != "term-first" || a.Previous != "first" {
				t.Fatalf("code review started a separate session: %+v", a)
			}
			address = a.Address
		}
		_, err := c.append("assignment_requested", a, false, nil)
		must(err)
		if a.Address == "" {
			_, err = c.append("worker_started", object{"address": address}, false, nil)
			must(err)
		}
		_, err = c.finish("assignment_delivered", object{"assignment": id}, nil)
		must(err)
		must(c.commit())
	}
	worker := func(op, id string, body object) object {
		t.Helper()
		c := fresh(op, id)
		a := c.assignments[id]
		c.Project = a.directory(c.tasks[taskID])
		c.who = identity{worker: a.Worker, terminal: a.Address, session: "session-" + a.Worker}
		if action, ok := body["action_id"].(string); ok {
			c.Action = action
		}
		body["action_id"] = c.Action
		body["task"] = taskID
		body["assignment"] = id
		if op == "run" {
			body["checks"] = c.common
		}
		c.Raw = encode(body)
		if op == "read" {
			c.Raw = encode(object{})
		}
		value, err := c.dispatch()
		must(err)
		must(c.commit())
		var reply object
		must(json.Unmarshal(encode(value), &reply))
		return reply
	}
	closeWorker := func(id string) {
		c := fresh("close", id)
		a := c.assignments[id]
		out := object{"closed": true}
		a.releaseTestTree(root, out)
		if a.reviewsTests() {
			if _, err := os.Stat(a.TestWorktree.Worktree); !os.IsNotExist(err) {
				t.Fatalf("review worktree not released: %v", out)
			}
		}
		_, err := c.finish("worker_closed", out, nil)
		must(err)
		must(c.commit())
	}
	// Only a fresh reader proves the durable brief can be reconstructed from
	// a compact event and that both assignments share the same Herdr worker.
	launch(briefAuthor, "", "author", 0)
	if data := worker("read", "author", object{}); data["brief_sources"] == nil || data["plan"] == nil {
		t.Fatal("missing source material for author")
	}
	brief := object{"goal": "private-brief-goal", "context": "orders", "scope": "writer", "exclusions": "UI", "impact": "retain header",
		"requirements": []string{"INV-export-complete"}, "decisions": []string{"DEC-file"},
		"evidence": []object{{"criterion": "INV-export-complete", "observation": "all rows", "required": []string{"automated-test"}}}}
	body := object{"outcome": "submitted", "text": "ready", "brief": brief}
	id := worker("report", "author", body)["report"]
	if worker("report", "author", body)["report"] != id {
		t.Fatal("duplicate brief publication")
	}
	closeWorker("author")
	launch(reviewer, requirements, "lost", 0)
	worker("report", "lost", object{"brief_id": id, "outcome": "submitted", "text": "complete", "findings": []finding{}})
	revoked := call("close", `{"action_id":"revoke","task":"TASK-file","assignment":"lost","lost":true,"reason":"terminal disappeared"}`, 0)
	if revoked["revoked"] != true || revoked["terminal_closed"] != false {
		t.Fatal("revocation claimed a live terminal had been closed", revoked)
	}
	launch(reviewer, requirements, "first", 0)
	if data := worker("read", "first", object{}); data["brief_id"] != id || data["plan"] == nil || data["brief"].(object)["goal"] != "private-brief-goal" {
		t.Fatal("missing submitted brief for reviewer")
	}
	worker("report", "first", object{"brief_id": id, "outcome": "submitted", "text": "complete", "findings": []finding{}})
	launch(executor, "", "e", 0)
	call("close", `{"action_id":"revoke-writer","task":"TASK-file","assignment":"e","lost":true,"reason":"cannot revoke a writer"}`, 2)
	if data := worker("read", "e", object{}); data["brief_id"] != id || data["plan"] != nil || data["brief_sources"] != nil {
		t.Fatal("executor did not receive scoped materials")
	}
	must(os.MkdirAll(filepath.Join(dir, "sdd/invariants"), 0700))
	must(os.WriteFile(filepath.Join(dir, "sdd/invariants/INV-export-complete.md"), []byte("# INV-export-complete. Export integrity\n\nEvery successful export contains all rows.\n\n**Контрпримеры**\n\n- Only the first row is returned.\n"), 0600))
	writeModel(filepath.Join(dir, "sdd"))
	must(os.WriteFile(filepath.Join(dir, "orders"), []byte("all rows\n"), 0600))
	must(os.WriteFile(filepath.Join(dir, "new-result"), []byte("untracked"), 0600))
	target := object{"command": 1, "criterion": "INV-export-complete", "suite": "writer", "test": "export"}
	// First run returns zero from the program but the structured check
	// identifies the wrong coverage. No worker can declare this a pass.
	bad := call("checks", `{"action_id":"wrong","sources":["CI"],"scope":"lint","commands":[{"argv":["printf","%s","{\"check\":\"declaration\"}"],"cwd":".","conditions":[],"success":{"check":"go-imports"}},`+reportCommand+`]}`, 0)
	attempt := fresh("run", "e")
	attempt.Action = "wrong-run"
	attempt.Project = dir
	attempt.who = identity{worker: "worker-e", terminal: "term-e"}
	attempt.Raw = encode(object{"action_id": attempt.Action, "task": taskID, "assignment": "e", "checks": bad["checks"], "targets": []object{target}})
	if _, err := attempt.dispatch(); err == nil || !attempt.completed() {
		t.Fatal("declaration-only command confirmed imports", err)
	}
	must(attempt.commit())
	call("checks", `{"action_id":"full","sources":["CI lint"],"scope":"full","commands":[{"argv":["printf","%s%s","{\"check\":\"all checks\"}",""],"cwd":".","conditions":[],"success":{"check":"all checks"}},`+reportCommand+`]}`, 0)
	regression := worker("run", "e", object{"targets": []object{target}})
	var summaries []testSummary
	must(json.Unmarshal(encode(regression["tests"]), &summaries))
	if len(summaries) != 1 || summaries[0].Passed != 2 || len(summaries[0].Selected) != 1 ||
		!summaries[0].Comparison.needsReview() || summaries[0].Comparison.Missing != 1 || summaries[0].Comparison.Added != 1 {
		t.Fatal("missing evidence from experiment", regression)
	}
	version := int64(regression["candidate"].(float64))
	run := int64(regression["run"].(float64))
	worker("report", "e", object{"candidate": version, "outcome": "submitted", "text": "all rows exported", "evidence": []object{{"criterion": "INV-export-complete", "expected": "all", "observed": "all", "conditions": "test data", "confirmed": true, "run": run}}})
	closeWorker("e")
	call("confirm", fmt.Sprintf(`{"task":"TASK-file","action_id":"confirm","run":%d,"confirmed":true,"reason":"full CI list"}`, run), 0)
	// A rerun by the orchestrator cannot silently weaken the approved brief.
	retry := fresh("run", "")
	retry.Action = "skip-target"
	retry.Raw = encode(object{"action_id": retry.Action, "task": taskID, "checks": retry.common})
	if _, err := retry.dispatch(); err == nil || !strings.Contains(err.Error(), "requires a named test") || len(retry.ids) != 0 {
		t.Fatal("rerun dropped a mandatory test", err)
	}
	must(retry.commit())
	align := fmt.Sprintf(`{"action_id":"align","task":"TASK-file","candidate":%d}`, version)
	call("align", align, 1)
	for _, lens := range reviewLenses {
		launch(reviewer, lens, lens, version)
	}
	if data := worker("read", requirements, object{}); data["assignment"].(object)["assignment"] != requirements || data["brief_id"] != id || data["plan"] != nil {
		t.Fatal("stale assignment or wrong context for code review")
	}
	// Reconstruct the reviewer's materials from SQLite after the temporary
	// reports are gone. The target must come from the original run request.
	reader := fresh("read", quality)
	reader.Project, reader.Raw = dir, encode(object{})
	reader.who = identity{worker: "worker-" + quality, terminal: "term-" + quality}
	materials, err := reader.read()
	must(err)
	must(reader.commit())
	var review struct {
		Targets         []object                     `json:"targets"`
		Counterexamples map[string][]string          `json:"counterexamples"`
		ModelTrees      map[string]map[string]string `json:"model_trees"`
		Regression      runResult                    `json:"regression"`
	}
	must(json.Unmarshal(encode(materials), &review))
	if review.ModelTrees["INV-export-complete"]["Orders"] != git("rev-parse", "HEAD:sdd/changes/orders/models/Orders") {
		t.Fatal("model revision missing from brief", review.ModelTrees)
	}
	if !slices.Equal(review.Counterexamples["INV-export-complete"], []string{"Only the first row is returned."}) || !bytes.Equal(encode(review.Targets), encode([]object{target})) || !bytes.Equal(encode(review.Regression.Tests), encode(summaries)) {
		t.Fatal("reviewer lost test target or summary")
	}
	// Only a real second checkout can prove that a dirty candidate, including
	// its uncommitted file, survives edits, test execution and cleanup unchanged.
	reviewDir := worker("read", tests, object{})["assignment"].(object)["test_worktree"].(object)["worktree"].(string)
	if reviewDir == dir || reviewDir == root {
		t.Fatal("misdirected review")
	}
	contents := func(path string) string {
		data, err := os.ReadFile(filepath.Join(path, "orders"))
		must(err)
		return string(data)
	}
	newFile, err := os.ReadFile(filepath.Join(reviewDir, "new-result"))
	must(err)
	if string(newFile) != "untracked" || contents(reviewDir) != "all rows\n" {
		t.Fatal("review started on the base")
	}
	must(os.WriteFile(filepath.Join(reviewDir, "orders"), []byte("trial\n"), 0600))
	if contents(dir) != "all rows\n" {
		t.Fatal("mutation edited task tree")
	}
	dirty := fresh("read", tests)
	check := dirty.assignments[tests]
	held := object{}
	check.releaseTestTree(root, held)
	if held["retained"] != reviewDir || contents(reviewDir) != "trial\n" {
		t.Fatal("lost unexpected reviewer changes")
	}
	dirty.who = identity{worker: check.Worker, terminal: check.Address}
	dirty.Project = dir
	if dirty.authorizeWorker() == nil {
		t.Fatal("test reviewer authorized in task worktree")
	}
	must(dirty.commit())
	must(os.WriteFile(filepath.Join(reviewDir, "orders"), []byte("all rows\n"), 0600))
	proof := worker("mutate", tests, object{"candidate": version, "criterion": "INV-export-complete", "suite": "writer", "test": "export", "command": 1, "mutation": object{"file": "orders", "find": "all rows", "counterexample": 1, "replace": "one row"}})
	if proof["outcome"] != "caught" || contents(reviewDir) != "all rows\n" || contents(dir) != "all rows\n" {
		t.Fatal("mutation experiment", proof)
	}
	survivor := object{"action_id": "missed", "candidate": version, "criterion": "INV-export-complete", "suite": "writer", "test": "export", "command": 1, "mutation": object{"file": "orders", "find": "all rows", "violation": "missing last page", "replace": "few rows"}}
	missed := worker("mutate", tests, survivor)
	if missed["outcome"] != "survived" || worker("mutate", tests, survivor)["id"] != missed["id"] || contents(reviewDir) != "all rows\n" {
		t.Fatal("lost surviving mutation or replayed experiment", missed)
	}
	var testReportID int64
	for _, lens := range reviewLenses {
		body := object{"candidate": version, "outcome": "submitted", "text": "reviewed", "findings": []finding{}}
		if lens == tests {
			body["findings"] = []object{{"location": "writer/export", "basis": "INV-export-complete", "effect": "partial export is not detected", "mutation": missed["id"]}}
			body["test_changes"] = []object{{"command": 1, "reason": "old was renamed to export, both rows checked"}}
		}
		receipt := worker("report", lens, body)
		if lens == tests {
			testReportID = int64(receipt["report"].(float64))
		}
		if lens != requirements {
			closeWorker(lens)
		}
	}
	call("align", align, 1)
	launch(judge, "", "judge", version)
	judged := worker("read", "judge", object{})
	if len(judged["reports"].(object)) != 3 || len(judged["mutations"].([]any)) != 2 || len(judged["findings"].(object)) != 1 {
		t.Fatal("incomplete evidence for judge")
	}
	worker("report", "judge", object{"candidate": version, "outcome": "submitted", "text": "reviewed", "verdicts": []verdict{{[]string{fmt.Sprintf("%d/0", testReportID)}, "dismiss", "equivalent on the supported input domain"}}})
	closeWorker("judge")
	call("align", align, 0)
	transfer := fmt.Sprintf(`{"action_id":"move","task":"TASK-file","candidate":%d,"message":"Export orders"}`, version)
	call("transfer", transfer, 1)
	closeWorker(requirements)
	must(os.WriteFile(filepath.Join(dir, "extra"), []byte("post-review edit"), 0600))
	call("transfer", transfer, 1)
	must(os.Remove(filepath.Join(dir, "extra")))
	result := call("transfer", transfer, 0)
	if call("transfer", transfer, 0)["commit"] != result["commit"] || git("rev-parse", "HEAD") != start["base"] {
		t.Fatal("duplicate or misplaced commit")
	}
	accept := fmt.Sprintf(`{"action_id":"accept","commit":%q,"results":[{"criterion":"INV-export-complete","outcome":"passed","evidence":"exported all rows","references":[]}]}`, result["commit"])
	failed := call("accept", strings.ReplaceAll(strings.Replace(accept, "passed", "failed", 1), `"accept"`, `"failed"`), 0)
	call("finish", fmt.Sprintf(`{"action_id":"premature","acceptance":%.0f}`, failed["acceptance"]), 1)
	call("add-task", fmt.Sprintf(`{"action_id":"duplicate","acceptance":%.0f,"reason":"try duplicate","addition":{"id":"TASK-file","title":"duplicate","description":"dup","covers":["INV-export-complete"],"depends_on":[]}}`, failed["acceptance"]), 2)
	p := fresh("accept", "")
	results := []assessmentResult{{Criterion: "INV-export-complete", Outcome: "passed"}}
	if err := checkProjectRules(root, git("rev-parse", "HEAD"), p.plan, results); err == nil {
		t.Fatal("accepted missing project rule")
	}
	p.Raw = []byte(accept)
	p.plan.Models = map[string]spec.FormalModel{"Orders": {Invariants: []string{results[0].Criterion}, Tree: "wrong"}}
	if _, err := p.deliver(); err == nil || !strings.Contains(err.Error(), "sdd/models/Orders") {
		t.Fatal("accepted a different model", err)
	}
	must(p.tx.Rollback())
	accepted := call("accept", accept, 0)
	call("finish", fmt.Sprintf(`{"action_id":"finish","acceptance":%.0f}`, accepted["acceptance"]), 0)
	view := call("read", `{"after":0}`, 0)
	if data := string(encode(view)); strings.Contains(data, "private-brief-goal") || strings.Contains(data, "unselected-private-case") || strings.Contains(data, "sdd-reports-") || !strings.Contains(data, `"outcome":"caught"`) {
		t.Fatal("journal lost selected evidence or retained intermediate reports")
	}
	events := view["events"].([]any)
	if view["delivered"] != true || events[0].(object)["skill"] != "sdd-spec" || events[len(events)-1].(object)["type"] != "plan_delivered" {
		t.Fatal("lost shared history")
	}
}
