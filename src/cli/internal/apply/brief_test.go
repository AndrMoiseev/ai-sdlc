package apply

import (
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

func TestBriefRequiredBeforeExecutionAndAfterRevision(t *testing.T) {
	s, item := testState()
	doc := item.Brief.document
	item.Brief = nil
	delete(s.assignments, "brief-review")
	reserve := func(a *assignment) error {
		a.Task, a.Text, a.Revision = item.ID, "instructions", s.plan.Revision
		return s.reserve(item, a, agent.ApplySettings{MaxCycles: 2}, time.Now())
	}
	exec := func() error {
		return reserve(&assignment{assignmentRequest: assignmentRequest{Role: executor, Reason: "initial"}})
	}
	if s.step(item) != "brief" || exec() == nil {
		t.Fatal("execution without a brief")
	}
	author := &assignment{ID: "author", assignmentRequest: assignmentRequest{Role: briefAuthor}}
	if err := reserve(author); err != nil {
		t.Fatal(err)
	}
	submit := func(id int64) {
		t.Helper()
		if err := s.acceptReport(item, author, id, report{Outcome: "submitted", BriefDigest: briefDigest(doc)}); err != nil {
			t.Fatal(err)
		}
		item.Brief.document = doc
	}
	submit(10)
	if s.step(item) != "brief_review" || exec() == nil {
		t.Fatal("execution before approval")
	}
	review := &assignment{ID: "review", Worker: "worker", Address: "terminal", assignmentRequest: assignmentRequest{Role: reviewer, Lens: requirements, BriefID: 10}}
	if err := reserve(review); err != nil {
		t.Fatal(err)
	}
	r := report{BriefID: 10, Outcome: "submitted", Text: "needs revision", Findings: []finding{{Location: "scope", Basis: "REQ-args", Effect: "missing case"}}}
	if err := s.validateReport(item, review, r, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.acceptReport(item, review, 11, r); err != nil {
		t.Fatal(err)
	}
	if s.step(item) != "brief" || exec() == nil || reserve(review) == nil {
		t.Fatal("accepted returned brief without correction")
	}
	submit(12)
	if reserve(review) == nil || s.validateReport(item, review, r, time.Now()) == nil {
		t.Fatal("accepted a review of a different brief")
	}
	review.BriefID, r.BriefID, r.Findings = 12, 12, []finding{}
	if err := reserve(review); err != nil {
		t.Fatal(err)
	}
	review.SubmittedAt = time.Now()
	s.assignments[review.ID] = review
	item.Assignments = []string{review.ID}
	if err := s.acceptReport(item, review, 13, r); err != nil {
		t.Fatal(err)
	}
	if err := exec(); err != nil || s.step(item) != "assign" {
		t.Fatal(err, s.step(item))
	}
	review.Closed = true
	if exec() == nil || s.step(item) != "brief_review" || reserve(author) == nil {
		t.Fatal("lost a reviewer or replaced an approved brief without reason")
	}
	item.Executor, item.Current = "old-executor", &candidate{ID: 16, Submission: 17}
	author.Reason = "the previous brief missed a shared contract"
	if err := reserve(author); err != nil {
		t.Fatal(err)
	}
	submit(18)
	if item.Current != nil || !item.Correction || item.Brief.Approval != 0 {
		t.Fatal("new brief inherited a submission or approval")
	}
	p := *s.plan
	p.Revision = "v2"
	s.install(basisRecord{Plan: &p}, 19, time.Now())
	if item.Brief != nil || s.step(item) != "brief" {
		t.Fatal("brief from old revision retained")
	}
}

func TestOnlyApprovingAgentCanReviewCode(t *testing.T) {
	s, item := testState()
	first := s.waitingReviewer(item)
	first.Closed = true
	item.Current = &candidate{ID: 17, Submission: 18, Confirmed: 19, Checks: item.Checks}
	code := &assignment{ID: "second", assignmentRequest: assignmentRequest{Task: item.ID, Role: reviewer, Lens: requirements, Text: "verify", BriefID: 1, Candidate: 17}}
	if s.reserve(item, code, agent.ApplySettings{}, time.Now()) == nil {
		t.Fatal("a new agent bypassed brief review")
	}
	first.Closed = false
	if err := s.reserve(item, code, agent.ApplySettings{}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if code.Worker != first.Worker || code.Address != first.Address || code.Previous != first.ID {
		t.Fatal("lost approving agent")
	}
	event := processlog.Event{Context: processlog.Context{WorkerID: code.Worker, AssignmentID: code.ID}, Type: "assignment_requested"}
	if err := s.workerEvent(item, event, time.Now(), encode(code)); err != nil {
		t.Fatal(err)
	}
	if !first.Closed || item.Brief.Reviewer != code.ID {
		t.Fatal("two simultaneously active assignments for one reviewer")
	}
	code = s.assignments[code.ID]
	code.DeliveredAt = time.Now()
	s.events[item.Brief.Approval] = processlog.Event{Context: processlog.Context{AssignmentID: first.ID, SessionID: "original", ThreadID: "thread"}}
	c := command{state: s, input: input{Op: "report", Project: item.Worktree, request: request{Task: item.ID, Assignment: code.ID}},
		who: identity{worker: first.Worker, terminal: first.Address, session: "other", thread: "thread"}}
	if c.authorizeWorker() == nil {
		t.Fatal("different agent in the same terminal")
	}
	c.who.session = "original"
	if err := c.authorizeWorker(); err != nil {
		t.Fatal(err)
	}
	c.Assignment = first.ID
	if c.authorizeWorker() == nil {
		t.Fatal("reused old assignment")
	}
	code.Worker = "replacement"
	if s.checkReviewer(item, code) == nil {
		t.Fatal("unexpected replacement worker")
	}
}

func TestBriefRequiresEvidenceForEveryRun(t *testing.T) {
	s, item := testState()
	const ac = "AC-args-1"
	b := item.Brief.document
	target := testTarget{Criterion: ac}
	result := selectedTest{Criterion: ac, testResult: testResult{Outcome: "passed"}}
	run := &runResult{Candidate: 1, Run: 2, Passed: true, finished: true}
	item.Current = &candidate{ID: 1, Run: 2}
	s.runs[2] = run
	yes := true
	list := []evidence{{ac, "empty", "one", "one", &yes, 2}}
	b.Evidence[0].Required = []string{"automated-test"}
	if b.requireTargets(nil) == nil || b.requireTargets([]testTarget{target}) != nil || s.evidenceFor(item, list, true) == nil {
		t.Fatal("automated proof not enforced")
	}
	run.Tests = []testSummary{{Selected: []selectedTest{result}}}
	if err := s.evidenceFor(item, list, true); err != nil {
		t.Fatal(err)
	}
	b.Evidence = append(b.Evidence, briefEvidence{Criterion: "AC-extra-1", Required: []string{"observation"}})
	if s.evidenceFor(item, list, true) == nil {
		t.Fatal("accepted missing observation for additional criterion")
	}
}
