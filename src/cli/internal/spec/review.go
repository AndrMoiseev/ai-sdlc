package spec

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
)

const (
	reviewerRole  = "sdd-spec.reviewer"
	judgeRole     = "sdd-spec.judge"
	architectRole = "sdd-spec.architect"
	explorerRole  = "sdd-spec.explorer"
)

var lenses = []string{"consistency", "simplicity"}

type reviewRequest struct {
	Request string `json:"request"`
	Scope   string `json:"scope"`
}
type reviewSummary struct {
	ID           string          `json:"review_id"`
	Stage        string          `json:"stage"`
	Version      materialVersion `json:"version"`
	CheckID      int64           `json:"check_id"`
	LastDecision string          `json:"last_decision,omitempty"`
	Status       string          `json:"status"`
	Missing      []string        `json:"missing"`
	OpenFindings []string        `json:"open_findings"`
	Limitations  []string        `json:"limitations"`
	Summary      string          `json:"summary,omitempty"`
}

type review struct {
	reviewSummary
	reviewRequest
	Outcomes    []outcome          `json:"outcomes"`
	Reports     []*agentAssignment `json:"reports"`
	decisionIDs []string           // reconstructed when the review opens
}

type outcome struct {
	ID           string `json:"finding_id"`
	Status       string `json:"status"`
	Reason       string `json:"reason"`
	Verification string `json:"verification,omitempty"`
	Question     string `json:"question_id,omitempty"`
}
type reviewFinish struct {
	ID          string    `json:"review_id"`
	Summary     string    `json:"summary"`
	Limitations []string  `json:"limitations"`
	Outcomes    []outcome `json:"outcomes"`
}

func (p *preparation) review(id string) *review {
	for _, r := range p.reviews {
		if r.ID == id {
			return r
		}
	}
	return nil
}
func (p *preparation) latestReview() *review {
	if len(p.reviews) == 0 {
		return nil
	}
	return p.reviews[len(p.reviews)-1]
}

