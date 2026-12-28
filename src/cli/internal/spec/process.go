package spec

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/google/uuid"
)

const skill = "sdd-spec"

type object = map[string]any

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (f *failure) Error() string { return f.Message }
func invalid(format string, args ...any) error {
	return &failure{"invalid_request", fmt.Sprintf(format, args...)}
}
func conflict(format string, args ...any) error {
	return &failure{"conflict", fmt.Sprintf(format, args...)}
}
func missing(what string) error { return &failure{"not_found", what + " not found"} }
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type caller struct {
	session, thread, tool, terminal, worker, process string
}

func currentCaller() caller {
	return caller{os.Getenv("CODEX_SESSION_ID"), os.Getenv("CODEX_THREAD_ID"), os.Getenv("CODEX_TOOL_CALL_ID"),
		os.Getenv("HC_TERMINAL_ID"), os.Getenv("SDD_WORKER_ID"), os.Getenv("SDD_PROCESS_SESSION_ID")}
}

// A terminal identifies a non-Codex author. Plain shell invocations have no
// hook identity and can address a change explicitly from its project.
func (c caller) authorID() string {
	switch {
	case c.session != "":
		return "session:" + c.session
	case c.thread != "":
		return "thread:" + c.thread
	case c.terminal != "":
		return "terminal:" + c.terminal
	}
	return ""
}

type question struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

// preparation is rebuilt for each action. It is never persisted as a snapshot.
type preparation struct {
	key    processlog.Key
	lastID int64

	author, session, status     string
	assignment, target, stage   string
	progress, nextStep, summary string
	nextQuestion                string
	questions                   []question

	decisions            []*decisionEvent
	active               map[string]*decisionEvent
	answer, answerAction string

	check       *checkResult
	checked     bool
	reviews     []*review
	workers     []*worker
	assignments []*agentAssignment
}

func load(db processlog.Reader, key processlog.Key) (*preparation, error) {
	p := &preparation{key: key, active: map[string]*decisionEvent{}}
	if db == nil {
		return p, nil
	}
	events, err := processlog.History(db, key, 0, false)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		if err := p.apply(e); err != nil {
			return nil, fmt.Errorf("event %d (%s): %w", e.ID, e.Type, err)
		}
	}
	return p, nil
}

func (p *preparation) root() string {
	return filepath.Join(p.key.Project, "sdd", "changes", p.key.Change)
}
func (p *preparation) question(id string) *question {
	for i := range p.questions {
		if p.questions[i].ID == id {
			return &p.questions[i]
		}
	}
	return nil
}
func (p *preparation) openQuestions() []question {
	open := []question{}
	for _, q := range p.questions {
		if q.Status != "closed" {
			open = append(open, q)
		}
	}
	return open
}
func (p *preparation) decisionIDs() []string {
	ids := []string{}
	for _, d := range p.decisions {
		if p.active[d.ID] != nil {
			ids = append(ids, d.ID)
		}
	}
	return ids
}
func (p *preparation) state(reviewer bool) object {
	if p.lastID == 0 {
		return nil
	}
	ready, reason := p.readiness()
	agents := []object{}
	for _, w := range p.workers {
		if !w.Closed && w.Address != "" && !reviewer {
			agents = append(agents, object{"role": w.Role, "worker_id": w.ID, "terminal_address": w.Address, "assignment_id": nullable(w.Current)})
		}
	}
	var summary any
	if r := p.latestReview(); r != nil && !reviewer {
		summary = r.reviewSummary
	}
	result := object{
		"change": p.key.Change, "assignment": p.assignment, "target_stage": p.target,
		"status": p.status, "stage": p.stage, "progress": nullable(p.progress), "next_step": nullable(p.nextStep),
		"process_session_id": nullable(p.session), "summary": nullable(p.summary),
		"open_questions": p.openQuestions(), "next_question": nullable(p.nextQuestion), "decision_ids": p.decisionIDs(),
		"agents": agents, "check": p.check, "review": summary, "ready": ready,
	}
	if reason != "" {
		result["ready_reason"] = reason
	}
	return result
}

