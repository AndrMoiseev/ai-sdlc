package apply

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
)

// A target refers to a test in one command, not to the process exit status.
type testTarget struct {
	Criterion string `json:"criterion"`
	Command   *int   `json:"command"`
	Suite     string `json:"suite"`
	Test      string `json:"test"`
}

type mutation struct {
	Counterexample int     `json:"counterexample,omitempty"`
	Violation      string  `json:"violation,omitempty"`
	File           string  `json:"file"`
	Find           string  `json:"find"`
	Replace        *string `json:"replace"`
}

func (m mutation) checkViolation(cases []string) error {
	if m.Counterexample < 0 || m.Counterexample > len(cases) {
		return invalid("unknown counterexample %d for this obligation", m.Counterexample)
	}
	if (m.Counterexample == 0) == blank(m.Violation) {
		return invalid("identify one counterexample by number or describe the violation")
	}
	return nil
}

func (s *state) validateTargets(q runRequest) error {
	commands := s.checks[q.Checks].Commands
	seen := make(map[string]bool)
	for _, target := range q.Targets {
		if target.Command == nil || *target.Command < 0 || *target.Command >= len(commands) || commands[*target.Command].Report == nil {
			return invalid("target requires a command index with a test report")
		}
		if s.plan.Criteria[target.Criterion] == "" || blank(target.Test) || blank(target.Suite) {
			return invalid("target requires an active criterion, suite and test")
		}
		key := string(encode(target))
		if seen[key] {
			return invalid("duplicate test target for %s", target.Criterion)
		}
		seen[key] = true
	}
	return nil
}

// Only this projection survives the run. Raw reports and the two full sets of
// names are needed during comparison, never for replaying the journal.
type testSummary struct {
	Digest     string          `json:"digest"`
	Command    int             `json:"command"`
	Passed     int             `json:"passed"`
	Skipped    int             `json:"skipped"`
	Failed     int             `json:"failed"`
	Errors     int             `json:"errors"`
	Flaky      int             `json:"flaky"`
	Selected   []selectedTest  `json:"selected,omitempty"`
	Comparison *testComparison `json:"comparison,omitempty"`
}

type selectedTest struct {
	Criterion string `json:"criterion"`
	testResult
}

type testComparison struct {
	Added    int          `json:"added"`
	Restored int          `json:"restored"`
	Missing  int          `json:"missing"`
	Skipped  int          `json:"newly_skipped"`
	Examples []testResult `json:"examples,omitempty"`
}

type testKey struct{ suite, name string }
type testOutcomes map[testKey]string

func outcomes(rows []testResult) testOutcomes {
	out := make(testOutcomes, len(rows))
	for _, row := range rows {
		out[testKey{row.Suite, row.Test}] = row.Outcome
	}
	return out
}

func (d *testComparison) needsReview() bool {
	return d != nil && (d.Missing > 0 || d.Skipped > 0)
}

func compareTests(before, after []testResult) *testComparison {
	old, current := outcomes(before), outcomes(after)
	d := &testComparison{}
	example := func(r testResult) {
		// Parameterized cases sometimes embed entire payloads in names.
		if len(d.Examples) < 10 && len(r.Suite)+len(r.Test) <= 512 {
			d.Examples = append(d.Examples, r)
		}
	}
	for _, row := range before {
		if current[testKey{row.Suite, row.Test}] == "" {
			d.Missing++
			row.Outcome = "missing"
			example(row)
		}
	}
	for _, row := range after {
		prev := old[testKey{row.Suite, row.Test}]
		if prev == "" {
			d.Added++
		}
		if row.Outcome == "skipped" && prev != "skipped" {
			d.Skipped++
			example(row)
		} else if prev == "skipped" && row.Outcome == "passed" {
			d.Restored++
		}
	}
	return d
}

