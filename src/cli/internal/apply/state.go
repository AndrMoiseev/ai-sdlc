package apply

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
)

type state struct {
	process, author, base, branch string
	basis                         int64
	plan                          *spec.CheckedPlan
	order                         []string
	tasks                         map[string]*task
	assignments                   map[string]*assignment
	questions                     map[int64]*question
	checks                        map[int64]*checkList
	common                        int64
	runs                          map[int64]*runResult
	actions                       map[string]*action
	events                        map[int64]processlog.Event
	acceptance                    int64
	delivered                     bool
}
type task struct {
	spec.PlanTask
	gitWorktree
	Added       bool         `json:"added,omitempty"`
	Origin      int64        `json:"origin"`
	Cycle       int          `json:"cycle"`
	MaxCycles   int          `json:"max_cycles,omitempty"`
	LimitSource string       `json:"limit_source,omitempty"`
	Extra       int          `json:"authorized_cycle,omitempty"`
	Checks      int64        `json:"checks,omitempty"`
	Brief       *briefRecord `json:"brief,omitempty"`
	Current     *candidate   `json:"candidate,omitempty"`
	Assignments []string     `json:"assignments,omitempty"`
	Executor    string       `json:"executor,omitempty"`
	Transfer    int64        `json:"transfer,omitempty"`
	Commit      string       `json:"commit,omitempty"`
	Conflict    int64        `json:"conflict,omitempty"`
	Paths       []string     `json:"conflicting_paths,omitempty"`
	Retired     bool         `json:"retired,omitempty"`
	Step        string       `json:"step"`
	Correction  bool         `json:"correction,omitempty"`
}
type candidate struct {
	ID           int64            `json:"candidate"`
	Tree         string           `json:"tree"`
	Paths        []string         `json:"paths"`
	Base         string           `json:"base"`
	Checks       int64            `json:"checks"`
	Basis        int64            `json:"basis"`
	Cycle        int              `json:"cycle"`
	Run          int64            `json:"run,omitempty"`
	Confirmed    int64            `json:"confirmation,omitempty"`
	Submission   int64            `json:"submission,omitempty"`
	Reports      map[string]int64 `json:"reports"`
	Aligned      bool             `json:"aligned"`
	NeedEvidence bool             `json:"needs_evidence,omitempty"`
}

func newState() *state {
	return &state{tasks: map[string]*task{}, actions: map[string]*action{}, events: map[int64]processlog.Event{}, assignments: map[string]*assignment{}, questions: map[int64]*question{}, checks: map[int64]*checkList{}, runs: map[int64]*runResult{}}
}

func (s *state) addTask(v spec.PlanTask, origin int64) {
	s.order = append(s.order, v.ID)
	s.tasks[v.ID] = &task{PlanTask: v, Origin: origin, Checks: s.common}
}

func (s *state) reduce(t *task, e processlog.Event, f fact, at time.Time) error {
	data := f.Result
	switch e.Type {
	case "plan_started", "plan_resumed", "plan_reconciled":
		var b basisRecord
		if err := json.Unmarshal(data, &b); err != nil {
			return err
		}
		if e.Type != "plan_resumed" {
			if b.Plan == nil || len(b.Plan.Tasks) == 0 {
				return fmt.Errorf("empty plan")
			}
			s.install(b, e.ID, at)
		}
		s.process = e.ProcessSessionID
		s.author = b.Author
	case "work_held", "answer_recorded":
		return s.questionEvent(e.Type, e.ID, at, data)
	case "checks_defined":
		var checks checkList
		if err := json.Unmarshal(data, &checks); err != nil {
			return err
		}
		s.checks[e.ID] = &checks
		if t == nil {
			s.common = e.ID
		}
		for _, v := range s.tasks {
			if (t == nil || t == v) && v.Commit == "" {
				if v.Current != nil {
					if v.Current.Submission != 0 && s.hasTestReports(v.Checks) {
						v.Current.NeedEvidence = true
					}
					v.Current.Confirmed = 0
				}
				v.Checks = e.ID
			}
		}
	case "tree_prepared":
		if err := json.Unmarshal(data, &t.gitWorktree); err != nil {
			return err
		}
		s.branch = t.Branch
	case "worker_observed", "worker_closing", "assignment_requested", "worker_started", "assignment_delivered", "worker_closed", "worker_revoked", "report_received", "assignment_failed":
		return s.workerEvent(t, e, at, data)
	case "mutation_finished":
		return s.recordMutation(t, e, data)
	case "candidate_recorded", "candidate_aligned", "conflict_detected":
		return t.versionEvent(e.Type, e.ID, data)
	case "run_started":
		var r runResult
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		r.Run = e.ID
		s.runs[e.ID] = &r
		if t.Current != nil {
			// A fresh comparison can change the review even
			// without a source edit (e.g. a test now skipped by the runner).
			if t.Current.Submission != 0 && s.hasTestReports(t.Checks) {
				t.Current.NeedEvidence = true
				t.Current.Reports = map[string]int64{}
			}
			t.Current.Run = e.ID
			t.Current.Confirmed = 0
		}
	case "run_finished":
		var r runResult
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		r.finished = true
		s.runs[r.Run] = &r
	case "run_confirmed":
		var v confirmation
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		if t.Current != nil && t.Current.Run == v.Run {
			t.Current.Confirmed = 0
			if v.Confirmed {
				t.Current.Confirmed = e.ID
				if len(v.Evidence) > 0 {
					t.Current.NeedEvidence = false
				}
			}
		}
	case "task_transferred":
		var v transferResult
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		t.Commit = v.Commit
		t.Transfer = e.ID
		s.acceptance = 0
	case "acceptance_recorded":
		s.acceptance = e.ID
	case "task_added":
		var v spec.PlanTask
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		s.addTask(v, e.ID)
		s.tasks[v.ID].Added = true
		s.acceptance = 0
	case "plan_delivered":
		s.delivered = true
	case "tree_requested", "alignment_requested", "report_rejected", "delivery_refused", "delivery_requested", "command_started", "command_finished", "transfer_requested", "commit_prepared", "operation_failed", "run_abandoned", "tree_released":
	default:
		return fmt.Errorf("unrecognized fact %s", e.Type)
	}
	return nil
}

