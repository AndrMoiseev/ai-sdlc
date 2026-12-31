package apply

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/agent"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/processlog"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/session"
	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
	"github.com/google/uuid"
)

type assignmentRequest struct {
	Action       string `json:"action_id"`
	Task         string `json:"task"`
	Role         string `json:"role"`
	Text         string `json:"text"`
	Reason       string `json:"reason,omitempty"`
	Lens         string `json:"lens,omitempty"`
	BriefID      int64  `json:"brief_id,omitempty"`
	Candidate    int64  `json:"candidate,omitempty"`
	Previous     string `json:"previous,omitempty"`
	ParentModel  string `json:"parent_model,omitempty"`
	ParentEffort string `json:"parent_effort,omitempty"`
}
type assignment struct {
	assignmentRequest
	ID             string           `json:"assignment"`
	Worker         string           `json:"worker_id"`
	Address        string           `json:"address,omitempty"`
	Process        string           `json:"process_session_id"`
	Profile        agent.Profile    `json:"profile"`
	Revision       string           `json:"revision"`
	TestWorktree   *gitWorktree     `json:"test_worktree,omitempty"`
	Mutations      []mutationResult `json:"mutations,omitempty"`
	InputTree      string           `json:"input_tree,omitempty"`
	Cycle          int              `json:"cycle"`
	MaxCycles      int              `json:"max_cycles,omitempty"`
	LimitSource    string           `json:"max_cycles_source,omitempty"`
	TimeoutMinutes int              `json:"timeout_minutes,omitempty"`
	TimeoutSource  string           `json:"timeout_minutes_source,omitempty"`
	Spent          time.Duration    `json:"previous_ns,omitempty"`
	DeliveredAt    time.Time        `json:"delivered_at"`
	SubmittedAt    time.Time        `json:"submitted_at"`
	StoppedAt      time.Time        `json:"stopped_at"`
	PausedAt       time.Time        `json:"paused_at"`
	Paused         time.Duration    `json:"paused_ns,omitempty"`
	Closing        bool             `json:"closing,omitempty"`
	Closed         bool             `json:"closed,omitempty"`
	Report         *report          `json:"report,omitempty"`
	ReportID       int64            `json:"report_id,omitempty"`
}

func (a *assignment) worker() session.Worker {
	return session.Worker{ID: a.Worker, Address: a.Address, ProcessSession: a.Process}
}

func (a *assignment) remaining(now time.Time) time.Duration {
	budget := time.Duration(a.TimeoutMinutes)*time.Minute - a.Spent
	if a.DeliveredAt.IsZero() {
		return budget
	}
	for _, end := range []time.Time{a.StoppedAt, a.SubmittedAt, a.PausedAt} {
		if !end.IsZero() && end.Before(now) {
			now = end
		}
	}
	return budget - max(0, now.Sub(a.DeliveredAt)-a.Paused)
}

func (s *state) workerEvent(t *task, e processlog.Event, at time.Time, data json.RawMessage) error {
	a := s.assignments[e.AssignmentID]
	if e.Type == "assignment_requested" {
		var next assignment
		if err := json.Unmarshal(data, &next); err != nil {
			return err
		}
		if a != nil || next.ID != e.AssignmentID || next.Worker != e.WorkerID {
			return fmt.Errorf("invalid worker reservation")
		}
		if next.Role == reviewer && next.Lens == requirements && next.Candidate != 0 {
			prev := s.waitingReviewer(t)
			if prev == nil || next.Previous != prev.ID || prev.Worker != next.Worker || prev.Address != next.Address || next.BriefID != prev.BriefID {
				return fmt.Errorf("code review not bound to original brief reviewer")
			}
			// Retire just the previous assignment. Its terminal stays open.
			prev.Closed, prev.StoppedAt = true, at
			t.Brief.Reviewer = next.ID
		}
		s.assignments[next.ID] = &next
		t.Assignments = append(t.Assignments, next.ID)
		return nil
	}
	if a == nil || a.Worker != e.WorkerID || a.Task != t.ID {
		return fmt.Errorf("unbound worker event")
	}
	switch e.Type {
	case "worker_started", "worker_observed":
		var v session.Observation
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		if v.Address != "" {
			a.Address = v.Address
		}
	case "assignment_delivered":
		if a.Closed || !a.DeliveredAt.IsZero() || a.Address == "" {
			return fmt.Errorf("inconsistent delivery")
		}
		a.DeliveredAt = at
		if a.Role == executor {
			t.Cycle, t.MaxCycles, t.LimitSource, t.Executor = a.Cycle, a.MaxCycles, a.LimitSource, a.ID
			if a.Reason != "continue" {
				t.Current = nil
			} else if v := t.Current; v != nil && v.Submission != 0 {
				// No write authority survives a handoff. Recheck any changed version.
				v.Submission = 0
				v.Confirmed = 0
				v.Reports = map[string]int64{}
				v.Aligned = false
			}
			t.Correction = false
			s.pause(t.ID, at)
		}
	case "worker_closing":
		a.Closing = true
	case "assignment_failed", "worker_closed", "worker_revoked":
		a.StoppedAt = at
		a.Closed = true
		a.Closing = false
	case "report_received":
		var r report
		if err := json.Unmarshal(data, &r); err != nil {
			return err
		}
		if r.Outcome == "submitted" {
			a.SubmittedAt = at
		}
		return s.acceptReport(t, a, e.ID, r)
	}
	return nil
}

