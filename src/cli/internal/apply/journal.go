package apply

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/session"
)

type identity struct{ author, worker, terminal, process, session, thread string }

func currentIdentity() identity {
	c := identity{session: os.Getenv("CODEX_SESSION_ID"), thread: os.Getenv("CODEX_THREAD_ID"), terminal: os.Getenv("HC_TERMINAL_ID"), worker: os.Getenv("SDD_WORKER_ID"), process: os.Getenv("SDD_PROCESS_SESSION_ID")}
	switch {
	case c.session != "":
		c.author = "session:" + c.session
	case c.thread != "":
		c.author = "thread:" + c.thread
	case c.terminal != "":
		c.author = "terminal:" + c.terminal
	default:
		c.author = "local"
	}
	return c
}

// A fact only stores this operation's inputs and observations. There is no
// mutable task row. The same reducer runs on append and during recovery.
type fact struct {
	Op      string          `json:"operation"`
	Task    string          `json:"task,omitempty"`
	Basis   int64           `json:"basis,omitempty"`
	Cycle   int             `json:"cycle,omitempty"`
	Request json.RawMessage `json:"request,omitempty"`
	Result  json.RawMessage `json:"result"`
	Done    bool            `json:"done,omitempty"`
	Error   *failure        `json:"error,omitempty"`
}
type action struct {
	Action  string          `json:"action_id"`
	Op      string          `json:"operation"`
	Task    string          `json:"task,omitempty"`
	Request json.RawMessage `json:"request"`
	Last    string          `json:"last"`
	Result  json.RawMessage `json:"result"`
	ID      int64           `json:"event"`
	Done    bool            `json:"-"`
	Error   *failure        `json:"-"`
}
type command struct {
	input
	key processlog.Key
	who identity
	db  *sql.DB
	tx  *sql.Tx
	*state
	ids       []int64
	committed int
	occurred  string
}

func (i input) execute() (any, []int64, error) {
	c := &command{input: i, who: currentIdentity(), key: processlog.Key{Skill: skill, Project: i.Project, Change: i.Change}}
	db, err := processlog.Open(false, i.Op != "read")
	if err != nil {
		return nil, nil, err
	}
	if db == nil {
		return nil, nil, notReady("no local journal: use the working copy where the plan was prepared")
	}
	defer db.Close()
	c.db = db
	if err = c.identify(); err != nil {
		return nil, nil, err
	}
	if c.Op == "mutate" || c.Op == "prepare" || c.Op == "align" || c.Op == "transfer" {
		f, e := lockGit(c.Project)
		if e != nil {
			return nil, nil, e
		}
		defer f.Close()
	}
	if err = c.begin(); err != nil {
		return nil, nil, err
	}
	defer func() {
		if c.tx != nil {
			c.tx.Rollback()
		}
	}()
	result, err := c.dispatch()
	if c.tx != nil && (err == nil || c.completed()) {
		if e := c.commit(); e != nil {
			return nil, c.ids[:c.committed], e
		}
	}
	return result, c.ids[:c.committed], err
}

func (c *command) identify() error {
	// Herdr retains the worker name even when the host filters environment
	// variables. Never infer the original project from the task directory.
	if c.who.worker == "" && c.who.terminal != "" {
		err := c.db.QueryRow(`SELECT worker_id FROM events e WHERE skill=? AND type IN ('worker_started','worker_observed') AND json_extract(data,'$.result.address')=? AND NOT EXISTS (SELECT 1 FROM events f WHERE f.worker_id=e.worker_id AND f.type='worker_closed') ORDER BY id DESC LIMIT 1`, skill, c.who.terminal).Scan(&c.who.worker)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
	}
	if c.who.worker == "" {
		if c.Op == "mutate" || c.Op == "report" || c.Assignment != "" && c.Op == "run" {
			return conflict("assigned terminal required")
		}
		return nil
	}
	if c.Op != "report" && c.Op != "mutate" && c.Op != "run" && c.Op != "read" {
		return conflict("worker cannot operate as orchestrator")
	}
	if c.who.terminal == "" {
		return conflict("assigned terminal required")
	}
	worker, err := session.WorkerAt(c.who.terminal)
	if err != nil || worker != c.who.worker {
		return conflict("cannot confirm assigned Herdr worker")
	}
	var process string
	err = c.db.QueryRow(`SELECT project,process_session_id FROM events WHERE worker_id=? AND skill=? AND "change"=? AND type='assignment_requested' ORDER BY id DESC LIMIT 1`, worker, skill, c.Change).Scan(&c.key.Project, &process)
	if err != nil || c.who.process != "" && process != c.who.process {
		return conflict("worker belongs to another implementation")
	}
	return nil
}

