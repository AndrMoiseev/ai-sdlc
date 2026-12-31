package apply

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

const (
	executor     = "sdd-apply.executor"
	reviewer     = "sdd-apply.reviewer"
	judge        = "sdd-apply.judge"
	quality      = "quality"
	tests        = "tests"
	requirements = "requirements"
)

var reviewLenses = [...]string{requirements, quality, tests}

type evidence struct {
	Criterion  string `json:"criterion"`
	Conditions string `json:"conditions"`
	Expected   string `json:"expected"`
	Observed   string `json:"observed"`
	Confirmed  *bool  `json:"confirmed"`
	Run        int64  `json:"run,omitempty"`
}
type finding struct {
	Mutation   int64  `json:"mutation,omitempty"`
	Location   string `json:"location"`
	Basis      string `json:"basis"`
	Effect     string `json:"effect"`
	Suggestion string `json:"suggestion,omitempty"`
}
type verdict struct {
	Findings []string `json:"findings"`
	Decision string   `json:"decision"`
	Reason   string   `json:"reason"`
}
type testChangeReview struct {
	Command *int   `json:"command"`
	Reason  string `json:"reason"`
}
type report struct {
	request
	Brief        *taskBrief           `json:"brief,omitempty"`
	BriefID      int64                `json:"brief_id,omitempty"`
	BriefDigest  string               `json:"brief_digest,omitempty"`
	Candidate    int64                `json:"candidate,omitempty"`
	Outcome      string               `json:"outcome"`
	Text         string               `json:"text"`
	Evidence     []evidence           `json:"evidence,omitempty"`
	Findings     []finding            `json:"findings,omitempty"`
	Verdicts     []verdict            `json:"verdicts,omitempty"`
	MutationSkip string               `json:"mutation_skip,omitempty"`
	Equivalent   []equivalentMutation `json:"equivalent,omitempty"`
	TestChanges  []testChangeReview   `json:"test_changes,omitempty"`
}

func (s *state) evidenceFor(t *task, list []evidence, complete bool) error {
	runs := map[string]int64{}
	for _, v := range list {
		if _, seen := runs[v.Criterion]; seen || s.plan.Criteria[v.Criterion] == "" || blank(v.Conditions) || blank(v.Expected) || blank(v.Observed) || v.Confirmed == nil {
			return invalid("missing, duplicate or incomplete evidence for %q", v.Criterion)
		}
		if !*v.Confirmed {
			return notReady("unconfirmed criterion %s", v.Criterion)
		}
		runs[v.Criterion] = v.Run
		if v.Run != 0 {
			r := s.runs[v.Run]
			if r == nil || t.Current == nil || r.Candidate != t.Current.ID || t.Current.Run != v.Run || !r.finished || !r.Passed {
				return notReady("run %d does not confirm this candidate", v.Run)
			}
		}
	}
	if !complete {
		return nil
	}
	b, err := s.approvedBrief(t)
	if err != nil {
		return err
	}
	for _, e := range b.Evidence {
		if _, seen := runs[e.Criterion]; !seen {
			return notReady("missing evidence for %s", e.Criterion)
		}
	}
	// A manual observation cannot replace a named test in the current run.
	if t.Current == nil {
		return notReady("missing candidate")
	}
	run := s.runs[t.Current.Run]
	if run == nil {
		return notReady("missing run")
	}
	if err := b.checkResults(run); err != nil {
		return err
	}
	for _, summary := range run.Tests {
		for _, target := range summary.Selected {
			if runs[target.Criterion] != t.Current.Run {
				return notReady("provide evidence from run %d for selected test of %s", t.Current.Run, target.Criterion)
			}
		}
	}
	return nil
}

func (r *runResult) checkTestChanges(reviews []testChangeReview) error {
	pending := make(map[int]bool)
	if r != nil {
		for _, summary := range r.Tests {
			if summary.Comparison.needsReview() {
				pending[summary.Command] = true
			}
		}
	}
	for _, review := range reviews {
		if review.Command == nil || !pending[*review.Command] || blank(review.Reason) {
			return invalid("test_changes requires a unique affected command and reason")
		}
		delete(pending, *review.Command)
	}
	for index := range pending {
		return notReady("tests review must address missing or newly skipped tests of command %d", index)
	}
	return nil
}