func (s *state) hasTestReports(checks int64) bool {
	if list := s.checks[checks]; list != nil {
		for _, cmd := range list.Commands {
			if cmd.Report != nil {
				return true
			}
		}
	}
	return false
}

func (s *state) dependenciesReady(t *task) bool {
	for _, dep := range t.DependsOn {
		p := s.tasks[dep]
		if p == nil || p.Commit == "" || p.Retired {
			return false
		}
	}
	return true
}

func (s *state) step(t *task) string {
	switch {
	case t.Retired:
		return "retired"
	case t.Commit != "":
		return "transferred"
	case s.held(t.ID):
		return "waiting"
	case !s.dependenciesReady(t):
		return "waiting_for_dependencies"
	case t.Checks == 0:
		return "checks"
	case t.Worktree == "":
		return "prepare"
	case t.Conflict != 0:
		return "resolve_conflict"
	case t.Brief == nil || t.Brief.Returned != 0:
		return "brief"
	case t.Brief.Approval == 0:
		return "brief_review"
	case s.questionVerdict(t):
		return "question"
	case s.needsBriefReviewer(t):
		return "brief_review"
	case t.Correction:
		return "correction"
	case t.Executor == "":
		return "assign"
	}
	a := s.assignments[t.Executor]
	if a == nil || a.DeliveredAt.IsZero() {
		return "delivery"
	}
	v := t.Current
	if v == nil || v.Submission == 0 {
		if a.Closed {
			return "restart"
		}
		if a.Report != nil {
			return "check_report"
		}
		return "executing"
	}
	if v.Confirmed == 0 {
		return "regression"
	}
	if v.NeedEvidence {
		return "evidence"
	}
	for _, lens := range reviewLenses {
		if v.Reports[lens] == 0 {
			return "review"
		}
	}
	if err := s.reviewed(v); err != nil {
		return "judge"
	}
	if !v.Aligned {
		return "align"
	}
	return "transfer"
}

func (s *state) view() object {
	var tasks []*task
	pending := []*action{}
	for _, id := range s.order {
		t := s.tasks[id]
		t.Step = s.step(t)
		tasks = append(tasks, t)
	}
	for _, a := range s.actions {
		if !a.Done {
			pending = append(pending, a)
		}
	}
	sort.Slice(pending, func(i, j int) bool { return pending[i].ID < pending[j].ID })
	questions := []*question{}
	for _, q := range s.questions {
		if len(q.Tasks) > 0 {
			questions = append(questions, q)
		}
	}
	sort.Slice(questions, func(i, j int) bool { return questions[i].ID < questions[j].ID })
	return object{"basis": s.basis, "revision": s.plan.Revision, "check_id": s.plan.CheckID, "base": s.base, "branch": s.branch, "tasks": tasks, "questions": questions, "checks": s.checks, "assignments": s.assignments, "pending": pending, "runs": s.runs, "acceptance": s.acceptance, "delivered": s.delivered, "criteria": s.plan.Criteria, "counterexamples": s.plan.Counterexamples}
}

func (c *command) read() (any, error) {
	q, err := decode[struct {
		After *int64 `json:"after"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if c.plan == nil {
		return nil, notReady("no implementation in this working copy")
	}
	if c.who.worker != "" {
		if q.After != nil {
			return nil, conflict("workers cannot read shared history")
		}
		for _, a := range c.assignments {
			if a.Worker != c.who.worker || a.Closed {
				continue
			}
			c.Assignment, c.Task = a.ID, a.Task
			if err := c.authorizeWorker(); err != nil {
				return nil, err
			}
			return c.materials(c.tasks[a.Task], a)
		}
		return nil, conflict("unknown worker")
	}
	out := c.view()
	if q.After != nil {
		if *q.After < 0 {
			return nil, invalid("negative event cursor")
		}
		events, err := processlog.ChangeHistory(c.tx, c.key, *q.After)
		if err != nil {
			return nil, err
		}
		if events == nil {
			events = []processlog.Event{}
		}
		out["events"] = events
	}
	return out, nil
}