func (c *command) begin() error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	c.tx = tx
	events, err := processlog.History(tx, c.key, 0, false)
	if err != nil {
		tx.Rollback()
		return err
	}
	s := newState()
	for _, e := range events {
		if err := s.consume(e); err != nil {
			tx.Rollback()
			return fmt.Errorf("event %d (%s): %w", e.ID, e.Type, err)
		}
	}
	c.state = s
	return nil
}

func (c *command) commit() error {
	err := c.tx.Commit()
	c.tx = nil
	if err == nil {
		c.committed = len(c.ids)
	}
	return err
}

func (c *command) completed() bool {
	return c.actions[c.Action] != nil && c.actions[c.Action].Done && len(c.ids) > c.committed
}

func (s *state) consume(e processlog.Event) error {
	var f fact
	if err := json.Unmarshal(e.Data, &f); err != nil {
		return err
	}
	if help[f.Op] == "" || len(f.Result) == 0 || f.Result[0] != '{' || e.ActionID == "" {
		return fmt.Errorf("missing operation or result")
	}
	a := s.actions[e.ActionID]
	if a == nil {
		if len(f.Request) == 0 {
			return fmt.Errorf("missing request")
		}
		a = &action{Action: e.ActionID, Op: f.Op, Task: f.Task, Request: f.Request}
		s.actions[e.ActionID] = a
	} else if a.Done || a.Op != f.Op || a.Task != f.Task {
		return fmt.Errorf("inconsistent action %s", e.ActionID)
	}
	a.Last, a.Result, a.ID, a.Error, a.Done = e.Type, f.Result, e.ID, f.Error, f.Done
	s.events[e.ID] = e
	now, err := time.Parse(time.RFC3339Nano, e.OccurredAt)
	if err != nil {
		return err
	}
	t := s.tasks[f.Task]
	if f.Task != "" && t == nil {
		return fmt.Errorf("unknown task %s", f.Task)
	}
	if s.plan == nil && e.Type != "plan_started" {
		return fmt.Errorf("missing starting plan")
	}
	if t == nil {
		switch f.Op {
		case "start", "sync", "checks", "hold", "answer", "accept", "add-task", "finish":
		default:
			return fmt.Errorf("missing task")
		}
		switch e.Type {
		case "plan_started", "plan_resumed", "plan_reconciled", "work_held", "answer_recorded", "checks_defined", "acceptance_recorded", "task_added", "plan_delivered":
		default:
			return fmt.Errorf("task event %s missing task", e.Type)
		}
	}
	return s.reduce(t, e, f, now)
}

// A report is already the event's result. Only a fingerprint of its exact
// request is needed for retry identity, including an externalized brief.
func (c *command) journalRequest() json.RawMessage {
	if c.Op == "report" || c.Op == "mutate" {
		return encode(object{"sha256": fmt.Sprintf("%x", sha256.Sum256(c.Raw))})
	}
	return c.Raw
}

func (c *command) append(kind string, result any, done bool, cause error) (int64, error) {
	f := fact{Op: c.Op, Task: c.Task, Basis: c.basis, Result: encode(result), Done: done, Error: problem(cause)}
	if c.actions[c.Action] == nil {
		f.Request = c.journalRequest()
	}
	ctx := processlog.Context{Key: c.key, ProcessSessionID: c.process, Stage: "implementation", Role: "orchestrator", SessionID: c.who.session, ThreadID: c.who.thread, ToolUseID: os.Getenv("CODEX_TOOL_CALL_ID")}
	if t := c.tasks[c.Task]; t != nil {
		f.Cycle = t.Cycle
	}
	if a := c.assignments[c.Assignment]; a != nil {
		ctx.WorkerID, ctx.AssignmentID = a.Worker, a.ID
		f.Cycle = a.Cycle
		if c.who.worker != "" {
			ctx.Role = a.Role
		}
	}
	if a, ok := result.(*assignment); ok {
		ctx.WorkerID, ctx.AssignmentID = a.Worker, a.ID
		f.Cycle = a.Cycle
	}
	e := processlog.Event{Context: ctx, OccurredAt: c.occurred, ActionID: c.Action, Type: kind, Source: "cli", Data: encode(f)}
	if err := e.Append(c.tx); err != nil {
		return 0, err
	}
	c.ids = append(c.ids, e.ID)
	if err := c.consume(e); err != nil {
		c.tx.Rollback()
		c.tx = nil
		return 0, err
	}
	return e.ID, nil
}

func (c *command) finish(kind string, result any, err error) (any, error) {
	if _, e := c.append(kind, result, true, err); e != nil {
		return nil, e
	}
	return c.reply(c.actions[c.Action])
}

