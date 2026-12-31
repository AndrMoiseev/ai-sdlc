package apply

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func testState() (*state, *task) {
	s := newState()
	p := &spec.CheckedPlan{Revision: "v1", CheckID: 1, Criteria: map[string]string{"AC-args-1": "Keep empty arguments."}, Tasks: []spec.PlanTask{{Task: spec.Task{ID: "TASK-args", Covers: []string{"AC-args-1"}, DependsOn: []string{}}}}}
	s.install(basisRecord{Plan: p}, 2, time.Time{})
	v := s.tasks["TASK-args"]
	v.Worktree = "/task"
	v.Checks = 3
	// Most state tests start at the execution stage with a reviewed brief.
	v.Brief = &briefRecord{ID: 1, Revision: p.Revision, Approval: 2, Reviewer: "brief-review", document: &taskBrief{
		Evidence: []briefEvidence{{Criterion: "AC-args-1", Required: []string{"observation"}}},
	}}
	s.assignments["brief-review"] = &assignment{ID: "brief-review", Worker: "worker", Address: "terminal", SubmittedAt: time.Unix(1, 0),
		assignmentRequest: assignmentRequest{Task: v.ID, Role: reviewer, Lens: requirements, BriefID: 1}}
	s.events[2] = processlog.Event{Context: processlog.Context{AssignmentID: "brief-review"}}
	return s, v
}