func (c *command) authorizeWorker() error {
	a := c.assignments[c.Assignment]
	if a == nil || a.Task != c.Task || a.Worker != c.who.worker || a.Address != c.who.terminal || a.Process != c.process || a.Closed || a.Closing {
		return conflict("inactive or foreign assignment")
	}
	t := c.tasks[a.Task]
	if a.directory(t) != c.Project || t.Commit != "" || t.Retired {
		return conflict("use the assigned task worktree")
	}
	if a.Role == reviewer && a.Lens == requirements && !a.reviewsBrief() {
		if err := c.checkReviewer(t, a); err != nil {
			return err
		}
		approval := c.events[t.Brief.Approval]
		if approval.SessionID != "" && approval.SessionID != c.who.session ||
			approval.ThreadID != "" && approval.ThreadID != c.who.thread {
			return conflict("the agent session that approved the brief has changed")
		}
	}
	if a.DeliveredAt.IsZero() {
		intent := c.actions[a.Action]
		if intent == nil || intent.Last != "delivery_requested" {
			return reconcile("delivery not yet confirmed")
		}
		if c.Op == "read" {
			return nil
		}
		// A bound worker can beat the transport receipt to the journal.
		if err := c.settle(a.Action, "assignment_delivered", object{"assignment": a.ID, "address": a.Address, "receipt": "worker response"}, nil); err != nil {
			return err
		}
	}
	if c.Op == "run" && (a.Role != executor || t.Executor != a.ID || !a.SubmittedAt.IsZero()) {
		return conflict("only the active executor can run checks")
	}
	return nil
}

func (s *state) requireClosed(t *task) error {
	return s.closedExcept(t, nil)
}

func (s *state) closedExcept(t *task, idle *assignment) error {
	for _, id := range t.Assignments {
		if a := s.assignments[id]; a != idle && !a.Closed {
			return notReady("close assignment %s first", id)
		}
	}
	return nil
}

