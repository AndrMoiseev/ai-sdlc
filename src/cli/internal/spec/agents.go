package spec

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/google/uuid"
)

type worker struct {
	ID      string `json:"worker_id"`
	Address string `json:"terminal_address,omitempty"`
	Role    string `json:"role"`
	Review  string `json:"review_id,omitempty"`
	Lens    string `json:"lens,omitempty"`
	Profile string `json:"profile"`
	CLI     string `json:"cli"`
	Model   string `json:"model,omitempty"`
	Effort  string `json:"reasoning_effort,omitempty"`
	Session string `json:"-"`
	Current string `json:"-"`
	Closed  bool   `json:"-"`
}

type agentAssignment struct {
	ID        string           `json:"assignment_id"`
	WorkerID  string           `json:"worker_id"`
	Role      string           `json:"role"`
	Text      string           `json:"text"`
	Review    string           `json:"review_id,omitempty"`
	Lens      string           `json:"lens,omitempty"`
	Previous  string           `json:"previous_assignment_id,omitempty"`
	Delivered bool             `json:"delivered"`
	Report    *agentReport     `json:"report"`
	Version   *materialVersion `json:"version,omitempty"`
}

func (p *preparation) worker(id string) *worker {
	for _, w := range p.workers {
		if w.ID == id {
			return w
		}
	}
	return nil
}
func (p *preparation) callerWorker(c caller) *worker {
	if c.worker != "" {
		return p.worker(c.worker)
	}
	if c.terminal != "" {
		for _, w := range p.workers {
			if !w.Closed && w.Address == c.terminal {
				return w
			}
		}
	}
	return nil
}
func (p *preparation) agentAssignment(id string) *agentAssignment {
	for _, a := range p.assignments {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (p *preparation) applyAgent(e processlog.Event) error {
	if e.Type == "worker_requested" {
		var w worker
		if err := json.Unmarshal(e.Data, &w); err != nil {
			return err
		}
		w.Session = e.ProcessSessionID
		p.workers = append(p.workers, &w)
		return nil
	}
	w := p.worker(e.WorkerID)
	if w == nil {
		return fmt.Errorf("missing worker %q", e.WorkerID)
	}
	switch e.Type {
	case "worker_started":
		return json.Unmarshal(e.Data, w)
	case "worker_closed":
		w.Closed = true
	case "assignment_created":
		var assignment agentAssignment
		if err := json.Unmarshal(e.Data, &assignment); err != nil {
			return err
		}
		p.assignments = append(p.assignments, &assignment)
		w.Current = assignment.ID
	case "assignment_delivered":
		assignment := p.agentAssignment(e.AssignmentID)
		if assignment == nil {
			return fmt.Errorf("missing assignment %s", e.AssignmentID)
		}
		assignment.Delivered = true
	case "assignment_reported":
		w.Current = ""
	}
	return nil
}

// AgentAction spans the two short transactions around an external Herdr call.
// The transport is shared. Only launches with a spec role take this path.
type AgentAction struct {
	Role, Review, Lens, Previous        string
	Session, Worker, Assignment, Change string
	Delivered                           bool
	key                                 processlog.Key
	actionID                            string
	caller                              caller
	worker                              worker
	ids                                 []int64
}

func (call *AgentAction) write(op string, record func(*action) error) error {
	db, err := processlog.Open(false, true)
	if err != nil {
		return err
	}
	if db == nil {
		return missing("local history")
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if call.actionID == "" {
		call.actionID = uuid.NewString()
		call.caller = currentCaller()
		call.key, err = bound(tx, call.caller.authorID(), "")
		if err != nil {
			return err
		}
		if call.key.Change == "" {
			return conflict("start specification preparation in the author session first")
		}
		call.Change = call.key.Change
	}
	p, err := load(tx, call.key)
	if err != nil {
		return err
	}
	if op != "" {
		if err = p.authorize(call.caller, op); err != nil {
			return err
		}
	}
	a := newAction(tx, p, call.caller)
	a.id, a.source = call.actionID, "agent"
	a.context.WorkerID, a.context.AssignmentID, a.context.Role = call.Worker, call.Assignment, call.Role
	if call.Session != "" && op == "" {
		a.context.ProcessSessionID = call.Session
	}
	if err = record(a); err != nil {
		return err
	}
	if a.err != nil {
		return a.err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	call.ids = append(call.ids, a.ids...)
	return nil
}

func (call *AgentAction) Request(project, workerID string, profile agent.Profile) error {
	call.Worker = workerID
	return call.write("open-session", func(a *action) error {
		if project != a.key.Project {
			return conflict("open the agent from the specification project")
		}
		if agent.RoleProfiles()[call.Role] != profile.Name {
			return invalid("profile %s does not match %s", profile.Name, call.Role)
		}
		switch call.Role {
		case explorerRole, architectRole:
			if call.Lens != "" || call.Review != "" {
				return invalid("explorers and architects do not take review or lens")
			}
		case reviewerRole, judgeRole:
			r := a.review(call.Review)
			if r == nil || r.Status != "active" {
				return conflict("expected an active review")
			}
			if call.Role == reviewerRole && !slices.Contains(lenses, call.Lens) || call.Role == judgeRole && call.Lens != "" {
				return invalid("only reviewers require --lens consistency or simplicity")
			}
			if call.Role == judgeRole && len(r.findings()) == 0 {
				return conflict("a judge needs recorded findings")
			}
		default:
			return invalid("unknown sdd-spec role")
		}
		call.Session = a.session
		call.worker = worker{ID: workerID, Profile: profile.Name, CLI: profile.CLI, Model: profile.Model, Effort: profile.Effort, Role: call.Role, Review: call.Review, Lens: call.Lens}
		// SessionStart can arrive before hc returns the terminal address.
		a.record("worker_requested", call.worker)
		return nil
	})
}

func (call *AgentAction) Started(address string) error {
	call.worker.Address = address
	return call.write("", func(a *action) error {
		a.record("worker_started", call.worker)
		return nil
	})
}

func (call *AgentAction) Before(op, workerID, address, session, text string) error {
	call.Worker = workerID
	return call.write(op, func(a *action) error {
		w := a.worker(workerID)
		if w == nil || w.Closed || w.Address != address || w.Session != session {
			return conflict("terminal is not assigned to this change")
		}
		call.Session, call.Role, call.Assignment = a.session, w.Role, w.Current
		a.context.Role, a.context.AssignmentID = w.Role, w.Current
		if op != "send-assignment" {
			return nil
		}
		if w.Session != a.session {
			return conflict("worker belongs to an earlier session, open a new worker")
		}
		if w.Current != "" {
			return conflict("inspect %s before retrying outstanding assignment %s", address, w.Current)
		}
		if call.Previous != "" {
			prev := a.agentAssignment(call.Previous)
			if prev == nil || prev.Report == nil || prev.Role != w.Role || prev.Lens != w.Lens || prev.Review != w.Review {
				return conflict("previous assignment must have a report for the same role, lens and review")
			}
		}
		if w.Review != "" {
			review := a.review(w.Review)
			if review == nil || review.Status != "active" {
				return conflict("review is closed")
			}
			for i := len(a.assignments) - 1; i >= 0; i-- {
				prev := a.assignments[i]
				if prev.Review != w.Review || prev.Lens != w.Lens {
					continue
				}
				if prev.Report == nil && !a.worker(prev.WorkerID).Closed {
					return conflict("outstanding assignment %s", prev.ID)
				}
				if prev.Report != nil && prev.ID != call.Previous {
					return conflict("use --previous %s to supplement the report", prev.ID)
				}
				if prev.Report != nil {
					break
				}
			}
		}
		id := fmt.Sprintf("A-%d", len(a.assignments)+1)
		call.Assignment, a.context.AssignmentID = id, id
		a.record("assignment_created", agentAssignment{ID: id, WorkerID: w.ID, Role: w.Role, Review: w.Review, Lens: w.Lens, Previous: call.Previous, Text: text})
		return nil
	})
}

func (call *AgentAction) Observed(kind string, data map[string]any) error {
	err := call.write("", func(a *action) error { a.record(kind, data); return nil })
	call.Delivered = kind == "assignment_delivered" && err == nil
	return err
}

func (call *AgentAction) EventIDs() []int64 { return call.ids }
