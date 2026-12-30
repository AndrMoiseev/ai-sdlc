package apply

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// A target refers to a test in one command, not to the process exit status.
type testTarget struct {
	Criterion string    `json:"criterion"`
	Command   *int      `json:"command"`
	Suite     string    `json:"suite"`
	Test      string    `json:"test"`
	Mutation  *mutation `json:"mutation,omitempty"`
}

type mutation struct {
	File    string  `json:"file"`
	Find    string  `json:"find"`
	Replace *string `json:"replace"`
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
		if target.Mutation != nil {
			if err := target.Mutation.validateEdit(); err != nil {
				return err
			}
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
	Mutation string `json:"mutation,omitempty"`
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

func summarizeTests(r *commandResult, targets []testTarget) testSummary {
	s := testSummary{Command: r.Index}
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
		if target.Mutation != nil {
			selected.Mutation = "not_run"
		}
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

// Run exactly the configured command in a fresh copy. No new command or
// filter comes from the agent proposing a mutation.
func (cmd checkCommand) experiment(ctx context.Context, w gitWorktree, revision string, edit *mutation) (commandResult, error) {
	var result commandResult
	err := withExperimentTree(ctx, w.Worktree, revision, edit, func(root string) error {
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

// A failed build, a different failing test or a changed selection cannot
// establish sensitivity of this test. The reviewer still checks causality.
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
		if key == target && row.Outcome == "failed" {
			detected = true
		} else if row.Outcome != clean[key] {
			return "invalid", fmt.Errorf("unexpected %s for %s/%s", row.Outcome, row.Suite, row.Test)
		}
	}
	if detected && *changed.Exit == 1 {
		return "caught", nil
	}
	if !detected && changed.Passed {
		return "survived", errors.New("test passed with the mutation")
	}
	return "invalid", fmt.Errorf("inconsistent test result and exit code %d", *changed.Exit)
}

func (cmd checkCommand) verifyTests(ctx context.Context, w gitWorktree, tree string, r *commandResult, summary *testSummary, targets []testTarget) error {
	if err := summary.checkSelected(); err != nil {
		return err
	}
	if cmd.Report.Compare {
		base, err := cmd.experiment(ctx, w, w.Base, nil)
		if err != nil {
			return fmt.Errorf("cannot compare with base: %w", err)
		}
		if !base.Passed {
			return fmt.Errorf("base command failed: %s", base.Evidence)
		}
		summary.Comparison = compareTests(base.Tests, r.Tests)
	}
	if !slices.ContainsFunc(targets, func(t testTarget) bool { return t.Mutation != nil }) {
		return nil
	}

	// Check for differences introduced by isolation (ignored dependencies,
	// missing Git metadata, etc.) before attributing a failure to a mutation.
	control, err := cmd.experiment(ctx, w, tree, nil)
	if err != nil {
		return fmt.Errorf("mutation control: %w", err)
	}
	original := outcomes(r.Tests)
	if !control.Passed || !sameTests(original, control.Tests) {
		return errors.New("isolated control did not reproduce the successful test results")
	}
	for i, t := range targets {
		if t.Mutation == nil {
			continue
		}
		result, err := cmd.experiment(ctx, w, tree, t.Mutation)
		if err != nil {
			summary.Selected[i].Mutation = "invalid"
			return fmt.Errorf("mutation for %s: %w", t.Criterion, err)
		}
		outcome, err := mutationOutcome(original, result, testKey{t.Suite, t.Test})
		summary.Selected[i].Mutation = outcome
		if err != nil {
			return fmt.Errorf("%s: mutation %s for %s/%s: %w", t.Criterion, outcome, t.Suite, t.Test, err)
		}
	}
	return nil
}

func sameTests(want testOutcomes, tests []testResult) bool {
	if len(want) != len(tests) {
		return false
	}
	for _, row := range tests {
		if want[testKey{row.Suite, row.Test}] != row.Outcome {
			return false
		}
	}
	return true
}