func (c *command) reply(a *action) (any, error) {
	if a.Error != nil {
		return a.Result, a.Error
	}
	switch a.Op {
	case "start", "answer", "hold", "sync", "add-task":
		return c.view(), nil
	case "checks":
		return object{"checks": a.ID}, nil
	case "accept":
		return c.acceptanceResult(a.ID)
	case "assign":
		if worker := c.assignments[c.events[a.ID].AssignmentID]; worker != nil {
			return worker, nil
		}
	case "report":
		return object{"report": a.ID}, nil
	case "mutate":
		var m mutationResult
		if err := json.Unmarshal(a.Result, &m); err != nil {
			return nil, err
		}
		m.ID = a.ID
		return m, nil
	case "align":
		return c.alignedResult(a)
	}
	return a.Result, nil
}

// Reproduce the original plan view on a retry, even after later actions.
func (c *command) replayReply(a *action) (any, error) {
	switch a.Op {
	case "start", "answer", "hold", "sync", "add-task", "assign":
		snapshot := newState()
		ids := make([]int64, 0, len(c.events))
		for id := range c.events {
			if id <= a.ID {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		for _, id := range ids {
			if err := snapshot.consume(c.events[id]); err != nil {
				return nil, err
			}
		}
		c.state = snapshot
	}
	return c.reply(a)
}

func (c *command) dispatch() (any, error) {
	if c.Op == "read" {
		return c.read()
	}
	if c.plan == nil && c.Op != "start" {
		return nil, notReady("start a checked plan first")
	}
	if c.who.worker != "" {
		if err := c.authorizeWorker(); err != nil {
			return nil, err
		}
	} else if c.Op != "start" && c.author != c.who.author {
		return nil, conflict("use start in this session to resume the implementation")
	}
	a := c.actions[c.Action]
	if a != nil {
		if a.Op != c.Op || !bytes.Equal(a.Request, c.journalRequest()) {
			return nil, conflict("action_id already used with different input")
		}
		if a.Done {
			return c.replayReply(a)
		}
	}
	if c.Op == "start" {
		return c.start()
	}

	if c.delivered {
		return nil, conflict("plan already delivered")
	}
	t := c.tasks[c.Task]
	if c.Task != "" && t == nil {
		return nil, invalid("unknown task %q", c.Task)
	}
	if err := c.guardPending(); err != nil {
		return nil, err
	}
	switch c.Op {
	case "hold", "answer", "sync":
		return c.decide()
	case "checks":
		return c.defineChecks(t)
	case "accept", "add-task", "finish":
		return c.deliver()
	}
	if t == nil {
		return nil, invalid("task required")
	}
	if c.Op == "close" || c.Op == "observe" {
		return c.control(t)
	}
	if c.Op == "confirm" {
		return c.confirm(t)
	}
	if c.Op == "report" {
		return c.report(t)
	}
	if t.Commit != "" || t.Retired || c.held(t.ID) || !c.dependenciesReady(t) {
		return nil, notReady("task %s finished, held, or awaiting predecessors", t.ID)
	}
	switch c.Op {
	case "prepare":
		return c.prepare(t)
	case "assign":
		return c.assign(t)
	case "run":
		return c.run(t)
	case "mutate":
		return c.mutate(t)
	case "align":
		return c.align(t)
	case "transfer":
		return c.transfer(t)
	}
	return nil, invalid("unknown operation")
}

func (c *command) guardPending() error {
	for id, a := range c.actions {
		if a.Done || id == c.Action {
			continue
		}
		if a.Op == "prepare" && c.Op == "prepare" && c.branch == "" {
			return reconcile("resume branch creation %s first", id)
		}
		if c.Op == "sync" && a.Op != "run" && a.Op != "assign" {
			return reconcile("complete %s first", id)
		}
		if (a.Op == "run" || a.Op == "close") && c.Op == "confirm" {
			continue
		}
		if a.Op == "transfer" && (c.Op == "transfer" || c.Op == "sync" || c.Op == "checks" || c.Op == "hold" || c.Op == "answer" || a.Task == c.Task) {
			return reconcile("resume transfer %s first", id)
		}
		if c.Op == "hold" || c.Op == "answer" {
			continue
		}
		if a.Task != c.Task || c.Op == "observe" || c.Op == "close" || c.Op == "report" && a.Op == "assign" {
			continue
		}
		if a.Op == "assign" && (c.Op == "run" || c.Op == "mutate") {
			continue
		}
		if a.Op == "assign" && c.Op == "assign" && c.Task != "" {
			continue
		}
		return reconcile("pending %s action %s for %s", a.Op, id, a.Task)
	}
	return nil
}
