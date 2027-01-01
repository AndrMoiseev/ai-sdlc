package apply

import (
	"encoding/json"
	"regexp"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

type assessmentResult struct {
	Criterion  string  `json:"criterion"`
	Outcome    string  `json:"outcome"`
	Evidence   string  `json:"evidence"`
	References []int64 `json:"references"`
}
type acceptance struct {
	Action  string             `json:"action_id"`
	Commit  string             `json:"commit"`
	Results []assessmentResult `json:"results"`
}

func (s *state) validateAcceptance(a acceptance) error {
	seen := map[string]bool{}
	for _, r := range a.Results {
		if seen[r.Criterion] || s.plan.Criteria[r.Criterion] == "" || blank(r.Evidence) || r.References == nil || !slices.Contains([]string{"passed", "failed", "question", "unavailable"}, r.Outcome) {
			return invalid("invalid, unknown or duplicate result for %q", r.Criterion)
		}
		seen[r.Criterion] = true
		for i, id := range r.References {
			e := s.events[id]
			if slices.Contains(r.References[:i], id) || !slices.Contains([]string{"report_received", "command_finished", "run_finished", "run_confirmed", "task_transferred", "acceptance_recorded", "answer_recorded"}, e.Type) {
				return invalid("unknown or repeated evidence event %d", id)
			}
		}
	}
	for id := range s.plan.Criteria {
		if !seen[id] {
			return notReady("missing result for %s", id)
		}
	}
	return nil
}

func (s *state) accepted(id int64) (acceptance, error) {
	e := s.events[id]
	var a acceptance
	var f fact
	if e.Type != "acceptance_recorded" || json.Unmarshal(e.Data, &f) != nil || json.Unmarshal(f.Result, &a) != nil {
		return a, invalid("no acceptance %d", id)
	}
	return a, nil
}

func (s *state) acceptanceResult(id int64) (any, error) {
	a, err := s.accepted(id)
	if err != nil {
		return nil, err
	}
	missing := []string{}
	for _, r := range a.Results {
		if r.Outcome != "passed" {
			missing = append(missing, r.Criterion)
		}
	}
	return object{"acceptance": id, "unconfirmed": missing}, nil
}

var taskName = regexp.MustCompile("^TASK-[a-z0-9]+(-[a-z0-9]+)*$")

func (s *state) validateAddition(a acceptance, v spec.PlanTask) error {
	if !taskName.MatchString(v.ID) || s.tasks[v.ID] != nil || blank(v.Title) || blank(v.Description) || len(v.Covers) == 0 || v.DependsOn == nil {
		return invalid("expected a new TASK-id, title, description, covers and depends_on")
	}
	failed := map[string]bool{}
	for _, r := range a.Results {
		if r.Outcome == "failed" {
			failed[r.Criterion] = true
		}
	}
	for i, id := range v.Covers {
		if !failed[id] || slices.Contains(v.Covers[:i], id) {
			return invalid("duplicate criterion or no confirmed defect for %s", id)
		}
	}
	for i, id := range v.DependsOn {
		dep := s.tasks[id]
		if dep == nil || dep.Retired || dep.Commit == "" || slices.Contains(v.DependsOn[:i], id) {
			return invalid("unknown, unfinished or repeated dependency %s", id)
		}
	}
	for _, test := range v.Verification {
		if len(test.Criteria) == 0 || blank(test.TestDescription) {
			return invalid("incomplete verification")
		}
		for _, id := range test.Criteria {
			if !slices.Contains(v.Covers, id) {
				return invalid("verification outside correction scope")
			}
		}
	}
	return nil
}

func (c *command) deliveryHead() (string, error) {
	for _, p := range c.actions {
		if !p.Done {
			return "", reconcile("pending %s for %s", p.Op, p.Task)
		}
	}
	for _, q := range c.questions {
		if len(q.Tasks) > 0 {
			return "", notReady("unanswered question %d", q.ID)
		}
	}
	for _, t := range c.tasks {
		if err := c.requireClosed(t); err != nil {
			return "", err
		}
		if !t.Retired && t.Commit == "" {
			return "", notReady("unfinished task %s", t.ID)
		}
	}
	tip, err := gitBranchHead(c.Project, c.branch)
	if err != nil {
		return "", err
	}
	for _, t := range c.tasks {
		if t.Commit == "" {
			continue
		}
		ok, err := gitIsAncestor(c.Project, t.Commit, tip)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", conflict("branch lost task %s", t.ID)
		}
	}
	return tip, nil
}

func (c *command) deliver() (any, error) {
	tip, err := c.deliveryHead()
	if err != nil {
		return nil, err
	}
	if c.Op == "accept" {
		q, err := decode[acceptance](c.Raw)
		if err != nil {
			return nil, err
		}
		if q.Commit != tip {
			return nil, conflict("use current branch tip %s", tip)
		}
		if err = c.validateAcceptance(q); err != nil {
			return nil, err
		}
		if err := checkProjectRules(c.Project, tip, c.plan, q.Results); err != nil {
			return nil, err
		}
		return c.finish("acceptance_recorded", q, nil)
	}
	a, err := c.accepted(c.acceptance)
	if err != nil {
		return nil, notReady("complete acceptance first")
	}
	if a.Commit != tip {
		return nil, conflict("accept the changed branch again")
	}
	type reference struct {
		Action     string `json:"action_id"`
		Acceptance int64  `json:"acceptance"`
	}
	if c.Op == "add-task" {
		q, err := decode[struct {
			reference
			Reason   string        `json:"reason"`
			Addition spec.PlanTask `json:"addition"`
		}](c.Raw)
		if err != nil {
			return nil, err
		}
		if q.Acceptance != c.acceptance || blank(q.Reason) {
			return nil, invalid("current acceptance and reason required")
		}
		if err = c.validateAddition(a, q.Addition); err != nil {
			return nil, err
		}
		return c.finish("task_added", q.Addition, nil)
	}
	q, err := decode[reference](c.Raw)
	if err != nil {
		return nil, err
	}
	if q.Acceptance != c.acceptance {
		return nil, conflict("use latest acceptance")
	}
	for _, r := range a.Results {
		if r.Outcome != "passed" {
			return nil, notReady("unconfirmed criterion %s", r.Criterion)
		}
	}
	p, err := spec.ReadPlan(c.tx, c.Project, c.Change)
	if err != nil {
		return nil, notReady("%v", err)
	}
	if p.Revision != c.plan.Revision {
		return nil, notReady("sync the new specification revision and repeat acceptance")
	}
	result := object{"branch": c.branch, "commit": tip, "revision": p.Revision, "tasks": c.view()["tasks"], "results": a.Results}
	return c.finish("plan_delivered", result, nil)
}