func (s *state) reserve(t *task, a *assignment, limits agent.ApplySettings, now time.Time) error {
	if blank(a.Text) || t.Worktree == "" || t.Checks == 0 || t.Conflict != 0 {
		return notReady("assignment needs text, prepared worktree and regression list")
	}
	prev := s.assignments[a.Previous]
	if a.Previous != "" && (prev == nil || !prev.Closed || prev.Task != t.ID || prev.Role != a.Role || prev.Lens != a.Lens) {
		return conflict("unrelated previous assignment")
	}
	a.Cycle = t.Cycle
	if a.preparesBrief() {
		return s.reservePreparation(t, a)
	}
	if _, err := s.approvedBrief(t); err != nil {
		return err
	}
	if a.Role == reviewer && a.Lens == requirements {
		if err := s.bindReviewer(t, a); err != nil {
			return err
		}
	} else {
		if a.BriefID != 0 && a.BriefID != t.Brief.ID {
			return conflict("stale brief")
		}
		a.BriefID = t.Brief.ID
	}
	if a.Role != executor {
		v := t.Current
		if a.Reason != "" || v == nil || v.Confirmed == 0 || v.Submission == 0 || v.Checks != t.Checks || v.NeedEvidence || a.Candidate != v.ID || t.Correction {
			return notReady("expected a submitted, confirmed candidate")
		}
		for _, id := range t.Assignments {
			other := s.assignments[id]
			if !other.Closed && other != s.waitingReviewer(t) && (other.preparesBrief() || other.Role == executor || other.Role == a.Role && other.Lens == a.Lens) {
				return conflict("close assignment %s first", id)
			}
		}
		switch a.Role {
		case reviewer:
			if a.Lens != quality && a.Lens != requirements && a.Lens != tests {
				return invalid("expected quality, tests or requirements lens")
			}
			if v.Reports[a.Lens] != 0 {
				return conflict("review already submitted")
			}
		case judge:
			if a.Lens != "" || v.Reports[judge] != 0 {
				return conflict("unexpected lens or existing verdict")
			}
			fs, err := s.findings(v)
			if err != nil {
				return err
			}
			if len(fs) == 0 {
				return notReady("no findings")
			}
		default:
			return invalid("unknown role")
		}
		return nil
	}
	idle := s.waitingReviewer(t)
	if idle == nil {
		return notReady("review the brief in an available session before execution")
	}
	if err := s.closedExcept(t, idle); err != nil {
		return err
	}
	if a.Lens != "" || a.Candidate != 0 || a.Previous != t.Executor {
		return conflict("expected the previous executor assignment, no lens or candidate")
	}
	a.MaxCycles, a.LimitSource = t.MaxCycles, t.LimitSource
	if a.MaxCycles == 0 {
		a.MaxCycles, a.LimitSource = limits.MaxCycles, limits.MaxCyclesSource
	}
	a.TimeoutMinutes, a.TimeoutSource = limits.TimeoutMinutes, limits.TimeoutMinutesSource
	if s.questionVerdict(t) {
		return notReady("resolve the judge question first")
	}
	if t.Correction != (a.Reason == "correction") {
		return conflict("mandatory corrections require a correction cycle")
	}
	switch a.Reason {
	case "initial":
		if t.Cycle != 0 {
			return conflict("already started")
		}
	case "correction":
		if prev == nil {
			return conflict("no previous executor")
		}
	case "loop", "timeout":
		if prev == nil || !prev.SubmittedAt.IsZero() || (a.Reason == "timeout") != (prev.remaining(now) <= 0) {
			return conflict("restart reason inconsistent with previous assignment")
		}
	case "continue":
		if prev == nil || prev.remaining(now) <= 0 || t.Current != nil && len(t.Current.Reports) > 0 {
			return conflict("no time remaining to continue")
		}
		a.TimeoutMinutes, a.TimeoutSource = prev.TimeoutMinutes, prev.TimeoutSource
		a.Spent = time.Duration(a.TimeoutMinutes)*time.Minute - prev.remaining(now)
		return nil
	default:
		return invalid("unknown executor reason")
	}
	if t.Cycle >= max(a.MaxCycles, t.Extra) {
		return notReady("cycle limit reached, record a hold and obtain a user decision")
	}
	a.Cycle++
	return nil
}

