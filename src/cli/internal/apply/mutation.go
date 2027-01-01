package apply

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

type mutationRequest struct {
	request
	Candidate int64 `json:"candidate"`
	testTarget
	Mutation mutation `json:"mutation"`
}

type mutationResult struct {
	ID        int64 `json:"id,omitempty"`
	Candidate int64 `json:"candidate"`
	Run       int64 `json:"run"`
	testTarget
	Mutation mutation `json:"mutation"`
	Outcome  string   `json:"outcome"`
}

type equivalentMutation struct {
	Mutation int64  `json:"mutation"`
	Reason   string `json:"reason"`
}

func (s *state) recordMutation(t *task, e processlog.Event, data json.RawMessage) error {
	a := s.assignments[e.AssignmentID]
	var m mutationResult
	if a == nil || !a.reviewsTests() || a.Task != t.ID || a.Worker != e.WorkerID || a.Closed || !a.SubmittedAt.IsZero() ||
		json.Unmarshal(data, &m) != nil || t.Current == nil || m.Candidate != a.Candidate || m.Candidate != t.Current.ID || m.Run != t.Current.Run {
		return fmt.Errorf("mutation outside its test review")
	}
	m.ID = e.ID
	a.Mutations = append(a.Mutations, m)
	return nil
}

// A surviving mutant is a lead, not an automatic rejection. The reviewer
// must either demonstrate lost coverage or explain why it is equivalent.
func (a *assignment) checkMutations(v *candidate, r report) error {
	pending := map[int64]bool{}
	valid := false
	for _, m := range a.Mutations {
		if m.Candidate != v.ID || m.Run != v.Run {
			return conflict("obsolete mutation result")
		}
		switch m.Outcome {
		case "survived":
			pending[m.ID] = true
			valid = true
		case "caught":
			valid = true
		}
	}
	if !valid && len(a.Mutations) != 0 {
		return notReady("invalid experiments cannot establish coverage; retry or report blocked")
	}
	if !valid && blank(r.MutationSkip) {
		return notReady("run a mutation or explain in mutation_skip why no experiment applies")
	}
	if valid && r.MutationSkip != "" {
		return invalid("mutation_skip conflicts with completed experiments")
	}
	for _, f := range r.Findings {
		if f.Mutation == 0 {
			continue
		}
		if !pending[f.Mutation] {
			return invalid("finding must reference a unique surviving mutation of this test review")
		}
		delete(pending, f.Mutation)
	}
	for _, e := range r.Equivalent {
		if !pending[e.Mutation] || blank(e.Reason) {
			return invalid("explain a unique surviving equivalent mutation")
		}
		delete(pending, e.Mutation)
	}
	for id := range pending {
		return notReady("address surviving mutation %d in findings or equivalent", id)
	}
	return nil
}

// Every selected test must react to a violation of the obligation it claims.
// For an INV, the selected tests together must also detect each listed case.
// A reported gap can go to the judge for repair, but cannot count as proof.
func (s *state) checkMutationCoverage(v *candidate, experiments []mutationResult, gaps []finding) error {
	run := s.runs[v.Run]
	if run == nil {
		return notReady("missing regression for mutation review")
	}
	type link struct {
		criterion string
		command   int
		testKey
	}
	selected := map[link]bool{}
	cases := map[string][]bool{}
	for _, summary := range run.Tests {
		for _, test := range summary.Selected {
			selected[link{test.Criterion, summary.Command, testKey{test.Suite, test.Test}}] = false
			if examples := s.plan.Counterexamples[test.Criterion]; len(examples) > 0 {
				cases[test.Criterion] = make([]bool, len(examples))
			}
		}
	}
	for _, m := range experiments {
		if m.Command == nil || m.Candidate != v.ID || m.Run != v.Run {
			continue
		}
		if m.Outcome != "caught" && !(m.Outcome == "survived" && slices.ContainsFunc(gaps, func(f finding) bool {
			return f.Mutation == m.ID
		})) {
			continue
		}
		key := link{m.Criterion, *m.Command, testKey{m.Suite, m.Test}}
		if _, claimed := selected[key]; !claimed {
			continue
		}
		selected[key] = true
		if n := m.Mutation.Counterexample; n > 0 && n <= len(cases[m.Criterion]) {
			cases[m.Criterion][n-1] = true
		}
	}
	for k, covered := range selected {
		if !covered {
			return notReady("missing mutation evidence for %s, command %d, %s/%s", k.criterion, k.command, k.suite, k.name)
		}
	}
	for id, coverage := range cases {
		if i := slices.Index(coverage, false); i >= 0 {
			return notReady("missing mutation evidence for %s counterexample %d", id, i+1)
		}
	}
	return nil
}