// Compare the control with the original run without retaining every test name.
func testDigest(rows []testResult) string {
	ordered := append([]testResult(nil), rows...)
	sort.Slice(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if a.Suite != b.Suite {
			return a.Suite < b.Suite
		}
		return a.Test < b.Test
	})
	return fmt.Sprintf("%x", sha256.Sum256(encode(ordered)))
}

func summarizeTests(r *commandResult, targets []testTarget) testSummary {
	s := testSummary{Command: r.Index, Digest: testDigest(r.Tests)}
	for _, row := range r.Tests {
		switch row.Outcome {
		case "passed":
			s.Passed++
		case "skipped":
			s.Skipped++
		case "failed":
			s.Failed++
		case "error":
			s.Errors++
		case "flaky":
			s.Flaky++
		}
	}
	actual := outcomes(r.Tests)
	for _, target := range targets {
		status := actual[testKey{target.Suite, target.Test}]
		if status == "" {
			status = "missing"
		}
		selected := selectedTest{Criterion: target.Criterion, testResult: testResult{Suite: target.Suite, Test: target.Test, Outcome: status}}
		s.Selected = append(s.Selected, selected)
	}
	return s
}

func (s *testSummary) checkSelected() error {
	for _, t := range s.Selected {
		if t.Outcome != "passed" {
			return fmt.Errorf("%s: selected test %s/%s is %s", t.Criterion, t.Suite, t.Test, t.Outcome)
		}
	}
	return nil
}

// Repeat the registered command on the baseline without changing a checkout.
func (cmd checkCommand) baseline(ctx context.Context, w gitWorktree) (commandResult, error) {
	var result commandResult
	err := withExperimentTree(ctx, w.Worktree, w.Base, func(root string) error {
		dir, err := cmd.directory(root)
		if err != nil {
			return err
		}
		result.Cwd = dir
		cmd.execute(ctx, &result, root)
		if result.ReportError != "" {
			return errors.New(result.ReportError)
		}
		if result.Outcome != "exited" || result.Exit == nil {
			return fmt.Errorf("experiment %s: %s", result.Outcome, result.Evidence)
		}
		return nil
	})
	return result, err
}

// Several tests can detect the same defect. A failure elsewhere alone cannot
// establish sensitivity of the nominated test. The reviewer checks causality.
func mutationOutcome(clean testOutcomes, changed commandResult, target testKey) (string, error) {
	if changed.Outcome != "exited" || changed.Exit == nil || changed.ReportError != "" || clean[target] != "passed" {
		return "invalid", errors.New("incomplete experiment or control")
	}
	if len(changed.Tests) != len(clean) {
		return "invalid", fmt.Errorf("test count changed from %d to %d", len(clean), len(changed.Tests))
	}
	detected := false
	for _, row := range changed.Tests {
		key := testKey{row.Suite, row.Test}
		if clean[key] == "passed" && row.Outcome == "failed" {
			detected = detected || key == target
		} else if row.Outcome != clean[key] {
			return "invalid", fmt.Errorf("unexpected %s for %s/%s", row.Outcome, row.Suite, row.Test)
		}
	}
	if detected && *changed.Exit == 1 {
		return "caught", nil
	}
	if !detected && changed.Passed && *changed.Exit == 0 {
		return "survived", nil
	}
	return "invalid", fmt.Errorf("inconsistent test result and exit code %d", *changed.Exit)
}

func (cmd checkCommand) verifyTests(ctx context.Context, w gitWorktree, r *commandResult, summary *testSummary) error {
	if err := summary.checkSelected(); err != nil {
		return err
	}
	if cmd.Report.Compare {
		base, err := cmd.baseline(ctx, w)
		if err != nil {
			return fmt.Errorf("cannot compare with base: %w", err)
		}
		if !base.Passed {
			return fmt.Errorf("base command failed: %s", base.Evidence)
		}
		summary.Comparison = compareTests(base.Tests, r.Tests)
	}
	return nil
}