func (c *command) materials(t *task, a *assignment) (object, error) {
	data := object{"task": t.PlanTask, "revision": a.Revision, "role": a.Role, "assignment": a, "cycle": a.Cycle, "checks_id": t.Checks, "checks": c.checks[t.Checks], "base": t.Base, "lens": a.Lens}
	if a.preparesBrief() {
		sources, err := c.briefSources()
		if err != nil {
			return nil, err
		}
		data["brief_sources"], data["criteria"] = sources, c.plan.Criteria
		data["counterexamples"] = c.plan.Counterexamples
		data["models"] = c.plan.Models
		var tasks []spec.PlanTask
		for _, id := range c.order {
			if !c.tasks[id].Retired {
				tasks = append(tasks, c.tasks[id].PlanTask)
			}
		}
		data["plan"] = tasks
		deps := object{}
		for _, id := range t.DependsOn {
			dep := c.tasks[id]
			deps[id] = object{"commit": dep.Commit, "transfer": dep.Transfer}
		}
		data["predecessors"] = deps
		if b := t.Brief; b != nil {
			doc, err := b.read()
			if err != nil && a.Role != briefAuthor {
				return nil, err
			}
			data["brief"], data["brief_id"] = doc, b.ID
			if b.Returned != 0 {
				data["brief_review"] = c.reportAt(b.Returned)
			}
		}
		return data, nil
	}
	doc, err := c.approvedBrief(t)
	if err != nil {
		return nil, err
	}
	criteria := make(map[string]string)
	counterexamples := make(map[string][]string)
	models := make(map[string]map[string]string)
	for _, e := range doc.Evidence {
		criteria[e.Criterion] = c.plan.Criteria[e.Criterion]
		if cases := c.plan.Counterexamples[e.Criterion]; len(cases) > 0 {
			counterexamples[e.Criterion] = cases
			if trees := modelTrees(c.plan, e.Criterion); len(trees) > 0 {
				models[e.Criterion] = trees
			}
		}
	}
	data["brief"], data["brief_id"], data["criteria"] = doc, t.Brief.ID, criteria
	data["counterexamples"] = counterexamples
	data["model_trees"] = models
	if a.Role == executor {
		data["remaining_seconds"] = a.remaining(time.Now()).Seconds()
	} else {
		if t.Current == nil || a.Candidate != t.Current.ID {
			return nil, conflict("assignment belongs to an obsolete candidate")
		}
		data["paths"] = t.Current.Paths
		data["tree"] = t.Current.Tree
		data["candidate"] = a.Candidate
		data["submission"] = c.reportAt(t.Current.Submission)
		data["confirmation"] = c.events[t.Current.Confirmed]
		data["regression"] = c.runs[t.Current.Run]
		// Selected tests stay attached to their original regression.
		if event, ok := c.events[t.Current.Run]; ok {
			if action := c.actions[event.ActionID]; action != nil {
				var q runRequest
				if json.Unmarshal(action.Request, &q) == nil && len(q.Targets) > 0 {
					data["targets"] = q.Targets
				}
			}
		}
		if a.Role == judge {
			data["findings"], _ = c.findings(t.Current)
			reports := object{}
			for _, lens := range reviewLenses {
				reports[lens] = c.reportAt(t.Current.Reports[lens])
			}
			data["reports"] = reports
			if testReview := c.assignments[c.events[t.Current.Reports[tests]].AssignmentID]; testReview != nil {
				data["mutations"] = testReview.Mutations
			}
		}
	}
	return data, nil
}

func (c *command) message(t *task, a *assignment) string {
	cli := "sdd"
	if _, err := os.Stat(filepath.Join(a.directory(t), "mise.toml")); err == nil {
		cli = "mise exec -- sdd"
	}
	// Keep the assignment and role-specific materials in the authorized reader.
	return fmt.Sprintf("Assignment %s for %s (%s). Work only in %s. "+
		"Before doing any work, run\n"+
		"printf '%%s\\n' '{}' | %s skill apply read --change %s\n"+
		"Stop if the read fails or result.assignment.assignment does not match this assignment. "+
		"Follow result.assignment.text and use the returned materials. "+
		"Submit JSON via %s skill apply report --change %s.",
		a.ID, t.ID, a.Role, a.directory(t), cli, c.Change, cli, c.Change)
}