func TestOverlapAndContinuation(t *testing.T) {
	s, task := testState()
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return start.Add(time.Duration(m) * time.Minute) }
	a := &assignment{ID: "A", DeliveredAt: start, TimeoutMinutes: 45, TimeoutSource: "project", assignmentRequest: assignmentRequest{Task: task.ID, Role: executor}}
	s.assignments[a.ID] = a
	task.Cycle, task.MaxCycles, task.Executor, task.Assignments = 1, 1, a.ID, []string{a.ID}
	for _, item := range []struct {
		name   string
		minute int
		id     int64
	}{
		{"work_held", 15, 4}, {"work_held", 20, 5}, {"answer_recorded", 40, 4}, {"answer_recorded", 60, 5},
	} {
		if err := s.questionEvent(item.name, item.id, at(item.minute), encode(object{"question": item.id, "tasks": []string{task.ID}, "kind": "clarification"})); err != nil {
			t.Fatal(err)
		}
		if got := a.remaining(at(item.minute)); got != 30*time.Minute {
			t.Fatalf("overlapping pause at %d: %v", item.minute, got)
		}
	}
	if got := s.waitLimit(time.Hour, at(85)); got != 5*time.Minute {
		t.Fatal(got)
	}
	if a.remaining(at(90)) != 0 || a.remaining(at(90).Add(1)) >= 0 {
		t.Fatal("wrong deadline boundary")
	}
	a.StoppedAt = at(85)
	a.Closed = true
	next := &assignment{assignmentRequest: assignmentRequest{Task: task.ID, Text: "resume", Role: executor, Previous: a.ID, Reason: "continue"}}
	limits := agent.ApplySettings{MaxCycles: 8, TimeoutMinutes: 120}
	if err := s.reserve(task, next, limits, at(150)); err != nil || next.Cycle != 1 || next.remaining(at(150)) != 5*time.Minute {
		t.Fatalf("%+v %v", next, err)
	}
	next.Reason = "loop"
	if s.reserve(task, next, limits, at(150)) == nil {
		t.Fatal("configuration change reset the task limit")
	}
	task.Extra = 2
	if err := s.reserve(task, next, limits, at(150)); err != nil || next.Cycle != 2 || next.TimeoutMinutes != 120 {
		t.Fatal(next, err)
	}
	next.Reason = "timeout"
	if s.reserve(task, next, limits, at(150)) == nil {
		t.Fatal("elapsed time after stop consumed the remaining time")
	}
	a.StoppedAt = at(91)
	if err := s.reserve(task, next, limits, at(150)); err != nil || next.Cycle != 2 {
		t.Fatal(next, err)
	}
}
func TestIndependentReviewAndJudgment(t *testing.T) {
	s, task := testState()
	v := &candidate{ID: 10, Submission: 13, Run: 11, Confirmed: 14, Checks: 3, Reports: map[string]int64{}}
	task.Current = v
	s.runs[v.Run] = &runResult{}
	problem := finding{Location: "args.go:3", Basis: "AC-args-1", Effect: "loses empty arguments"}
	add := func(id int64, role, lens string, r report) {
		t.Helper()
		r.Outcome = "submitted"
		r.Text = "observed"
		r.Candidate = v.ID
		a := &assignment{ID: role + lens, assignmentRequest: assignmentRequest{Role: role, Lens: lens, Candidate: v.ID}}
		s.assignments[a.ID] = a
		s.events[id] = processlog.Event{ID: id, Type: "report_received", Context: processlog.Context{AssignmentID: a.ID}, Data: encode(fact{Result: encode(r)})}
		if err := s.acceptReport(task, a, id, r); err != nil {
			t.Fatal(err)
		}
	}
	add(15, reviewer, quality, report{Findings: []finding{problem}})
	if s.reviewed(v) == nil {
		t.Fatal("one lens sufficed")
	}
	add(16, reviewer, requirements, report{Findings: []finding{problem}})
	if _, err := s.findings(v); err == nil {
		t.Fatal("test review skipped")
	}
	add(21, reviewer, tests, report{Findings: []finding{problem}})
	if s.reviewed(v) == nil {
		t.Fatal("missing judge")
	}
	for _, ids := range [][]string{nil, {"15/0"}, {"15/0", "15/0", "16/0", "21/0"}, {"15/0", "16/0", "21/0", "16/1"}} {
		if s.checkVerdicts(v, []verdict{{ids, "fix", "one defect"}}) == nil {
			t.Fatalf("invalid grouping %v", ids)
		}
	}
	d := verdict{[]string{"15/0", "16/0", "21/0"}, "question", "The scope depends on user input"}
	if err := s.checkVerdicts(v, []verdict{d}); err != nil {
		t.Fatal(err)
	}
	add(17, judge, "", report{Verdicts: []verdict{d}})
	if s.reviewed(v) == nil || s.step(task) != "question" {
		t.Fatal("question allowed transfer")
	}
	s.resolveVerdict(task.ID)
	if v.Reports[judge] != 0 || s.reviewed(v) == nil {
		t.Fatal("clarification substituted for judge")
	}
	d.Decision = "fix"
	add(18, judge, "", report{Verdicts: []verdict{d}})
	if s.reviewed(v) == nil || !task.Correction {
		t.Fatal("required fix ignored")
	}
	task.Correction = false
	d.Decision = "dismiss"
	s.runs[v.Run].Tests = []testSummary{{Selected: []selectedTest{{Criterion: "AC-args-1", testResult: testResult{"pkg", "args", "passed"}}}}}
	if s.checkVerdicts(v, []verdict{d}) == nil {
		t.Fatal("dismissing a finding substituted for a caught mutation")
	}
	s.runs[v.Run].Tests = nil
	add(19, judge, "", report{Verdicts: []verdict{d}})
	if err := s.reviewed(v); err != nil {
		t.Fatal(err)
	}
	if err := task.versionEvent("candidate_recorded", 20, encode(candidate{Reports: map[string]int64{}})); err != nil || s.reviewed(task.Current) == nil {
		t.Fatal("new version borrowed reviews", err)
	}
}
func TestCurrentPlanAndFailures(t *testing.T) {
	s, task := testState()
	task.Commit = "original"
	ac := task.Covers[0]
	result := acceptance{Results: []assessmentResult{{ac, "failed", "lost argument", []int64{}}}}
	v := spec.PlanTask{Task: spec.Task{ID: "TASK-menu", Title: "Menu", Covers: []string{ac}, DependsOn: []string{task.ID}}, Description: "Keep menu arguments."}
	if err := s.validateAcceptance(result); err != nil {
		t.Fatal(err)
	}
	if err := s.validateAddition(result, v); err != nil {
		t.Fatal(err)
	}
	for _, outcome := range []string{"unavailable", "question", "passed"} {
		result.Results[0].Outcome = outcome
		if s.validateAddition(result, v) == nil {
			t.Fatalf("created correction for %s", outcome)
		}
	}
	result.Results[0].Outcome = "failed"
	result.Results[0].References = []int64{42}
	if s.validateAcceptance(result) == nil || s.validateAcceptance(acceptance{}) == nil {
		t.Fatal("invalid references or missing outcomes accepted")
	}
	s.addTask(v, 10)
	s.tasks[v.ID].Added = true
	if s.validateAddition(result, v) == nil {
		t.Fatal("duplicate correction accepted")
	}
	newPlan := *s.plan
	newPlan.Criteria = map[string]string{ac: "Changed criterion."}
	assessments := []assessment{{Task: v.ID, Reason: "still required", Retain: []int64{}}}
	if s.validateRevision(&newPlan, assessments) == nil {
		t.Fatal("changed criterion was silently retained")
	}
	assessments = append(assessments, assessment{Task: task.ID, Reason: "recheck result", Retain: []int64{}})
	if err := s.validateRevision(&newPlan, assessments); err != nil {
		t.Fatal(err)
	}
	s.install(basisRecord{Plan: &newPlan, Assessments: assessments}, 11, time.Time{})
	if !s.tasks[v.ID].Added || s.tasks[v.ID].Retired || task.Commit != "original" {
		t.Fatal("lost correction or earlier commit")
	}
}