func (c *command) mutationInputs(t *task, q mutationRequest) (checkCommand, string, error) {
	a := c.assignments[q.Assignment]
	v := t.Current
	if a == nil || !a.reviewsTests() || a.ID != c.Assignment || c.who.worker == "" || !a.SubmittedAt.IsZero() || a.TestWorktree == nil ||
		v == nil || v.ID != a.Candidate || v.ID != q.Candidate || v.Checks != t.Checks || v.Confirmed == 0 || v.Submission == 0 || v.NeedEvidence || c.held(t.ID) {
		return checkCommand{}, "", conflict("mutation requires active tests review of a confirmed candidate")
	}
	if err := c.authorizeWorker(); err != nil {
		return checkCommand{}, "", err
	}
	if err := q.Mutation.validateEdit(); err != nil {
		return checkCommand{}, "", err
	}
	if err := c.validateTargets(runRequest{Checks: t.Checks, Targets: []testTarget{q.testTarget}}); err != nil {
		return checkCommand{}, "", err
	}
	b, err := c.approvedBrief(t)
	if err != nil {
		return checkCommand{}, "", err
	}
	if !slices.ContainsFunc(b.Evidence, func(e briefEvidence) bool { return e.Criterion == q.Criterion }) {
		return checkCommand{}, "", invalid("criterion outside reviewed brief")
	}
	if err = q.Mutation.checkViolation(c.plan.Counterexamples[q.Criterion]); err != nil {
		return checkCommand{}, "", err
	}
	if err = c.checkFiles(t); err != nil {
		return checkCommand{}, "", err
	}
	if err = a.checkTestTree(c.key.Project, t); err != nil {
		return checkCommand{}, "", err
	}
	run := c.runs[v.Run]
	if run != nil && run.finished && run.Passed && run.Candidate == v.ID && run.Checks == v.Checks {
		for _, summary := range run.Tests {
			if summary.Command == *q.Command && summary.Digest != "" {
				return c.checks[t.Checks].Commands[*q.Command], summary.Digest, nil
			}
		}
	}
	return checkCommand{}, "", notReady("missing test summary for the confirmed run")
}

func (c *command) mutate(t *task) (any, error) {
	q, err := decode[mutationRequest](c.Raw)
	if err != nil {
		return nil, err
	}
	cmd, digest, err := c.mutationInputs(t, q)
	if err != nil {
		return nil, err
	}
	a := c.assignments[q.Assignment]
	m := mutationResult{testTarget: q.testTarget, Mutation: q.Mutation, Candidate: q.Candidate, Run: t.Current.Run}
	// The review checkout is locked for this operation. Release the journal
	// while running tests so the other lenses can work independently.
	if err = c.commit(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var experimentErr error
	root := c.key.Project
	if err = c.watch(cancel, func() {
		m.Outcome, experimentErr = a.experiment(ctx, root, cmd, digest, q)
	}, func() error {
		current := c.tasks[c.Task]
		if c.held(c.Task) || current.Current == nil || current.Current.Run != m.Run || current.Current.Confirmed == 0 {
			return conflict("test review suspended")
		}
		return c.authorizeWorker()
	}); err != nil {
		return nil, err
	}
	if err = c.begin(); err != nil {
		return nil, err
	}
	if _, _, err = c.mutationInputs(c.tasks[c.Task], q); err != nil {
		return nil, err
	}
	if experimentErr != nil {
		m.Outcome = "invalid"
	}
	return c.finish("mutation_finished", m, experimentErr)
}

func (a *assignment) experiment(ctx context.Context, root string, cmd checkCommand, digest string, q mutationRequest) (string, error) {
	dir := a.TestWorktree.Worktree
	cwd, err := cmd.directory(dir)
	if err != nil {
		return "invalid", err
	}
	run := func() commandResult {
		r := commandResult{Cwd: cwd}
		cmd.execute(ctx, &r, dir)
		return r
	}
	control := run()
	key := testKey{q.Suite, q.Test}
	clean := outcomes(control.Tests)
	if !control.Passed || testDigest(control.Tests) != digest || clean[key] != "passed" {
		return "invalid", notReady("control did not reproduce the confirmed tests and passing target")
	}
	if err = a.verifyTestSnapshot(root); err != nil {
		return "invalid", err
	}
	listing, err := gitRun(dir, "ls-tree", "-rz", "--full-tree", a.InputTree, "--", ":(literal)"+q.Mutation.File)
	if err != nil {
		return "invalid", err
	}
	if _, err = experimentFiles(listing, &q.Mutation); err != nil {
		return "invalid", err
	}
	path := filepath.Join(dir, q.Mutation.File)
	original, err := os.ReadFile(path)
	if err != nil {
		return "invalid", err
	}
	changed, err := q.Mutation.editText(original)
	if err != nil {
		return "invalid", err
	}
	if err = ctx.Err(); err != nil {
		return "invalid", err
	}
	if err = replaceReviewFile(path, original, changed); err != nil {
		return "invalid", err
	}
	result := run()
	if err = replaceReviewFile(path, changed, original); err != nil {
		return "invalid", err
	}
	if err = a.verifyTestSnapshot(root); err != nil {
		return "invalid", err
	}
	if restored := run(); !restored.Passed || testDigest(restored.Tests) != digest {
		return "invalid", notReady("restored code did not reproduce the passing control")
	}
	return mutationOutcome(clean, result, key)
}

// Replace only the expected bytes. Rename keeps writes local even when
// the original file shares an inode with another checkout.
func replaceReviewFile(path string, want, next []byte) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return conflict("unsafe mutation path")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return conflict("expected a regular mutation target")
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(current, want) {
		return conflict("mutation target changed unexpectedly; inspect the review worktree")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".sdd-mutation-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(next)
	if err = errors.Join(err, f.Chmod(info.Mode().Perm()), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
