package apply

import (
	"context"
	"encoding/json"
	"time"
)

type runRequest struct {
	request
	Checks  int64        `json:"checks"`
	Targets []testTarget `json:"targets,omitempty"`
}

func (c *command) canRun(t *task, checks int64) error {
	if t.Worktree == "" || t.Conflict != 0 || t.Correction || checks == 0 || t.Checks != checks || c.checks[checks] == nil {
		return notReady("expected current checks and a prepared task")
	}
	if c.held(t.ID) {
		return notReady("task held")
	}
	if c.Assignment != "" {
		if c.who.worker == "" {
			return conflict("only the assigned worker may run executor checks")
		}
		if err := c.authorizeWorker(); err != nil {
			return err
		}
		if c.assignments[c.Assignment].remaining(time.Now()) <= 0 {
			return notReady("executor timed out")
		}
	} else {
		if c.author != c.who.author || t.Current == nil || t.Current.Submission == 0 {
			return notReady("orchestrator runs need an existing submission")
		}
		if err := c.closedExcept(t, c.waitingReviewer(t)); err != nil {
			return err
		}
	}
	return nil
}

func (c *command) run(t *task) (any, error) {
	q, err := decode[runRequest](c.Raw)
	if err != nil {
		return nil, err
	}
	if c.actions[c.Action] != nil {
		return nil, reconcile("check the original run, confirm its stop before starting a new full run")
	}
	if err = c.canRun(t, q.Checks); err != nil {
		return nil, err
	}
	if err = c.validateTargets(q); err != nil {
		return nil, err
	}
	b, err := c.approvedBrief(t)
	if err != nil {
		return nil, err
	}
	if err = b.requireTargets(q.Targets); err != nil {
		return nil, err
	}
	tree, paths, err := gitSnapshot(c.key.Project, t.gitWorktree)
	if err != nil {
		return nil, err
	}
	v := t.Current
	if v == nil || v.Tree != tree || v.Base != t.Base || v.Cycle != t.Cycle || v.Checks != t.Checks {
		next := candidate{Tree: tree, Base: t.Base, Cycle: t.Cycle, Checks: t.Checks, Basis: c.basis, Reports: map[string]int64{}, Paths: paths}
		if c.Assignment == "" {
			if v.Tree != tree || v.Base != t.Base {
				return nil, conflict("files differ from the submitted candidate")
			}
			next.Submission = v.Submission
			next.Aligned = v.Aligned
			next.NeedEvidence = v.NeedEvidence
		}
		if _, err = c.append("candidate_recorded", next, false, nil); err != nil {
			return nil, err
		}
	}
	r := runResult{Candidate: t.Current.ID, Checks: q.Checks}
	r.Run, err = c.append("run_started", r, false, nil)
	if err != nil {
		return nil, err
	}
	list := c.checks[q.Checks]
	for i, cmd := range list.Commands {
		if err = c.canRun(c.tasks[c.Task], q.Checks); err != nil {
			break
		}
		var targets []testTarget
		for _, target := range q.Targets {
			if *target.Command == i {
				targets = append(targets, target)
			}
		}
		var summary testSummary
		result, err := c.runOne(i, cmd, q.Checks, targets, &summary)
		if err != nil {
			return nil, err
		}
		r.Commands = append(r.Commands, result)
		if cmd.Report != nil {
			r.Tests = append(r.Tests, summary)
		}
		if !result.Passed {
			break
		}
	}
	t = c.tasks[c.Task]
	if err == nil {
		err = c.canRun(t, q.Checks)
	}
	if err == nil {
		err = c.checkFiles(t)
	}
	if err == nil && (len(r.Commands) != len(list.Commands) || !r.Commands[len(r.Commands)-1].Passed) {
		err = notReady("regression incomplete or failed")
	}
	r.Passed = err == nil
	return c.finish("run_finished", r, err)
}

func (c *command) runOne(i int, cmd checkCommand, checks int64, targets []testTarget, summary *testSummary) (commandResult, error) {
	summary.Command = i
	r := commandResult{Run: c.tasks[c.Task].Current.Run, Candidate: c.tasks[c.Task].Current.ID, Index: i, Argv: cmd.Argv, Started: time.Now().UTC(), Conditions: []string{}}
	for _, condition := range cmd.Conditions {
		r.Conditions = append(r.Conditions, "verify: "+condition)
	}
	dir, dirErr := cmd.directory(c.tasks[c.Task].Worktree)
	r.Cwd = dir
	if _, err := c.append("command_started", r, false, nil); err != nil {
		return r, err
	}
	if err := c.commit(); err != nil {
		return r, err
	}
	if dirErr != nil {
		r.Outcome = "failed_to_start"
		r.Evidence = dirErr.Error()
	} else {
		c.supervise(cmd, &r, checks, targets, summary)
	}
	r.Tests = nil
	if err := c.begin(); err != nil {
		return r, err
	}
	if c.actions[c.Action].Done {
		return r, conflict("run was revoked")
	}
	_, err := c.append("command_finished", r, false, nil)
	return r, err
}

