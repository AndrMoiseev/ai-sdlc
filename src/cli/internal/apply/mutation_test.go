package apply

import (
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

func TestMutationAuthorityAndDisposition(t *testing.T) {
	s, task := testState()
	v := &candidate{ID: 3, Run: 5, Confirmed: 6, Submission: 7, Checks: task.Checks}
	task.Current = v
	s.runs[v.Run] = &runResult{}
	a := &assignment{ID: "test-review", assignmentRequest: assignmentRequest{Task: task.ID, Role: reviewer, Lens: tests, Candidate: v.ID}}
	s.assignments[a.ID] = a
	r := report{Candidate: v.ID, Outcome: "submitted", Text: "reviewed", Findings: []finding{}}
	valid := func(want bool) {
		t.Helper()
		if err := s.validateReport(task, a, r, time.Now()); (err == nil) != want {
			t.Fatalf("want valid=%v: %v", want, err)
		}
	}
	valid(false)
	r.MutationSkip = "only prose changed"
	valid(true)
	r.MutationSkip = ""
	a.Mutations = []mutationResult{{ID: 11, Candidate: v.ID, Run: v.Run, Outcome: "invalid"}}
	valid(false)
	r.MutationSkip = "ignoring a failed experiment"
	valid(false)
	r.MutationSkip = ""
	a.Mutations[0].Outcome = "caught"
	valid(true)
	r.Findings = []finding{{Location: "test", Basis: "ac", Effect: "missed", Mutation: 11}}
	valid(false)
	a.Mutations[0].Outcome = "survived"
	valid(true)
	r.Findings[0].Mutation = 10
	valid(false)
	r.Findings = []finding{}
	valid(false)
	r.Equivalent = []equivalentMutation{{11, "unchanged for all supported input"}}
	valid(true)
	a.Mutations[0].Run = 4
	valid(false)
	a.Mutations[0].Run = v.Run
	r.MutationSkip = "ignored"
	valid(false)
	r.MutationSkip = ""
	a.Lens = quality
	valid(false)
	for _, role := range []string{executor, judge, reviewer, briefAuthor} {
		a.Role = role
		a.TestWorktree = &gitWorktree{Worktree: "/review"}
		a.Worker = "worker"
		a.Address = "term"
		a.DeliveredAt = time.Now()
		c := command{state: s, who: identity{worker: "worker", terminal: "term"}, input: input{Project: "/review", request: request{Task: task.ID, Assignment: a.ID}}}
		if _, _, err := c.mutationInputs(task, mutationRequest{request: request{Assignment: a.ID}, Candidate: v.ID}); err == nil || problem(err).Code != "conflict" {
			t.Fatalf("unexpected authorization %s: %v", role, err)
		}
	}
	if _, err := decode[runRequest]([]byte(`{"targets":[{"mutation":{"file":"x","find":"1","replace":"0"}}]}`)); err == nil {
		t.Fatal("mutation accepted as an executor target")
	}
}

func TestControlMatchesOriginalSuiteRegardlessOfOrder(t *testing.T) {
	rows := []testResult{{"pkg", "A", "passed"}, {"pkg", "B", "skipped"}}
	digest := testDigest(rows)
	rows[0], rows[1] = rows[1], rows[0]
	if digest != testDigest(rows) {
		t.Fatal("control depends on completion order")
	}
	rows[0].Outcome = "passed"
	if digest == testDigest(rows) {
		t.Fatal("changed test results accepted")
	}
}

func TestMutationCoverageOfLinksAndCounterexamples(t *testing.T) {
	const inv, ac = "INV-args-order", "AC-args-1"
	s, task := testState()
	s.plan.Criteria[inv] = "Preserve arguments"
	s.plan.Counterexamples = map[string][]string{inv: {"Empty lost", "Order changed"}}
	v := &candidate{ID: 3, Run: 5, Confirmed: 6, Submission: 7, Checks: task.Checks}
	task.Current = v
	first, second := testResult{"pkg", "args", "passed"}, testResult{"pkg", "order", "passed"}
	s.runs[v.Run] = &runResult{Tests: []testSummary{{Command: 2, Selected: []selectedTest{
		{ac, first}, {inv, first}, {inv, second},
	}}}}
	a := &assignment{assignmentRequest: assignmentRequest{Role: reviewer, Lens: tests, Candidate: v.ID}}
	r := report{Candidate: v.ID, Outcome: "submitted", Text: "checked", Findings: []finding{}}
	check := func(want bool) {
		t.Helper()
		if err := s.validateReport(task, a, r, time.Now()); (err == nil) != want {
			t.Fatalf("want accepted=%v, got %v", want, err)
		}
	}
	r.MutationSkip = "one global explanation"
	check(false)
	r.MutationSkip = ""
	cmd := 2
	result := func(id int64, criterion, test string, n int) mutationResult {
		m := mutation{Counterexample: n}
		if n == 0 {
			m.Violation = "Empty argument lost"
		}
		if err := m.checkViolation(s.plan.Counterexamples[criterion]); err != nil {
			t.Fatal(err)
		}
		return mutationResult{ID: id, Candidate: v.ID, Run: v.Run, Outcome: "caught", Mutation: m,
			testTarget: testTarget{criterion, &cmd, "pkg", test}}
	}
	a.Mutations = []mutationResult{result(10, inv, "args", 1), result(11, inv, "order", 2)}
	check(false) // same test, different obligation
	a.Mutations = append(a.Mutations, result(12, ac, "args", 0))
	check(true)
	a.Mutations[1].Mutation.Counterexample = 1
	check(false) // all links checked, second counterexample missed
	a.Mutations[1].Mutation.Counterexample = 2
	a.Mutations[1].Test = "args"
	check(false) // both counterexamples checked, one claimed test unverified
	a.Mutations[1].Test = "order"
	a.Mutations[1].Outcome = "survived"
	r.Equivalent = []equivalentMutation{{11, "equivalent"}}
	check(false)
	r.Equivalent = nil
	r.Findings = []finding{{Mutation: 11, Location: "order", Basis: inv, Effect: "missed reordering"}}
	check(true) // the judge can require a fix
	cmd = 1
	check(false)
	for _, m := range []mutation{{}, {Counterexample: 3}, {Counterexample: -1}, {Counterexample: 2, Violation: "other"}} {
		if m.checkViolation(s.plan.Counterexamples[inv]) == nil {
			t.Fatalf("accepted invalid counterexample %+v", m)
		}
	}
}

func TestChangingCounterexamplesOrModelRequiresReassessment(t *testing.T) {
	s, task := testState()
	s.assignments["brief-review"].Closed = true
	const inv = "INV-args-order"
	s.plan.Criteria[inv] = "Preserve arguments"
	s.plan.Counterexamples = map[string][]string{inv: {"Order changed"}}
	task.Covers = append(task.Covers, inv)
	s.plan.Tasks[0] = task.PlanTask
	revised := *s.plan
	revised.Revision = "v2"
	if err := s.validateRevision(&revised, nil); err != nil {
		t.Fatal(err)
	}
	revised.Counterexamples = map[string][]string{inv: {"Order changed", "Empty lost"}}
	if s.validateRevision(&revised, nil) == nil {
		t.Fatal("new counterexample inherited old assessment")
	}
	revised.Counterexamples = s.plan.Counterexamples
	s.plan.Models = map[string]spec.FormalModel{"Args": {Invariants: []string{inv}, Tree: "a"}}
	revised.Models = map[string]spec.FormalModel{"Args": {Invariants: []string{inv}, Tree: "b"}}
	if s.validateRevision(&revised, nil) == nil {
		t.Fatal("changed model inherited old assessment")
	}
}
