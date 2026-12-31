package apply

import (
	"fmt"
	"slices"
)

const briefAuthor = "sdd-apply.brief-author"

// The journal holds the identity and decisions, never the document. A loaded
// document is cached only within a single reconstruction of the task.
type briefRecord struct {
	ID       int64  `json:"id"`
	Digest   string `json:"digest"`
	Revision string `json:"revision"`
	Base     string `json:"base"`
	Approval int64  `json:"approval,omitempty"`
	Returned int64  `json:"returned,omitempty"`
	Reviewer string `json:"reviewer,omitempty"` // latest assignment in the approving session
	document *taskBrief
}

func (b *briefRecord) read() (*taskBrief, error) {
	if b.document == nil {
		doc, err := loadBrief(b.Digest)
		if err != nil {
			return nil, notReady("cannot verify brief %d: %v", b.ID, err)
		}
		b.document = doc
	}
	return b.document, nil
}

func (s *state) approvedBrief(t *task) (*taskBrief, error) {
	b := t.Brief
	if b == nil || b.Approval == 0 || b.Returned != 0 || b.Revision != s.plan.Revision {
		return nil, notReady("an approved brief for the current specification is required")
	}
	return b.read()
}

func (a *assignment) reviewsBrief() bool {
	return a.Role == reviewer && a.Lens == requirements && a.Candidate == 0
}

func (a *assignment) preparesBrief() bool {
	return a.Role == briefAuthor || a.reviewsBrief()
}

// While the executor writes, only an idle, read-only requirements reviewer
// may stay in the task tree. Closing the assignment would close its terminal.
func (s *state) waitingReviewer(t *task) *assignment {
	b := t.Brief
	if b == nil || b.Approval == 0 {
		return nil
	}
	a := s.assignments[b.Reviewer]
	if a == nil || a.Closed || a.Closing || a.SubmittedAt.IsZero() || a.BriefID != b.ID ||
		a.Role != reviewer || a.Lens != requirements || a.Worker == "" || a.Address == "" {
		return nil
	}
	return a
}

func (s *state) needsBriefReviewer(t *task) bool {
	a := s.assignments[t.Brief.Reviewer]
	if a != nil && !a.Closed {
		return false
	}
	return t.Correction || t.Current == nil || t.Current.Reports[requirements] == 0
}

func (s *state) reservePreparation(t *task, a *assignment) error {
	if s.questionVerdict(t) {
		return notReady("resolve the judge question before revising the brief")
	}
	if err := s.requireClosed(t); err != nil {
		return err
	}
	if a.Role == briefAuthor {
		if a.Lens != "" || a.Candidate != 0 || a.BriefID != 0 {
			return invalid("brief author does not take a lens, candidate or brief_id")
		}
		if t.Brief != nil && t.Brief.Approval != 0 && blank(a.Reason) {
			return invalid("explain why the approved brief needs revision")
		}
		return nil
	}
	b := t.Brief
	if b == nil || b.ID != a.BriefID || b.Revision != s.plan.Revision || b.Returned != 0 || a.Reason != "" {
		return notReady("review the current submitted brief by brief_id")
	}
	_, err := b.read()
	return err
}

// Keep the assignment IDs distinct so neither a late report nor retry of
// the first review can be interpreted as a verdict on the implementation.
func (s *state) bindReviewer(t *task, a *assignment) error {
	prev := s.waitingReviewer(t)
	if prev == nil {
		return notReady("have a requirements reviewer check brief %d before reviewing code", t.Brief.ID)
	}
	if a.Previous != "" || a.BriefID != t.Brief.ID || a.ParentModel != "" || a.ParentEffort != "" {
		return invalid("use the approved brief_id and candidate, without previous or launch settings")
	}
	a.Previous = prev.ID
	a.Worker, a.Address, a.Profile = prev.Worker, prev.Address, prev.Profile
	return nil
}

func (s *state) checkReviewer(t *task, a *assignment) error {
	b := t.Brief
	if b == nil || b.Approval == 0 || a.BriefID != b.ID || b.Reviewer != a.ID ||
		a.Role != reviewer || a.Lens != requirements || a.Candidate == 0 {
		return conflict("reviewer is not assigned to the approved brief")
	}
	approval := s.events[b.Approval]
	first := s.assignments[approval.AssignmentID]
	if first == nil || !first.reviewsBrief() || first.BriefID != b.ID || first.Worker != a.Worker ||
		first.Address != a.Address || first.Process != a.Process || first.Task != a.Task {
		return conflict("implementation requires the session that approved brief %d", b.ID)
	}
	return nil
}

func (c *command) checkPreparation(t *task, a *assignment, r *report) error {
	tree, _, err := gitSnapshot(c.key.Project, t.gitWorktree)
	if err != nil {
		return err
	}
	if tree != a.InputTree {
		return conflict("task files changed during brief preparation")
	}
	if a.reviewsBrief() {
		_, err := t.Brief.read()
		return err
	}
	if err := c.validateBrief(t, r.Brief); err != nil {
		return err
	}
	r.BriefDigest, err = saveBrief(r.Brief)
	return err
}

func (s *state) acceptPreparation(t *task, a *assignment, id int64, r report) error {
	if a.Role == briefAuthor {
		if r.BriefDigest == "" || r.Brief != nil {
			return fmt.Errorf("brief document reference required")
		}
		t.Brief = &briefRecord{ID: id, Digest: r.BriefDigest, Revision: a.Revision, Base: t.Base}
		t.Current, t.Correction = nil, t.Executor != ""
		return nil
	}
	b := t.Brief
	if b == nil || b.ID != r.BriefID || a.BriefID != b.ID || r.Findings == nil {
		return fmt.Errorf("review does not match submitted brief")
	}
	if len(r.Findings) != 0 {
		b.Returned, b.Approval, b.Reviewer = id, 0, ""
		return nil
	}
	b.Approval, b.Reviewer = id, a.ID
	if v := t.Current; v != nil {
		// A replacement session cannot inherit someone else's verdict.
		delete(v.Reports, requirements)
		delete(v.Reports, judge)
	}
	return nil
}

func (b *taskBrief) requireTargets(targets []testTarget) error {
	for _, target := range targets {
		if !slices.ContainsFunc(b.Evidence, func(e briefEvidence) bool { return e.Criterion == target.Criterion }) {
			return invalid("test target %s outside approved brief", target.Criterion)
		}
	}
	for _, e := range b.Evidence {
		if !slices.Contains(e.Required, "automated-test") {
			continue
		}
		if !slices.ContainsFunc(targets, func(t testTarget) bool {
			return t.Criterion == e.Criterion
		}) {
			return notReady("brief requires a named test for %s", e.Criterion)
		}
	}
	return nil
}

// Check observations again at submission and transfer. A green unrelated
// command or a target from another run cannot discharge a brief obligation.
func (b *taskBrief) checkResults(run *runResult) error {
	for _, e := range b.Evidence {
		if !slices.Contains(e.Required, "automated-test") {
			continue
		}
		if run == nil || !slices.ContainsFunc(run.Tests, func(summary testSummary) bool {
			return slices.ContainsFunc(summary.Selected, func(result selectedTest) bool {
				return result.Criterion == e.Criterion && result.Outcome == "passed"
			})
		}) {
			return notReady("missing required test result for %s", e.Criterion)
		}
	}
	return nil
}
