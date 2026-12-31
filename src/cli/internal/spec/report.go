package spec

import (
	"encoding/json"
	"fmt"
)

type fact struct {
	Text    string   `json:"text"`
	Sources []string `json:"sources"`
}
type finding struct {
	Location     string `json:"location"`
	Basis        string `json:"basis"`
	Problem      string `json:"problem"`
	Impact       string `json:"impact"`
	Measure      string `json:"measure"`
	Verification string `json:"verification"`
}
type judgment struct {
	IDs          []string `json:"finding_ids"`
	Problem      string   `json:"problem"`
	Measure      string   `json:"measure"`
	Reason       string   `json:"reason"`
	Verification string   `json:"verification"`
}
type agentReport struct {
	Status      string     `json:"status"`
	Text        string     `json:"text"`
	Limitations []string   `json:"limitations"`
	Facts       []fact     `json:"facts"`
	Gaps        []string   `json:"gaps"`
	Findings    []finding  `json:"findings"`
	Judgments   []judgment `json:"judgments"`
}

// Preserve empty arrays in the original report without adding fields from
// other roles, e.g. a reviewer's explicit findings: [].
func (r agentReport) MarshalJSON() ([]byte, error) {
	data := object{"status": r.Status, "text": r.Text, "limitations": r.Limitations}
	if r.Facts != nil {
		data["facts"], data["gaps"] = r.Facts, r.Gaps
	}
	if r.Findings != nil {
		data["findings"] = r.Findings
	}
	if r.Judgments != nil {
		data["judgments"] = r.Judgments
	}
	return json.Marshal(data)
}

type receivedReport struct {
	Report  agentReport      `json:"report"`
	Review  string           `json:"review_id,omitempty"`
	Version *materialVersion `json:"version,omitempty"`
}

func findingID(assignment string, i int) string { return fmt.Sprintf("%s/%d", assignment, i+1) }

func (r agentReport) validate(role string, review *review) error {
	if (r.Status != "complete" && r.Status != "partial") || r.Text == "" || r.Limitations == nil || r.Status == "partial" && len(r.Limitations) == 0 {
		return invalid("expected status, text and limitations, with a reason for a partial report")
	}
	research := role == explorerRole || role == architectRole
	if (r.Facts != nil) != research || (r.Gaps != nil) != research ||
		(r.Findings != nil) != (role == reviewerRole) || (r.Judgments != nil) != (role == judgeRole) {
		return invalid("report fields do not match role %s", role)
	}
	for _, f := range r.Facts {
		if f.Text == "" || f.Sources == nil {
			return invalid("each fact needs text and sources")
		}
	}
	for _, f := range r.Findings {
		if f.Location == "" || f.Basis == "" || f.Problem == "" || f.Impact == "" || f.Measure == "" || f.Verification == "" {
			return invalid("each finding needs location, basis, problem, impact, measure and verification")
		}
	}
	if role == judgeRole {
		findings := review.findings()
		for _, j := range r.Judgments {
			if len(j.IDs) == 0 || j.Reason == "" || j.Verification == "" ||
				j.Problem != "confirmed" && j.Problem != "rejected" || j.Measure != "required" && j.Measure != "rejected" {
				return invalid("invalid judgment, supply finding_ids, problem, measure, reason and verification")
			}
			for _, id := range j.IDs {
				if _, ok := findings[id]; !ok {
					return invalid("unknown or duplicate finding %s", id)
				}
				delete(findings, id)
			}
		}
		if r.Status == "complete" && len(findings) > 0 {
			return invalid("a complete judgment must address all findings")
		}
	}
	return nil
}

func (a *action) report(c caller, id string, input agentReport) (object, error) {
	assignment := a.agentAssignment(id)
	if assignment == nil {
		return nil, missing("assignment " + id)
	}
	w := a.worker(c.worker)
	if a.session == "" || w == nil || w.Closed || w.Address != c.terminal || w.ID != assignment.WorkerID || w.Current != id || assignment.Report != nil {
		return nil, conflict("expected the assigned worker with an outstanding assignment")
	}
	if w.Session != a.session || c.process != "" && c.process != w.Session {
		return nil, conflict("worker belongs to another process")
	}
	r := a.review(assignment.Review)
	if assignment.Review != "" && (r == nil || r.Status != "active") {
		return nil, conflict("review is closed")
	}
	if err := input.validate(w.Role, r); err != nil {
		return nil, err
	}
	data := receivedReport{Report: input, Review: assignment.Review}
	if r != nil {
		v := a.version(true)
		data.Version = &v
	}
	a.context.Role, a.context.WorkerID, a.context.AssignmentID = w.Role, w.ID, id
	reportID := a.record("report_received", data)
	ids := []string{}
	for i := range input.Findings {
		key := findingID(id, i)
		ids = append(ids, key)
		a.record("finding_reported", object{"report_id": reportID, "position": i + 1, "finding_id": key, "review_id": assignment.Review})
	}
	for i, j := range input.Judgments {
		a.record("judgment_reported", object{"report_id": reportID, "position": i + 1, "finding_ids": j.IDs, "review_id": assignment.Review})
	}
	a.record("assignment_reported", object{"status": input.Status})
	return object{"assignment_id": id, "status": input.Status, "finding_ids": ids}, nil
}