func (p *preparation) apply(e processlog.Event) error {
	p.lastID = e.ID
	switch e.Type {
	case "stage_started", "decision", "revision", "cancellation", "assignment_changed", "session_started":
		p.checked = false
	}
	switch e.Type {
	case "session_started":
		var data struct {
			Author string `json:"author"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		p.author, p.session, p.status, p.summary = data.Author, e.ProcessSessionID, "active", ""
		if p.nextQuestion != "" {
			p.status = "waiting"
		}
	case "session_finished":
		var data finishRequest
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		p.session, p.author, p.status, p.summary = "", "", data.Status, data.Summary
		if data.Status == "paused" {
			p.nextStep = data.NextStep
		}
		if data.Status == "completed" || data.Status == "cancelled" {
			p.nextStep, p.nextQuestion = "", ""
		}
	case "assignment_changed":
		var data startRequest
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		p.assignment, p.target = data.Assignment, data.Target
	case "stage_started":
		p.stage = e.Stage
	case "progress_saved":
		var data progressRequest
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		if data.Progress != "" {
			p.progress = data.Progress
		}
		if data.NextStep != "" {
			p.nextStep = data.NextStep
		}
	case "question_opened", "question_updated", "question_closed", "question_selected":
		var change questionChange
		if err := json.Unmarshal(e.Data, &change); err != nil {
			return err
		}
		if e.Type == "question_selected" {
			p.nextQuestion = change.ID
			break
		}
		q := p.question(change.ID)
		if q == nil {
			p.questions = append(p.questions, question{ID: change.ID})
			q = &p.questions[len(p.questions)-1]
		}
		if change.Text != "" {
			q.Text = change.Text
		}
		q.Status = change.Status
	case "waiting_started":
		p.status = "waiting"
	case "waiting_finished":
		p.status, p.nextQuestion = "active", ""
	case "answer_received":
		var data struct {
			Answer string `json:"answer"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return err
		}
		p.answer, p.answerAction = data.Answer, e.ActionID
	case "decision", "revision", "cancellation":
		var d decisionEvent
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		if d.Actor == "user" && p.answerAction == e.ActionID {
			d.Answer = p.answer
		}
		p.decisions = append(p.decisions, &d)
		delete(p.active, d.Supersedes)
		if d.Type != "cancellation" {
			p.active[d.ID] = &d
		}
	case "check_finished":
		var check checkResult
		if err := json.Unmarshal(e.Data, &check); err != nil {
			return err
		}
		check.ID = e.ID
		p.check = &check
		p.checked = check.Passed
	case "review_started", "review_finished", "finding_assessed", "report_received":
		return p.applyReview(e)
	case "worker_requested", "worker_started", "worker_closed", "assignment_created", "assignment_delivered", "assignment_reported":
		return p.applyAgent(e)
	}
	return nil
}

// Find the live process by the recorded identity, never by the hook cwd.
func bound(db processlog.Reader, author, session string) (processlog.Key, error) {
	var key processlog.Key
	if author == "" && session == "" {
		return key, nil
	}
	query := `SELECT project,"change",skill FROM events s WHERE skill=? AND type='session_started' AND `
	value := author
	if session != "" {
		query += "process_session_id=?"
		value = session
	} else {
		query += "json_extract(data,'$.author')=?"
	}
	err := db.QueryRow(query+` AND NOT EXISTS (SELECT 1 FROM events f WHERE f.process_session_id=s.process_session_id AND f.type='session_finished') ORDER BY id DESC LIMIT 1`, skill, value).Scan(&key.Project, &key.Change, &key.Skill)
	if errors.Is(err, sql.ErrNoRows) {
		return key, nil
	}
	return key, err
}

func (p *preparation) authorize(c caller, op string) error {
	if c.worker != "" || p.callerWorker(c) != nil {
		return conflict("an assigned agent cannot act as the author")
	}
	if op == "start" {
		return nil
	}
	if p.session == "" || c.authorID() != p.author {
		return conflict("run start in the author's session first")
	}
	if p.status == "waiting" && !slices.Contains([]string{"ask", "decide", "finish", "wait-session", "close-session", "interrupt-session"}, op) {
		return conflict("waiting for an answer to %s", p.nextQuestion)
	}
	return nil
}

type action struct {
	*preparation
	tx         *sql.Tx
	context    processlog.Context
	id, source string
	ids        []int64
	err        error
}

func newAction(tx *sql.Tx, p *preparation, c caller) *action {
	return &action{preparation: p, tx: tx, id: uuid.NewString(), source: "spec", ids: []int64{},
		context: processlog.Context{Key: p.key, ProcessSessionID: p.session, Stage: p.stage, Role: "orchestrator",
			SessionID: c.session, ThreadID: c.thread, ToolUseID: c.tool}}
}

// All effects of an action use the same transaction and the same replay code.
// Latch the first failure. No event IDs or result escape a rollback.
func (a *action) record(kind string, data any) int64 {
	if a.err != nil {
		return 0
	}
	raw, err := json.Marshal(data)
	if err != nil {
		a.err = err
		return 0
	}
	e := processlog.Event{ActionID: a.id, Context: a.context, Source: a.source, Type: kind, Data: raw}
	if err = e.Append(a.tx); err == nil {
		err = a.apply(e)
	}
	if err != nil {
		a.err = err
		return 0
	}
	a.ids = append(a.ids, e.ID)
	return e.ID
}
