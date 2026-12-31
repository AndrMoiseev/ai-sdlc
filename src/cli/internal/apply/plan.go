package apply

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/AndrMoiseev/ai-sdlc/src/cli/internal/spec"
	"github.com/google/uuid"
)

type assessment struct {
	Task   string  `json:"task"`
	Reason string  `json:"reason"`
	Retain []int64 `json:"retain"`
}
type basisRecord struct {
	Author      string            `json:"author"`
	Base        string            `json:"base"`
	Plan        *spec.CheckedPlan `json:"plan,omitempty"`
	Assessments []assessment      `json:"assessments,omitempty"`
}
type question struct {
	ID       int64    `json:"question"`
	Reason   string   `json:"reason"`
	Tasks    []string `json:"tasks"`
	Revision []string `json:"revision,omitempty"`
}

func (c *command) start() (any, error) {
	q, err := decode[struct {
		Action      string `json:"action_id"`
		Instruction string `json:"instruction"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if blank(q.Instruction) {
		return nil, invalid("explicit instruction required")
	}
	b := basisRecord{Author: c.who.author, Base: c.base}
	if c.plan != nil {
		if c.delivered {
			return c.view(), nil
		}
		return c.finish("plan_resumed", b, nil)
	}
	b.Plan, err = spec.ReadPlan(c.tx, c.Project, c.Change)
	if err != nil {
		return nil, notReady("%v", err)
	}
	b.Base, err = gitHead(c.Project)
	if err != nil {
		return nil, err
	}
	c.process = uuid.NewString()
	return c.finish("plan_started", b, nil)
}

func (s *state) held(id string) bool {
	for _, q := range s.questions {
		if slices.Contains(q.Tasks, id) {
			return true
		}
	}
	return false
}

func (s *state) pause(id string, at time.Time) {
	if t := s.tasks[id]; t != nil {
		if a := s.assignments[t.Executor]; a != nil && !a.Closed && a.SubmittedAt.IsZero() {
			if s.held(id) && a.PausedAt.IsZero() {
				a.PausedAt = at
			}
			if !s.held(id) && !a.PausedAt.IsZero() {
				a.Paused += at.Sub(a.PausedAt)
				a.PausedAt = time.Time{}
			}
		}
	}
}

type answer struct {
	Action   string   `json:"action_id"`
	Question int64    `json:"question"`
	Tasks    []string `json:"tasks"`
	Answer   string   `json:"answer"`
	Kind     string   `json:"kind"`
	Reason   string   `json:"reason"`
}

func (s *state) questionEvent(name string, id int64, at time.Time, data json.RawMessage) error {
	if name == "work_held" {
		var q question
		if err := json.Unmarshal(data, &q); err != nil {
			return err
		}
		q.ID = id
		s.questions[id] = &q
		for _, task := range q.Tasks {
			s.pause(task, at)
		}
		return nil
	}
	var r answer
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}
	q := s.questions[r.Question]
	if q == nil {
		return fmt.Errorf("missing question %d", r.Question)
	}
	for _, task := range r.Tasks {
		if r.Kind == "revision" {
			q.Revision = append(q.Revision, task)
			continue
		}
		q.Tasks = without(q.Tasks, task)
		if r.Kind == "continue" {
			t := s.tasks[task]
			t.Extra = t.Cycle + 1
		}
		s.pause(task, at)
		s.resolveVerdict(task)
	}
	return nil
}

func without(list []string, id string) []string {
	return slices.DeleteFunc(list, func(s string) bool { return s == id })
}

func (c *command) decide() (any, error) {
	switch c.Op {
	case "hold":
		q, err := decode[struct {
			Action string   `json:"action_id"`
			Tasks  []string `json:"tasks"`
			Reason string   `json:"reason"`
		}](c.Raw)
		if err != nil {
			return nil, err
		}
		if blank(q.Reason) || len(q.Tasks) == 0 {
			return nil, invalid("reason and affected tasks required")
		}
		for i, id := range q.Tasks {
			if c.tasks[id] == nil || slices.Contains(q.Tasks[:i], id) {
				return nil, invalid("unknown or duplicate task %q", id)
			}
		}
		// A revised plan may reorder tasks. Walk to a fixed point.
		for i := 0; i < len(q.Tasks); i++ {
			for _, id := range c.order {
				if slices.Contains(c.tasks[id].DependsOn, q.Tasks[i]) && !slices.Contains(q.Tasks, id) {
					q.Tasks = append(q.Tasks, id)
				}
			}
		}
		return c.finish("work_held", question{Reason: q.Reason, Tasks: q.Tasks}, nil)
	case "answer":
		r, err := decode[answer](c.Raw)
		if err != nil {
			return nil, err
		}
		q := c.questions[r.Question]
		if q == nil || len(r.Tasks) == 0 || blank(r.Reason) || blank(r.Answer) || !slices.Contains([]string{"clarification", "revision", "continue"}, r.Kind) {
			return nil, invalid("expected an open question, tasks, user answer, kind and reason")
		}
		for i, id := range r.Tasks {
			if !slices.Contains(q.Tasks, id) || slices.Contains(q.Revision, id) || slices.Contains(r.Tasks[:i], id) {
				return nil, conflict("task %s not awaiting this answer", id)
			}
			t := c.tasks[id]
			if r.Kind == "continue" && (t.Cycle == 0 || t.Cycle < max(t.MaxCycles, t.Extra)) {
				return nil, conflict("cycle limit not reached for %s", id)
			}
		}
		return c.finish("answer_recorded", r, nil)
	default:
		return c.sync()
	}
}

func (c *command) sync() (any, error) {
	req, err := decode[struct {
		Action      string       `json:"action_id"`
		Assessments []assessment `json:"assessments"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if req.Assessments == nil {
		return nil, invalid("assessments required")
	}
	p, err := spec.ReadPlan(c.tx, c.Project, c.Change)
	if err != nil {
		return nil, notReady("%v", err)
	}
	if p.Revision == c.plan.Revision {
		return nil, notReady("no new checked revision")
	}
	if err := c.validateRevision(p, req.Assessments); err != nil {
		return nil, err
	}
	return c.finish("plan_reconciled", basisRecord{c.author, c.base, p, req.Assessments}, nil)
}

func (s *state) validateRevision(p *spec.CheckedPlan, as []assessment) error {
	seen := map[string]bool{}
	tasks := map[string]spec.PlanTask{}
	for _, v := range p.Tasks {
		tasks[v.ID] = v
	}
	for _, v := range as {
		if seen[v.Task] || s.tasks[v.Task] == nil || blank(v.Reason) || v.Retain == nil {
			return invalid("each assessment needs an existing task, reason and retain array")
		}
		seen[v.Task] = true
		for i, id := range v.Retain {
			if slices.Contains(v.Retain[:i], id) {
				return invalid("duplicate reference %d", id)
			}
			e := s.events[id]
			var f fact
			if json.Unmarshal(e.Data, &f) != nil || f.Task != v.Task || f.Error != nil || !slices.Contains([]string{"task_transferred", "report_received", "run_confirmed", "run_finished", "candidate_recorded", "candidate_aligned"}, e.Type) {
				return invalid("no applicable evidence %d for %s", id, v.Task)
			}
		}
	}
	for id, t := range s.tasks {
		if t.Retired {
			continue
		}
		next, ok := tasks[id]
		if t.Origin != 0 && t.Added {
			if ok {
				return conflict("new plan collides with correction %s", id)
			}
			ok = true
			next = t.PlanTask
			for _, ac := range t.Covers {
				if p.Criteria[ac] == "" {
					ok = false
				}
			}
			for _, dep := range t.DependsOn {
				if _, yes := tasks[dep]; !yes && (s.tasks[dep] == nil || !s.tasks[dep].Added || s.tasks[dep].Retired) {
					return conflict("reconcile dependency %s of %s first", dep, id)
				}
			}
		}
		changed := s.held(id) || t.Added || !ok || !reflect.DeepEqual(t.PlanTask, next)
		for _, ac := range t.Covers {
			if s.plan.Criteria[ac] != p.Criteria[ac] || !slices.Equal(s.plan.Counterexamples[ac], p.Counterexamples[ac]) ||
				!reflect.DeepEqual(modelTrees(s.plan, ac), modelTrees(p, ac)) {
				changed = true
			}
		}
		if changed && !seen[id] {
			return notReady("assess changed task %s against the new revision", id)
		}
		if (changed || seen[id] || t.Brief != nil || t.Worktree != "") && t.Commit == "" {
			for _, a := range s.assignments {
				if a.Task == id && !a.Closed {
					return notReady("close active session %s before changing its basis", a.ID)
				}
			}
		}
	}
	return nil
}

func (s *state) install(b basisRecord, id int64, at time.Time) {
	s.base = b.Base
	p := b.Plan
	assessed := map[string]assessment{}
	for _, a := range b.Assessments {
		assessed[a.Task] = a
	}
	current := map[string]bool{}
	for _, v := range p.Tasks {
		current[v.ID] = true
		if t := s.tasks[v.ID]; t != nil {
			t.PlanTask = v
			t.Retired = false
		} else {
			s.addTask(v, id)
		}
	}
	for name, t := range s.tasks {
		// Even identical task text may depend on a changed decision or
		// requirement outside covers. New editions require a fresh brief.
		if t.Commit == "" && t.Brief != nil && t.Brief.Revision != p.Revision {
			t.Brief, t.Current, t.Correction = nil, nil, t.Executor != ""
		}
		if t.Added {
			for _, ac := range t.Covers {
				if p.Criteria[ac] == "" {
					t.Retired = true
				}
			}
		} else if !current[name] {
			t.Retired = true
		}
		if a, ok := assessed[name]; ok && t.Commit == "" {
			v := t.Current
			if v == nil {
				continue
			}
			if !slices.Contains(a.Retain, v.Submission) {
				t.Current = nil
				t.Correction = false
				continue
			}
			if !slices.Contains(a.Retain, v.Confirmed) {
				v.Confirmed = 0
			}
			for _, event := range v.Reports {
				if !slices.Contains(a.Retain, event) {
					v.Reports = map[string]int64{}
					t.Correction = false
					break
				}
			}
			v.Basis = id
		}
	}
	s.plan = p
	s.basis = id
	s.acceptance = 0
	for _, q := range s.questions {
		for _, name := range q.Revision {
			q.Tasks = without(q.Tasks, name)
			s.pause(name, at)
			s.resolveVerdict(name)
		}
		q.Revision = nil
	}
}