func (s *state) reportAt(id int64) *report {
	e := s.events[id]
	if e.Type != "report_received" {
		return nil
	}
	var f fact
	var r report
	if json.Unmarshal(e.Data, &f) != nil || json.Unmarshal(f.Result, &r) != nil || r.Outcome != "submitted" {
		return nil
	}
	return &r
}

func (s *state) findings(v *candidate) (map[string]finding, error) {
	all := map[string]finding{}
	for _, lens := range reviewLenses {
		id := v.Reports[lens]
		r := s.reportAt(id)
		if r == nil {
			return nil, notReady("missing %s review", lens)
		}
		for i, f := range r.Findings {
			all[fmt.Sprintf("%d/%d", id, i)] = f
		}
	}
	return all, nil
}

func (s *state) checkVerdicts(v *candidate, decisions []verdict) error {
	fs, err := s.findings(v)
	if err != nil {
		return err
	}
	if len(fs) == 0 {
		return conflict("nothing to adjudicate")
	}
	for _, d := range decisions {
		if len(d.Findings) == 0 || blank(d.Reason) || !slices.Contains([]string{"fix", "dismiss", "question"}, d.Decision) {
			return invalid("each verdict needs findings, decision and reason")
		}
		for _, id := range d.Findings {
			if _, ok := fs[id]; !ok {
				return invalid("unknown or repeated finding %s", id)
			}
			delete(fs, id)
		}
	}
	for id := range fs {
		return notReady("missing verdict for %s", id)
	}
	if !slices.ContainsFunc(decisions, func(d verdict) bool { return d.Decision != "dismiss" }) {
		review := s.assignments[s.events[v.Reports[tests]].AssignmentID]
		if review == nil || !review.reviewsTests() {
			return notReady("missing test review assignment")
		}
		return s.checkMutationCoverage(v, review.Mutations, nil)
	}
	return nil
}

func (s *state) reviewed(v *candidate) error {
	if v == nil || v.Submission == 0 || v.Confirmed == 0 || v.NeedEvidence {
		return notReady("missing submission, updated evidence or confirmed regression")
	}
	fs, err := s.findings(v)
	if err != nil || len(fs) == 0 {
		return err
	}
	r := s.reportAt(v.Reports[judge])
	if r == nil {
		return notReady("findings require a judge")
	}
	if err = s.checkVerdicts(v, r.Verdicts); err != nil {
		return err
	}
	for _, d := range r.Verdicts {
		if d.Decision != "dismiss" {
			return notReady("%s: %s", d.Decision, d.Reason)
		}
	}
	return nil
}

func (s *state) validateReport(t *task, a *assignment, r report, now time.Time) error {
	if r.BriefDigest != "" || r.Brief != nil && (a.Role != briefAuthor || r.Outcome != "submitted") || r.BriefID != 0 && !a.reviewsBrief() {
		return invalid("brief belongs to its author and brief_id to its initial review")
	}
	if !a.reviewsTests() || r.Outcome != "submitted" {
		if r.TestChanges != nil || r.MutationSkip != "" || r.Equivalent != nil {
			return invalid("only the tests reviewer can submit test_changes, mutation_skip or equivalent")
		}
		for _, f := range r.Findings {
			if f.Mutation != 0 {
				return invalid("mutation evidence belongs to tests review")
			}
		}
	}
	if blank(r.Text) || r.Outcome != "submitted" && r.Outcome != "blocked" {
		return invalid("expected outcome and substantive text")
	}
	if r.Outcome == "blocked" {
		if r.Verdicts != nil || r.Findings != nil || r.Evidence != nil {
			return invalid("blocked reports use text to describe the obstacle")
		}
		return nil
	}
	if a.preparesBrief() {
		if r.Candidate != 0 || r.Verdicts != nil || r.Evidence != nil || a.Revision != s.plan.Revision {
			return invalid("brief preparation must use the current revision without implementation results")
		}
		if a.Role == briefAuthor {
			if r.Brief == nil || r.Findings != nil {
				return invalid("expected a brief without findings")
			}
			return nil
		}
		if t.Brief == nil || r.BriefID != t.Brief.ID || r.BriefID != a.BriefID || t.Brief.Revision != a.Revision {
			return conflict("review must identify the current brief")
		}
		return validateFindings(r.Findings)
	}
	v := t.Current
	if v == nil || r.Candidate != v.ID || a.Role != executor && a.Candidate != v.ID {
		return conflict("wrong candidate")
	}
	switch a.Role {
	case executor:
		if r.Findings != nil || r.Verdicts != nil {
			return invalid("unexpected reviewer data")
		}
		if a.remaining(now) < 0 {
			return notReady("assignment deadline passed")
		}
		if run := s.runs[v.Run]; run == nil || !run.Passed || !run.finished || run.Candidate != v.ID || run.Checks != t.Checks || v.Checks != t.Checks {
			return notReady("successful complete run required")
		}
		return s.evidenceFor(t, r.Evidence, true)
	case reviewer:
		if a.Lens == requirements {
			if err := s.checkReviewer(t, a); err != nil {
				return err
			}
		}
		if a.reviewsTests() {
			if err := a.checkMutations(v, r); err != nil {
				return err
			}
			if err := s.checkMutationCoverage(v, a.Mutations, r.Findings); err != nil {
				return err
			}
			if err := s.runs[v.Run].checkTestChanges(r.TestChanges); err != nil {
				return err
			}
		}
		if r.Evidence != nil || r.Verdicts != nil {
			return invalid("expected findings array")
		}
		return validateFindings(r.Findings)
	case judge:
		if r.Findings != nil || r.Evidence != nil || r.Verdicts == nil {
			return invalid("expected verdicts array")
		}
		return s.checkVerdicts(v, r.Verdicts)
	}
	return nil
}

