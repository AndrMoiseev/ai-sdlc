package apply

import (
	"testing"
	"time"
)

func TestMutationAuthorityAndDisposition(t *testing.T) {
	s, task := testState()
	v := &candidate{ID: 3, Run: 5, Confirmed: 6, Submission: 7, Checks: task.Checks}
	task.Current = v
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