func (p *preparation) applyReview(e processlog.Event) error {
	switch e.Type {
	case "review_started":
		r := &review{Reports: []*agentAssignment{}, Outcomes: []outcome{}}
		if err := json.Unmarshal(e.Data, r); err != nil {
			return err
		}
		r.decisionIDs = p.decisionIDs()
		p.reviews = append(p.reviews, r)
	case "report_received":
		var data receivedReport
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		assignment := p.agentAssignment(e.AssignmentID)
		if assignment == nil {
			return fmt.Errorf("missing assignment %s", e.AssignmentID)
		}
		assignment.Report = &data.Report
		assignment.Version = data.Version
		if r := p.review(data.Review); r != nil {
			r.Reports = append(r.Reports, assignment)
		}
	case "finding_assessed":
		var data struct {
			Review string `json:"review_id"`
			outcome
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		r := p.review(data.Review)
		if r == nil {
			return fmt.Errorf("missing review %s", data.Review)
		}
		for i, prior := range r.Outcomes {
			if prior.ID == data.ID {
				r.Outcomes[i] = data.outcome
				return nil
			}
		}
		r.Outcomes = append(r.Outcomes, data.outcome)
	case "review_finished":
		var s reviewSummary
		if err := json.Unmarshal(e.Data, &s); err != nil {
			return err
		}
		r := p.review(s.ID)
		if r == nil {
			return fmt.Errorf("missing review %s", s.ID)
		}
		r.reviewSummary = s
	}
	return nil
}

func (a *action) startReview(input reviewRequest) (object, error) {
	if input.Request == "" || input.Scope == "" {
		return nil, invalid("request and scope are required")
	}
	if r := a.latestReview(); r != nil && r.Status == "active" {
		return nil, conflict("finish %s before starting another review", r.ID)
	}
	if !a.checked {
		return nil, conflict("check the available materials before review")
	}
	s := reviewSummary{ID: fmt.Sprintf("R-%d", len(a.reviews)+1), Stage: a.stage, CheckID: a.check.ID,
		Version: a.version(true), Status: "active", Missing: []string{}, OpenFindings: []string{}, Limitations: []string{}}
	if len(a.decisions) > 0 {
		s.LastDecision = a.decisions[len(a.decisions)-1].ID
	}
	a.record("review_started", struct {
		reviewSummary
		reviewRequest
	}{s, input})
	return object{"review_id": s.ID, "stage": s.Stage, "version": s.Version, "lenses": lenses}, nil
}

func (r *review) lastReport(lens string) *agentAssignment {
	for i := len(r.Reports) - 1; i >= 0; i-- {
		if a := r.Reports[i]; a.Lens == lens {
			return a
		}
	}
	return nil
}

func (r *review) findings() map[string]finding {
	findings := map[string]finding{}
	for _, lens := range lenses {
		if a := r.lastReport(lens); a != nil {
			for i, f := range a.Report.Findings {
				findings[findingID(a.ID, i)] = f
			}
		}
	}
	return findings
}

func (r *review) gaps() []string {
	missing := []string{}
	need := slices.Clone(lenses)
	findings := r.findings()
	if len(findings) > 0 {
		need = append(need, "")
	}
	for _, lens := range need {
		label := lens
		if label == "" {
			label = "judge"
		}
		a := r.lastReport(lens)
		if a == nil {
			missing = append(missing, label+": no report")
			continue
		}
		if a.Report.Status != "complete" {
			missing = append(missing, label+": partial report")
		}
		if a.Version == nil || !r.Version.sameCommit(*a.Version) || r.Version.Dirty || a.Version.Dirty {
			missing = append(missing, label+": identical Git inputs not confirmed")
		}
		if lens == "" {
			for _, j := range a.Report.Judgments {
				for _, id := range j.IDs {
					delete(findings, id)
				}
			}
			if len(findings) > 0 {
				missing = append(missing, "judge: incomplete finding coverage")
			}
		}
	}
	return missing
}

func (a *action) finishReview(input reviewFinish) (object, error) {
	if !reviewID.MatchString(input.ID) || input.Summary == "" || input.Limitations == nil || input.Outcomes == nil {
		return nil, invalid("expected review_id, summary, limitations and outcomes")
	}
	r := a.review(input.ID)
	if r == nil {
		return nil, missing("review " + input.ID)
	}
	findings := r.findings()
	open := []string{}
	for _, o := range input.Outcomes {
		if _, ok := findings[o.ID]; !ok {
			return nil, invalid("unknown or duplicate finding %q", o.ID)
		}
		delete(findings, o.ID)
		if o.Reason == "" || !slices.Contains([]string{"fixed", "dismissed", "open", "pending_user"}, o.Status) {
			return nil, invalid("each finding needs status and reason")
		}
		if (o.Status == "fixed") != (o.Verification != "") || (o.Status == "pending_user") != (o.Question != "") {
			return nil, invalid("fixed needs verification and pending_user needs question_id")
		}
		if o.Status == "pending_user" {
			if q := a.question(o.Question); q == nil || q.Status == "closed" {
				return nil, conflict("expected an open question for %s", o.ID)
			}
		}
		if o.Status == "pending_user" || o.Status == "open" {
			open = append(open, o.ID)
		}
	}
	if len(findings) > 0 {
		return nil, invalid("supply one outcome for every finding")
	}
	s := r.reviewSummary
	s.Status, s.Summary, s.Limitations, s.OpenFindings = "complete", input.Summary, input.Limitations, open
	s.Missing = r.gaps()
	if len(s.Missing) > 0 {
		s.Status = "partial"
	}
	for _, o := range input.Outcomes {
		a.record("finding_assessed", struct {
			Review string `json:"review_id"`
			outcome
		}{r.ID, o})
	}
	a.record("review_finished", s)
	return object{"review_id": r.ID, "status": s.Status, "missing": s.Missing, "open_findings": open, "version": r.Version}, nil
}