func validateFindings(findings []finding) error {
	if findings == nil {
		return invalid("expected findings array")
	}
	for _, f := range findings {
		if blank(f.Location) || blank(f.Basis) || blank(f.Effect) {
			return invalid("each finding needs location, basis and effect")
		}
	}
	return nil
}

func (c *command) report(t *task) (any, error) {
	r, err := decode[report](c.Raw)
	if err != nil {
		return nil, err
	}
	a := c.assignments[r.Assignment]
	if a.reviewsTests() {
		lock, err := lockGit(c.Project)
		if err != nil {
			return nil, err
		}
		defer lock.Close()
	}
	if a.ReportID != 0 && a.Report.Outcome == "submitted" {
		return nil, conflict("report already received")
	}
	if c.held(t.ID) && r.Outcome != "blocked" {
		return nil, notReady("task awaiting a decision")
	}
	received := time.Now().UTC()
	err = c.validateReport(t, a, r, received)
	if err == nil && r.Outcome == "submitted" {
		if a.preparesBrief() {
			err = c.checkPreparation(t, a, &r)
		} else {
			err = c.checkFiles(t)
			if err == nil && a.reviewsTests() {
				err = a.checkTestTree(c.key.Project, t)
			}
		}
	}
	var result any = c.Raw
	if r.Brief != nil || r.BriefDigest != "" {
		// Keep only the reference, including on rejected submissions.
		r.Brief = nil
		result = r
	}
	if err != nil {
		// Preserve the original submission and its rejection for later analysis.
		return c.finish("report_rejected", result, err)
	}
	c.occurred = received.Format(time.RFC3339Nano)
	return c.finish("report_received", result, nil)
}

func (s *state) acceptReport(t *task, a *assignment, id int64, r report) error {
	a.ReportID = id
	a.Report = &r
	if r.Outcome == "blocked" {
		return nil
	}
	if a.preparesBrief() {
		return s.acceptPreparation(t, a, id, r)
	}
	v := t.Current
	if v == nil || v.ID != r.Candidate {
		return fmt.Errorf("report without matching version")
	}
	switch a.Role {
	case executor:
		v.Submission = id
	case reviewer:
		v.Reports[a.Lens] = id
	case judge:
		v.Reports[judge] = id
		for _, d := range r.Verdicts {
			if d.Decision == "fix" {
				t.Correction = true
			}
		}
	}
	return nil
}

func (s *state) questionVerdict(t *task) bool {
	if t.Current == nil {
		return false
	}
	r := s.reportAt(t.Current.Reports[judge])
	if r == nil {
		return false
	}
	for _, v := range r.Verdicts {
		if v.Decision == "question" {
			return true
		}
	}
	return false
}

func (s *state) resolveVerdict(id string) {
	t := s.tasks[id]
	if !s.held(id) && s.questionVerdict(t) {
		// Reconsider all findings together in light of the user's decision.
		delete(t.Current.Reports, judge)
		t.Correction = false
	}
}
