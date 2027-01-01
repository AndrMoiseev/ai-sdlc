package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/google/uuid"
)

type startRequest struct {
	Assignment string   `json:"assignment"`
	Target     string   `json:"target_stage"`
	Decisions  []choice `json:"decisions"`
}
type askRequest struct {
	Text           string `json:"text"`
	Context        string `json:"context"`
	Recommendation string `json:"recommendation,omitempty"`
	ID             string `json:"question_id,omitempty"`
	Progress       string `json:"progress,omitempty"`
	NextStep       string `json:"next_step,omitempty"`
}
type decideRequest struct {
	Actor     string           `json:"actor"`
	Answer    string           `json:"answer"`
	Decisions []choice         `json:"decisions"`
	Questions []questionChange `json:"questions"`
	Target    string           `json:"target_stage"`
}
type questionChange struct {
	ID     string `json:"question_id"`
	Text   string `json:"text,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}
type progressRequest struct {
	Progress  string `json:"progress,omitempty"`
	NextStep  string `json:"next_step,omitempty"`
	NextStage string `json:"next_stage,omitempty"`
	Reason    string `json:"reason,omitempty"`
}
type finishRequest struct {
	Status     string `json:"status"`
	Summary    string `json:"summary"`
	NextStep   string `json:"next_step,omitempty"`
	Complete   *bool  `json:"requirements_complete,omitempty"`
	Assessment string `json:"assessment,omitempty"`
}

func (a *action) start(c caller, input startRequest, version string) (object, error) {
	first := a.lastID == 0
	revision := a.status == "completed" || a.status == "cancelled"
	if (first || revision || len(input.Decisions) > 0) && input.Assignment == "" {
		return nil, invalid("assignment is required for new work, revision or initial decisions")
	}
	if input.Target != "" && !slices.Contains(stages, input.Target) {
		return nil, invalid("invalid target_stage")
	}
	if a.status == "waiting" && (input.Assignment != "" || input.Target != "") {
		return nil, conflict("handle the current question through decide")
	}
	if err := a.validateChoices("user", input.Decisions, nil); err != nil {
		return nil, err
	}
	for _, d := range input.Decisions {
		if d.Type != "decision" {
			return nil, invalid("use decide to revise an existing decision")
		}
	}
	author := c.authorID()
	key, err := bound(a.tx, author, "")
	if err != nil {
		return nil, err
	}
	if key.Change != "" && key != a.key {
		return nil, conflict("pause or finish %s first", key.Change)
	}
	if first {
		if _, err := os.Lstat(filepath.Join(a.root(), journalPath)); err == nil {
			return nil, conflict("decisions.jsonl already exists without local history")
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	if a.session != "" && a.author != author {
		a.record("session_finished", object{"status": "paused", "reason": "replaced"})
	}
	if a.session == "" {
		reason := "resume"
		if first {
			reason = "new"
			a.context.Stage = stages[0]
		} else if revision {
			reason = "revision"
		}
		a.context.ProcessSessionID = uuid.NewString()
		a.record("session_started", object{"reason": reason, "cli_version": version, "author": author})
	}
	if input.Target == "" {
		input.Target = a.target
	}
	if first && input.Target == "" {
		input.Target = "plan"
	}
	if input.Assignment == "" {
		input.Assignment = a.assignment
	}
	if first || input.Assignment != a.assignment || input.Target != a.target {
		a.record("assignment_changed", object{"assignment": input.Assignment, "target_stage": input.Target})
	}
	if first {
		a.record("stage_started", object{})
	}
	if len(input.Decisions) > 0 {
		a.record("answer_received", object{"answer": input.Assignment})
	}
	ids := a.choices("user", input.Decisions)
	return object{"process_session_id": a.session, "decision_ids": ids, "state": a.state(false)}, nil
}

func (a *action) ask(q askRequest) (object, error) {
	if q.Text == "" || q.Context == "" {
		return nil, invalid("text and context are required")
	}
	if a.nextQuestion != "" && q.ID != a.nextQuestion {
		return nil, conflict("repeat only %s while waiting", a.nextQuestion)
	}
	kind, status := "question_opened", "open"
	if q.ID == "" {
		q.ID = fmt.Sprintf("Q-%d", len(a.questions)+1)
	} else {
		if !questionID.MatchString(q.ID) {
			return nil, invalid("invalid question_id")
		}
		existing := a.question(q.ID)
		if existing == nil || existing.Status == "closed" {
			return nil, conflict("expected an open question")
		}
		kind, status = "question_updated", existing.Status
	}
	a.record(kind, questionChange{ID: q.ID, Text: q.Text, Status: status})
	selected := object{"question_id": q.ID, "context": q.Context}
	if q.Recommendation != "" {
		selected["recommendation"] = q.Recommendation
	}
	a.record("question_selected", selected)
	if q.Progress != "" || q.NextStep != "" {
		a.record("progress_saved", progressRequest{Progress: q.Progress, NextStep: q.NextStep})
	}
	if a.status != "waiting" {
		a.record("waiting_started", object{"question_id": q.ID})
	}
	return object{"question_id": q.ID, "status": a.status}, nil
}

func (p *preparation) validateQuestions(changes []questionChange) error {
	seen := map[string]bool{}
	for _, q := range changes {
		if q.ID != "" {
			if !questionID.MatchString(q.ID) || seen[q.ID] {
				return invalid("invalid or duplicate question %q", q.ID)
			}
			seen[q.ID] = true
			current := p.question(q.ID)
			if current == nil || (current.Status == "closed") != (q.Status == "open") {
				return conflict("cannot set %s to %s", q.ID, q.Status)
			}
		} else if q.Status != "open" {
			return invalid("question_id is required")
		}
		if q.Status != "closed" && q.Reason != "" {
			return invalid("only closed questions take a reason")
		}
		switch q.Status {
		case "partial", "open":
			if q.Text == "" {
				return invalid("text is required for %s questions", q.Status)
			}
		case "deferred", "closed":
			if q.Text != "" || q.Status == "closed" && q.Reason == "" {
				return invalid("defer by ID or close by ID with reason")
			}
		default:
			return invalid("invalid question status")
		}
	}
	return nil
}

func (a *action) decide(input decideRequest) (object, error) {
	if len(input.Decisions)+len(input.Questions) == 0 && input.Target == "" {
		return nil, invalid("expected decisions, questions or target_stage")
	}
	switch input.Actor {
	case "user":
		if input.Answer == "" {
			return nil, invalid("expected a verbatim answer")
		}
		if input.Target != "" && !slices.Contains(stages, input.Target) {
			return nil, invalid("invalid target_stage")
		}
	case "orchestrator":
		if input.Answer != "" || input.Target != "" {
			return nil, invalid("only user answers may change target_stage or include answer")
		}
	default:
		return nil, invalid("expected actor user or orchestrator")
	}
	if err := a.validateQuestions(input.Questions); err != nil {
		return nil, err
	}
	if err := a.validateChoices(input.Actor, input.Decisions, input.Questions); err != nil {
		return nil, err
	}
	if input.Actor == "user" {
		data := object{"answer": input.Answer}
		if a.nextQuestion != "" {
			data["question_id"] = a.nextQuestion
		}
		a.record("answer_received", data)
	}
	ids := a.choices(input.Actor, input.Decisions)
	opened := []string{}
	for _, q := range input.Questions {
		kind := "question_updated"
		if q.ID == "" {
			q.ID = fmt.Sprintf("Q-%d", len(a.questions)+1)
			opened = append(opened, q.ID)
			kind = "question_opened"
		} else if q.Status == "closed" {
			kind = "question_closed"
		}
		a.record(kind, q)
		if q.ID == a.nextQuestion {
			a.record("waiting_finished", object{"question_id": q.ID})
		}
	}
	if input.Target != "" && input.Target != a.target {
		a.record("assignment_changed", object{"assignment": a.assignment, "target_stage": input.Target})
	}
	return object{"decision_ids": ids, "question_ids": opened, "status": a.status}, nil
}

func (a *action) progressTo(input progressRequest) (object, error) {
	if input.Progress == "" || input.NextStep == "" {
		return nil, invalid("progress and next_step are required")
	}
	from, to := slices.Index(stages, a.stage), slices.Index(stages, input.NextStage)
	if input.NextStage != "" && (to < 0 || to == from) {
		return nil, invalid("expected a different next_stage")
	}
	if to > from {
		if to > from+1 || to > slices.Index(stages, a.target) {
			return nil, conflict("advance one stage within target_stage")
		}
		if !a.checked || a.check.Stage != a.stage {
			return nil, conflict("check the current stage first")
		}
	}
	back := to >= 0 && to < from
	if back != (input.Reason != "") {
		return nil, invalid("reason is required only for a return to an earlier stage")
	}
	a.record("progress_saved", progressRequest{Progress: input.Progress, NextStep: input.NextStep})
	if to >= 0 {
		if back {
			a.record("revision_started", object{"previous_stage": a.stage, "reason": input.Reason})
		} else {
			a.record("stage_completed", object{})
		}
		a.context.Stage = input.NextStage
		a.record("stage_started", object{})
	}
	return object{"stage": a.stage, "progress": a.progress, "next_step": a.nextStep}, nil
}

func (p *preparation) validateFinish(input finishRequest) error {
	if input.Summary == "" {
		return invalid("summary is required")
	}
	if input.Status != "completed" && (input.Assessment != "" || input.Complete != nil) {
		return invalid("only completed takes a requirements assessment")
	}
	if (input.Status == "paused") != (input.NextStep != "") {
		return invalid("next_step is required only for paused")
	}
	switch input.Status {
	case "paused", "cancelled":
		return nil
	case "completed":
		if input.Complete == nil || !*input.Complete || input.Assessment == "" {
			return invalid("expected requirements_complete: true and assessment")
		}
		if p.stage != p.target || len(p.openQuestions()) != 0 {
			return conflict("reach target_stage and resolve all questions first")
		}
		for _, r := range p.reviews {
			if r.Status == "active" || len(r.OpenFindings) > 0 {
				return conflict("resolve review %s first", r.ID)
			}
		}
		return nil
	default:
		return invalid("expected paused, completed or cancelled")
	}
}

func (a *action) finish(input finishRequest) (object, error) {
	var id any
	if input.Status == "completed" {
		id = a.check.ID
		a.record("requirements_assessed", object{"requirements_complete": true, "assessment": input.Assessment})
		a.record("stage_completed", object{})
	}
	a.record("session_finished", input)
	ready, reason := a.readiness()
	result := object{"status": a.status, "summary": a.summary, "stage": a.stage, "ready": ready, "check_id": id}
	if reason != "" {
		result["ready_reason"] = reason
	}
	return result, nil
}