func TestStrictInputAndStructuredSuccess(t *testing.T) {
	for _, raw := range []string{`[]`, `{} {}`, `{"task":""}`, `{"task":"one","Task":"two"}`, `{"commands":[{"cwd":".","cwd":".."}]}`, `{"reason":null}`} {
		if _, err := canonical([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	if _, err := decode[runRequest]([]byte(`{"checks":2,"passed":true}`)); err == nil {
		t.Fatal("allowed forged result")
	}
	cmd := checkCommand{Argv: []string{"sdd", "--file", "My App/modules.yaml", ""}, Cwd: ".", Conditions: []string{}, Success: map[string]json.RawMessage{"check": encode("go-imports")}}
	list := checkList{Sources: []string{"CI"}, Scope: "all", Commands: []checkCommand{cmd}}
	if err := list.validate(); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{`{"check":"declaration"}`, `{"check":"go-imports","check":"other"}`, `{"check":"go-imports"} {}`, `null`} {
		if _, err := cmd.match(capture{data: []byte(out)}); err == nil {
			t.Errorf("accepted %s", out)
		}
	}
	if _, err := cmd.match(capture{data: []byte(`{"check":"go-imports","optional":null}`)}); err != nil {
		t.Fatal(err)
	}
	list.Commands[0].Cwd = "../project"
	if list.validate() == nil {
		t.Fatal("escaped task tree")
	}
	var b capture
	b.limit = 5
	_, _ = b.Write([]byte("01234"))
	_, _ = b.Write([]byte("56"))
	if !b.truncated || string(b.data) != "23456" {
		t.Fatal(string(b.data))
	}
	if _, err := cmd.match(b); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatal(err)
	}
}

func TestAssignmentUsesPrivateReader(t *testing.T) {
	s, item := testState()
	item.Current = &candidate{ID: 8, Reports: map[string]int64{quality: 11}}
	s.events[11] = processlog.Event{ID: 11, Type: "report_received", Data: encode(fact{Result: encode(report{Outcome: "submitted", Text: "other lens private response"})})}
	a := &assignment{ID: "review-2", Process: s.process, Worker: "worker", Address: "terminal", DeliveredAt: time.Now(), assignmentRequest: assignmentRequest{Role: reviewer, Task: item.ID, Lens: requirements, Candidate: 8}}
	a.BriefID, item.Brief.Reviewer = item.Brief.ID, a.ID
	s.assignments["brief-review"].Closed = true
	s.plan.Criteria["AC-other-1"] = "irrelevant task criterion"
	s.assignments[a.ID] = a
	c := command{state: s, input: input{Op: "read", Project: item.Worktree, Change: "orders", Raw: encode(object{})}, who: identity{terminal: a.Address, worker: a.Worker}}
	for _, instruction := range []string{"Check the acceptance criteria.", strings.Repeat("material ", 10000)} {
		a.Text = instruction
		msg := c.message(item, a)
		for _, want := range []string{a.ID, item.ID, a.Role, item.Worktree, "printf '%s\\n' '{}' | ", "skill apply read --change orders", "result.assignment.text", "skill apply report --change orders"} {
			if !strings.Contains(msg, want) {
				t.Errorf("missing %q in worker message", want)
			}
		}
		if len(msg) > 2048 || strings.Contains(msg, instruction) || strings.Contains(msg, "AC-args-1") {
			t.Fatal("worker message includes assignment materials")
		}
		result, err := c.read()
		if err != nil {
			t.Fatal(err)
		}
		data := encode(result)
		var read struct {
			Assignment assignment        `json:"assignment"`
			Criteria   map[string]string `json:"criteria"`
		}
		if err := json.Unmarshal(data, &read); err != nil {
			t.Fatal(err)
		}
		if read.Assignment.ID != a.ID || read.Assignment.Text != instruction || read.Assignment.Lens != requirements ||
			read.Criteria["AC-args-1"] != "Keep empty arguments." || len(read.Criteria) != 1 || result.(object)["plan"] != nil || strings.Contains(string(data), "other lens private response") {
			t.Fatal("wrong scope for reviewer")
		}
	}
	c.Raw = encode(object{"after": 0})
	if _, err := c.read(); err == nil {
		t.Fatal("worker read whole journal")
	}
	c.Raw = encode(object{})
	c.who.terminal = "other-terminal"
	if _, err := c.read(); err == nil {
		t.Fatal("read from a foreign terminal")
	}
	c.who.terminal = a.Address
	a.Closed = true
	if _, err := c.read(); err == nil {
		t.Fatal("read after assignment was closed")
	}
	a.Closed = false
	c.Project = "/another"
	if _, err := c.read(); err == nil {
		t.Fatal("worker outside assigned worktree")
	}
}

func TestExecutorReadsCurrentChecksAndTime(t *testing.T) {
	s, item := testState()
	start := time.Now().Add(-2 * time.Minute)
	a := &assignment{ID: "executor-1", Process: s.process, Worker: "executor-worker", Address: "executor-terminal",
		assignmentRequest: assignmentRequest{Task: item.ID, Role: executor, Text: "Preserve empty arguments."},
		Revision:          s.plan.Revision, DeliveredAt: start, TimeoutMinutes: 10}
	s.assignments[a.ID], item.Executor = a, a.ID
	c := command{state: s, input: input{Op: "read", Project: item.Worktree, Raw: encode(object{})}, who: identity{terminal: a.Address, worker: a.Worker}}
	// Simulate two observations without sleeping or relying on wall-clock precision.
	for _, id := range []int64{3, 4} {
		item.Checks = id
		s.checks[id] = &checkList{Scope: "full regression"}
		elapsed := time.Duration(id-2) * 30 * time.Second
		a.PausedAt = start.Add(elapsed)
		result, err := c.read()
		if err != nil {
			t.Fatal(err)
		}
		data := result.(object)
		if data["checks_id"] != id || data["checks"] != s.checks[id] || data["revision"] != s.plan.Revision ||
			data["remaining_seconds"] != (10*time.Minute-elapsed).Seconds() || data["reports"] != nil {
			t.Fatalf("stale executor materials for checks %d", id)
		}
	}
}

func TestDeadlineAndEvidenceBelongToOneCandidate(t *testing.T) {
	s, item := testState()
	v := &candidate{ID: 4, Checks: item.Checks, Run: 6}
	item.Current = v
	now := time.Now()
	a := &assignment{ID: "worker", assignmentRequest: assignmentRequest{Role: executor}, DeliveredAt: now.Add(-time.Minute), TimeoutMinutes: 1}
	yes := true
	r := report{Candidate: v.ID, Text: "checked", Outcome: "submitted", Evidence: []evidence{{"AC-args-1", "empty argument", "preserved", "preserved", &yes, 6}}}
	run := &runResult{Run: 6, Candidate: 4, Checks: item.Checks, Passed: true}
	s.runs[6] = run
	if s.validateReport(item, a, r, now) == nil {
		t.Fatal("accepted incomplete run")
	}
	run.finished = true
	if err := s.validateReport(item, a, r, now); err != nil {
		t.Fatal(err)
	}
	if s.validateReport(item, a, r, now.Add(1)) == nil {
		t.Fatal("accepted late report")
	}
	run.Candidate++
	if s.validateReport(item, a, r, now) == nil {
		t.Fatal("accepted evidence for another candidate")
	}
	r.Evidence = nil
	if s.validateReport(item, a, r, now) == nil {
		t.Fatal("accepted missing criterion")
	}
}