// No SQLite writer is held while a child runs. Each poll also checks the
// deadline, even when the journal has received no new events.
func (c *command) supervise(cmd checkCommand, r *commandResult, checks int64, targets []testTarget, summary *testSummary) {
	ctx, cancel := context.WithCancel(context.Background())
	if a := c.assignments[c.Assignment]; a != nil {
		timer := time.AfterFunc(max(0, a.remaining(time.Now())), cancel)
		defer timer.Stop()
	}
	defer cancel()
	// The polling goroutine reconstructs state. Only pass immutable inputs
	// across this boundary, including the comparison with the baseline.
	task := c.tasks[c.Task]
	w := task.gitWorktree
	err := c.watch(cancel, func() {
		cmd.execute(ctx, r, w.Worktree)
		if cmd.Report == nil {
			return
		}
		*summary = summarizeTests(r, targets)
		if r.Passed {
			if err := cmd.verifyTests(ctx, w, r, summary); err != nil {
				r.Passed = false
				r.Evidence = err.Error()
				if len(r.Evidence) > 1024 {
					r.Evidence = r.Evidence[:1024]
				}
			}
		}
	}, func() error {
		if c.actions[c.Action].Done {
			return conflict("revoked")
		}
		return c.canRun(c.tasks[c.Task], checks)
	})
	if err != nil {
		r.Outcome = "interrupted"
		r.Exit = nil
		r.Passed = false
		r.Evidence = err.Error()
	}
}

func (c *command) watch(cancel context.CancelFunc, work func(), active func() error) error {
	done := make(chan struct{})
	go func() {
		defer close(done)
		work()
	}()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return nil
		case <-ticker.C:
			err := c.begin()
			if err == nil {
				err = active()
				if commitErr := c.commit(); err == nil {
					err = commitErr
				}
			}
			if err != nil {
				cancel()
				<-done
				return err
			}
		}
	}
}

func (c *command) confirm(t *task) (any, error) {
	q, err := decode[confirmation](c.Raw)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(c.Raw, &fields) != nil || fields["confirmed"] == nil || blank(q.Reason) {
		return nil, invalid("confirmed and reason required")
	}
	r := c.runs[q.Run]
	v := t.Current
	if r == nil || v == nil || v.ID != r.Candidate || v.Run != q.Run {
		return nil, conflict("run does not belong to this task version")
	}
	if !r.finished {
		if q.Confirmed {
			return nil, notReady("run unfinished")
		}
		orig := c.events[q.Run]
		if orig.AssignmentID != "" && !c.assignments[orig.AssignmentID].Closing {
			return nil, notReady("revoke the executor before confirming an interrupted run stopped")
		}
		c.Assignment = orig.AssignmentID
		if err = c.settle(orig.ActionID, "run_abandoned", q, notReady("interrupted run: %s", q.Reason)); err != nil {
			return nil, err
		}
		return c.finish("run_confirmed", q, nil)
	}
	if t.Commit != "" || t.Retired || c.held(t.ID) {
		return nil, notReady("no new confirmation for a finished or held task")
	}
	if q.Confirmed {
		if !r.Passed || r.Checks != t.Checks || v.Submission == 0 || len(r.Commands) != len(c.checks[t.Checks].Commands) {
			return nil, notReady("incomplete, unsubmitted or obsolete regression")
		}
		if err = c.checkFiles(t); err != nil {
			return nil, err
		}
		if err = c.evidenceFor(t, q.Evidence, v.NeedEvidence); err != nil {
			return nil, err
		}
		for _, e := range c.events {
			if e.Type != "run_confirmed" || e.ID <= q.Run {
				continue
			}
			var f fact
			var old confirmation
			if json.Unmarshal(e.Data, &f) == nil && json.Unmarshal(f.Result, &old) == nil && old.Run == q.Run && !old.Confirmed {
				return nil, notReady("a rejected run must be repeated")
			}
		}
	} else if len(q.Evidence) > 0 {
		return nil, invalid("no evidence expected on refusal")
	}
	return c.finish("run_confirmed", q, nil)
}
