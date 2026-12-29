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
	requirements = "requirements"
)

type evidence struct {
	Criterion  string `json:"criterion"`
	Conditions string `json:"conditions"`
	Expected   string `json:"expected"`
	Observed   string `json:"observed"`
	Confirmed  *bool  `json:"confirmed"`
	Run        int64  `json:"run,omitempty"`
}
type finding struct {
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
type report struct {
	request
	Candidate int64      `json:"candidate,omitempty"`
	Outcome   string     `json:"outcome"`
	Text      string     `json:"text"`
	Evidence  []evidence `json:"evidence,omitempty"`
	Findings  []finding  `json:"findings,omitempty"`
	Verdicts  []verdict  `json:"verdicts,omitempty"`
}

func (s *state) evidenceFor(t *task, list []evidence, complete bool) error {
	seen := map[string]bool{}
	for _, v := range list {
		if seen[v.Criterion] || s.plan.Criteria[v.Criterion] == "" || blank(v.Conditions) || blank(v.Expected) || blank(v.Observed) || v.Confirmed == nil {
			return invalid("missing, duplicate or incomplete evidence for %q", v.Criterion)
		}
		if !*v.Confirmed {
			return notReady("unconfirmed criterion %s", v.Criterion)
		}
		seen[v.Criterion] = true
		if v.Run != 0 {
			r := s.runs[v.Run]
			if r == nil || t.Current == nil || r.Candidate != t.Current.ID || !r.finished || !r.Passed {
				return notReady("run %d does not confirm this candidate", v.Run)
			}
		}
	}
	if complete {
		for _, id := range t.Covers {
			if !seen[id] {
				return notReady("missing evidence for %s", id)
			}
		}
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
	for _, lens := range []string{quality, requirements} {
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
	if blank(r.Text) || r.Outcome != "submitted" && r.Outcome != "blocked" {
		return invalid("expected outcome and substantive text")
	}
	if r.Outcome == "blocked" {
		if r.Verdicts != nil || r.Findings != nil || r.Evidence != nil {
			return invalid("blocked reports use text to describe the obstacle")
		}
		return nil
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
		if r.Evidence != nil || r.Verdicts != nil || r.Findings == nil {
			return invalid("expected findings array")
		}
		for _, f := range r.Findings {
			if blank(f.Location) || blank(f.Basis) || blank(f.Effect) {
				return invalid("each finding needs location, basis and effect")
			}
		}
	case judge:
		if r.Findings != nil || r.Evidence != nil || r.Verdicts == nil {
			return invalid("expected verdicts array")
		}
		return s.checkVerdicts(v, r.Verdicts)
	}
	return nil
}

func (c *command) report(t *task) (any, error) {
	r, err := decode[report](c.Raw)
	if err != nil {
		return nil, err
	}
	a := c.assignments[r.Assignment]
	if a.ReportID != 0 && a.Report.Outcome == "submitted" {
		return nil, conflict("report already received")
	}
	if c.held(t.ID) && r.Outcome != "blocked" {
		return nil, notReady("task awaiting a decision")
	}
	received := time.Now().UTC()
	err = c.validateReport(t, a, r, received)
	if err == nil && r.Outcome == "submitted" {
		err = c.checkFiles(t)
	}
	if err != nil {
		// Preserve the original submission and its rejection for later analysis.
		return c.finish("report_rejected", c.Raw, err)
	}
	c.occurred = received.Format(time.RFC3339Nano)
	return c.finish("report_received", c.Raw, nil)
}

func (s *state) acceptReport(t *task, a *assignment, id int64, r report) error {
	a.ReportID = id
	a.Report = &r
	if r.Outcome == "blocked" {
		return nil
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