func (c *command) assign(t *task) (any, error) {
	q, err := decode[assignmentRequest](c.Raw)
	if err != nil {
		return nil, err
	}
	if existing := c.actions[c.Action]; existing != nil {
		id := c.events[existing.ID].AssignmentID
		c.Assignment = id
		a := c.assignments[id]
		if existing.Last != "worker_started" && existing.Last != "delivery_refused" {
			return nil, reconcile("observe or close assignment %s, delivery may be unknown", id)
		}
		return c.send(t, a)
	}
	limits, err := agent.ReadApplySettings(c.Project)
	if err != nil {
		return nil, err
	}
	a := &assignment{assignmentRequest: q, ID: uuid.NewString(), Worker: session.NewWorkerID(), Process: c.process, Revision: c.plan.Revision}
	if err = c.reserve(t, a, limits, time.Now()); err != nil {
		return nil, err
	}
	if q.Role == executor || a.preparesBrief() {
		if head, err := gitOwnedHead(c.Project, t.gitWorktree); err != nil || head != t.Base {
			return nil, conflict("verify ownership and detached HEAD of %s before assigning work", t.Worktree)
		}
		if a.preparesBrief() {
			a.InputTree, _, err = gitSnapshot(c.key.Project, t.gitWorktree)
			if err != nil {
				return nil, err
			}
		}
	} else {
		if err = c.checkFiles(t); err != nil {
			return nil, err
		}
	}
	if a.Address != "" {
		// Reuse the approving agent, including its profile, process and context.
		// Persist the new binding before sending the follow-up to that address.
		c.Assignment = a.ID
		if _, err = c.append("assignment_requested", a, false, nil); err != nil {
			return nil, err
		}
		return c.send(t, a)
	}
	opts := object{}
	if q.ParentModel != "" {
		opts["parent_model"] = q.ParentModel
	}
	if q.ParentEffort != "" {
		opts["parent_effort"] = q.ParentEffort
	}
	resolved, err := agent.Resolve(c.Project, q.Role, opts)
	if err != nil {
		return nil, err
	}
	a.Profile = resolved["launch"].(agent.Profile)
	if a.reviewsTests() {
		if err := a.planTestTree(c.Project, t); err != nil {
			return nil, err
		}
	}
	c.Assignment = a.ID
	if _, err = c.append("assignment_requested", a, false, nil); err != nil {
		return nil, err
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	if a.reviewsTests() {
		if prepErr := a.prepareTestTree(c.Project, t); prepErr != nil {
			if err = c.begin(); err != nil {
				return nil, err
			}
			return c.finish("assignment_failed", object{"assignment": a.ID, "test_worktree": a.TestWorktree}, prepErr)
		}
	}
	address, launchErr := a.worker().Open(c.Project, a.directory(t), a.Profile)
	if err = c.begin(); err != nil {
		return nil, err
	}
	if launchErr != nil && !errors.Is(launchErr, session.ErrLaunchUnknown) {
		result := object{"assignment": a.ID}
		a.releaseTestTree(c.Project, result)
		return c.finish("assignment_failed", result, launchErr)
	}
	if address != "" {
		if _, err = c.append("worker_started", object{"address": address}, false, nil); err != nil {
			return nil, err
		}
	}
	if launchErr != nil {
		if err = c.commit(); err != nil {
			return nil, err
		}
		return object{"assignment": a.ID, "address": address}, reconcile("%v", launchErr)
	}
	return c.send(c.tasks[c.Task], c.assignments[a.ID])
}

func (c *command) send(t *task, a *assignment) (any, error) {
	if c.held(t.ID) || a.Closing || a.Closed || a.Revision != c.plan.Revision || c.who.author != c.author {
		return nil, notReady("assignment suspended or outdated")
	}
	message := c.message(t, a)
	if _, err := c.append("delivery_requested", object{"message": message}, false, nil); err != nil {
		return nil, err
	}
	if err := c.commit(); err != nil {
		return nil, err
	}
	status, sendErr := a.worker().Send(message, 60*time.Second)
	if err := c.begin(); err != nil {
		return nil, err
	}
	if original := c.actions[c.Action]; original.Done {
		return c.reply(original)
	}
	if status == session.NotSent {
		if _, err := c.append("delivery_refused", object{"assignment": a.ID, "address": a.Address}, false, sendErr); err != nil {
			return nil, err
		}
		if err := c.commit(); err != nil {
			return nil, err
		}
		return object{"assignment": a.ID, "address": a.Address}, reconcile("not sent, retry this action or close the worker: %v", sendErr)
	}
	if status != session.Delivered {
		return object{"assignment": a.ID, "address": a.Address, "delivery": status}, reconcile("observe before retrying: %s (%v)", status, sendErr)
	}
	return c.finish("assignment_delivered", object{"assignment": a.ID, "worker_id": a.Worker, "address": a.Address, "profile": a.Profile, "cycle": a.Cycle}, nil)
}
