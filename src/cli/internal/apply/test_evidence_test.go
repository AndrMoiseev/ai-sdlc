package apply

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

func TestTargetsRequireMatchingTestsAndCurrentEvidence(t *testing.T) {
	s, item := testState()
	s.checks[item.Checks] = &checkList{Commands: []checkCommand{{Report: &testReport{Format: "go-json"}}, {}}}
	const ac = "AC-args-1"
	i := 0
	target := testTarget{Command: &i, Criterion: ac, Suite: "pkg", Test: "TestArgs/empty"}
	q := runRequest{Checks: item.Checks, Targets: []testTarget{target}}
	if err := s.validateTargets(q); err != nil {
		t.Fatal(err)
	}
	for _, idx := range []int{-1, 1, 2} {
		i = idx
		if s.validateTargets(q) == nil {
			t.Fatalf("accepted command %d", i)
		}
	}
	i = 0
	q.Targets = append(q.Targets, target)
	if s.validateTargets(q) == nil {
		t.Fatal("duplicate target")
	}
	for _, result := range []testResult{
		{"pkg", "TestArgs", "passed"}, {"pkg", "TestArgs/empty", "skipped"}, {"other", "TestArgs/empty", "passed"},
	} {
		summary := summarizeTests(&commandResult{Tests: []testResult{result}}, []testTarget{target})
		if summary.checkSelected() == nil {
			t.Fatal("accepted unrelated result", result)
		}
	}

	summary := summarizeTests(&commandResult{Tests: []testResult{{"pkg", "TestArgs/empty", "passed"}}}, []testTarget{target})
	if err := summary.checkSelected(); err != nil {
		t.Fatal(err)
	}
	item.Current = &candidate{ID: 7, Run: 10}
	for _, id := range []int64{9, 10} {
		s.runs[id] = &runResult{Run: id, Candidate: 7, Tests: []testSummary{summary}, Passed: true, finished: true}
	}
	yes := true
	ev := evidence{Criterion: ac, Conditions: "empty", Expected: "one", Observed: "one", Confirmed: &yes}
	for _, id := range []int64{0, 9, 10} {
		ev.Run = id
		if err := s.evidenceFor(item, []evidence{ev}, true); (err == nil) != (id == 10) {
			t.Fatalf("run %d, error %v", id, err)
		}
	}
}

func TestRerunInvalidatesSubmittedTestEvidence(t *testing.T) {
	s, item := testState()
	s.checks[item.Checks] = &checkList{Commands: []checkCommand{{Report: &testReport{Format: "go-json"}}}}
	item.Current = &candidate{ID: 5, Run: 6, Submission: 7, Confirmed: 8, Reports: map[string]int64{quality: 9, requirements: 10, tests: 4}}
	start := processlog.Event{ID: 11, Type: "run_started"}
	if err := s.reduce(item, start, fact{Result: encode(runResult{Candidate: 5, Checks: item.Checks})}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	v := item.Current
	if v.Run != start.ID || v.Confirmed != 0 || !v.NeedEvidence || len(v.Reports) != 0 {
		t.Fatalf("reused obsolete review or evidence: %+v", v)
	}
	v.NeedEvidence = false
	if err := s.reduce(item, processlog.Event{ID: 12, Type: "checks_defined"}, fact{Result: encode(checkList{Commands: []checkCommand{{}}})}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if !v.NeedEvidence {
		t.Fatal("removed test report left obsolete evidence in place")
	}
}

func TestOnlyTestsReviewMustAddressChangesInTests(t *testing.T) {
	old := []testResult{{"pkg", "first", "passed"}, {"pkg", "second", "passed"}, {"pkg", "third", "skipped"}}
	current := []testResult{{"pkg", "fourth", "passed"}, {"pkg", "second", "skipped"}, {"pkg", "third", "passed"}}
	diff := compareTests(old, current)
	if diff.Added != 1 || diff.Restored != 1 || diff.Missing != 1 || diff.Skipped != 1 || len(diff.Examples) != 2 {
		t.Fatal(diff)
	}
	s, item := testState()
	item.Current = &candidate{ID: 5, Run: 6}
	s.runs[6] = &runResult{Tests: []testSummary{{Command: 1, Comparison: diff}}}
	a := &assignment{assignmentRequest: assignmentRequest{Role: reviewer, Lens: tests, Candidate: 5}}
	r := report{Candidate: 5, Outcome: "submitted", Text: "checked", Findings: []finding{}}
	validate := func(want bool) {
		t.Helper()
		if err := s.validateReport(item, a, r, time.Time{}); (err == nil) != want {
			t.Fatalf("accepted=%v, expected=%v: %v", err == nil, want, err)
		}
	}
	r.MutationSkip = "only test manifests changed"
	validate(false)
	r.MutationSkip = ""
	a.Lens = requirements
	a.ID, a.BriefID, a.Task, a.Worker, a.Address = "code-review", item.Brief.ID, item.ID, "worker", "terminal"
	item.Brief.Reviewer = a.ID
	validate(true)
	n := 1
	review := testChangeReview{Command: &n, Reason: "required replacement is missing, see finding"}
	r.TestChanges = []testChangeReview{review}
	validate(false)
	a.Lens = quality
	validate(false)
	a.Lens = tests
	r.MutationSkip = "only test manifests changed"
	validate(true)
	n = 0
	validate(false)
	n = 1
	r.TestChanges = append(r.TestChanges, review)
	validate(false)
}

func TestComparisonSummaryIsBounded(t *testing.T) {
	old := []testResult{{"pkg", strings.Repeat("payload", 1024), "passed"}}
	for i := 0; i < 1000; i++ {
		old = append(old, testResult{"pkg", fmt.Sprintf("case-%d", i), "passed"})
	}
	current := []testResult{{"pkg", "new", "passed"}}
	diff := compareTests(old, current)
	if diff.Missing != len(old) || len(diff.Examples) != 10 || strings.Contains(string(encode(diff)), "case-999") || strings.Contains(string(encode(diff)), "payload") {
		t.Fatal("comparison contains full inventory", diff)
	}
	if compareTests(current, current).needsReview() {
		t.Fatal("unchanged selection")
	}
}

func TestMutationDistinguishesSurvivorsFromInvalidExperiments(t *testing.T) {
	goal := testKey{"pkg", "target"}
	clean := testOutcomes{goal: "passed", {"pkg", "other"}: "passed"}
	for _, tc := range []struct {
		target, other string
		exit          int
		want          string
	}{
		{"failed", "passed", 1, "caught"},
		{"passed", "passed", 0, "survived"},
		{"passed", "failed", 1, "invalid"},
		{"failed", "failed", 1, "invalid"},
		{"failed", "skipped", 1, "invalid"},
		{"skipped", "passed", 0, "invalid"},
		{"error", "passed", 1, "invalid"},
		{"failed", "passed", 0, "invalid"},
		{"failed", "passed", 124, "invalid"},
	} {
		r := commandResult{Exit: &tc.exit, Outcome: "exited", Passed: tc.exit == 0 && tc.target == "passed", Tests: []testResult{{"pkg", "target", tc.target}, {"pkg", "other", tc.other}}}
		if got, err := mutationOutcome(clean, r, goal); got != tc.want || (err == nil) != (got != "invalid") {
			t.Errorf("%+v: %s, %v", tc, got, err)
		}
		r.ReportError = "incomplete"
		if got, err := mutationOutcome(clean, r, goal); got != "invalid" || err == nil {
			t.Fatal("accepted broken report")
		}
	}
}
