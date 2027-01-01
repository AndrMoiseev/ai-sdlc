package apply

import (
	"os"
	"time"
)

func (s *state) waitLimit(wait time.Duration, now time.Time) time.Duration {
	for _, a := range s.assignments {
		if a.Role == executor && !a.Closed && !a.DeliveredAt.IsZero() && a.SubmittedAt.IsZero() && a.PausedAt.IsZero() {
			wait = min(wait, max(0, a.remaining(now)))
		}
	}
	return min(wait, 24*time.Hour).Truncate(time.Millisecond)
}

// Finalize the original intent when evidence arrives through a different action.
func (c *command) settle(id, kind string, result any, cause error) error {
	previous := c.input
	defer func() { c.input = previous }()
	a := c.actions[id]
	if a == nil || a.Done {
		return conflict("intent %s no longer pending", id)
	}
	c.Action, c.Op, c.Raw = id, a.Op, a.Request
	_, err := c.append(kind, result, true, cause)
	return err
}

func (c *command) control(t *task) (any, error) {
	a := c.assignments[c.Assignment]
	if a == nil || a.Task != t.ID || a.Closed {
		return nil, conflict("unknown or closed assignment")
	}
	if c.Op == "observe" {
		return c.observe(a)
	}
	q, err := decode[struct {
		request
		Reason string `json:"reason"`
		Lost   bool   `json:"lost,omitempty"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if q.Lost {
		if blank(q.Reason) || !(a.Role == briefAuthor || a.Role == reviewer && a.Lens == requirements) {
			return nil, invalid("lost requires a reason and a read-only brief author or requirements reviewer")
		}
		return c.revokeLost(a)
	}
	if blank(q.Reason) || a.Address == "" {
		return nil, invalid("reason and confirmed address required, observe first")
	}
	if !a.Closing {
		if _, err = c.append("worker_closing", q, false, nil); err != nil {
			return nil, err
		}
	} else if c.actions[c.Action] == nil {
		return nil, reconcile("resume the original close action")
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	w := a.worker()
	// Revocation precedes closing the terminal. Give an active run time to
	// kill and reap its process group before Herdr stops its parent.
	for i := 0; i < 50; i++ {
		if err = c.begin(); err != nil {
			return nil, err
		}
		running := c.pendingRun(a.ID)
		if err = c.commit(); err != nil {
			return nil, err
		}
		if a.reviewsTests() && a.TestWorktree != nil {
			// The mutation handler observes Closing and restores its edit
			// before releasing this worktree lock.
			lock, lockErr := lockGit(a.TestWorktree.Worktree)
			if lockErr == nil {
				defer lock.Close()
				break
			}
			if !os.IsNotExist(lockErr) {
				running = true
			}
		}
		if !running {
			break
		}
		if i == 49 {
			return nil, reconcile("confirm the interrupted run stopped before closing %s", a.ID)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if a.SubmittedAt.IsZero() {
		_ = w.Interrupt()
	}
	if err = w.Close(); err != nil {
		return nil, reconcile("worker closure unconfirmed: %v", err)
	}
	if err = c.begin(); err != nil {
		return nil, err
	}
	if !c.actions[a.Action].Done {
		if err = c.settle(a.Action, "assignment_failed", object{"assignment": a.ID}, conflict("closed without confirmed delivery")); err != nil {
			return nil, err
		}
	}
	out := object{"assignment": a.ID, "closed": true}
	a.releaseTestTree(c.Project, out)
	if a.Role == executor {
		if tree, paths, err := gitSnapshot(c.Project, t.gitWorktree); err == nil {
			out["tree"] = tree
			out["paths"] = paths
		} else {
			out["inspection_error"] = err.Error()
		}
	}
	return c.finish("worker_closed", out, nil)
}

// A vanished read-only terminal cannot acknowledge close. Revoke its access
// without claiming that Herdr stopped a process or touching a reused address.
func (c *command) revokeLost(a *assignment) (any, error) {
	for id, p := range c.actions {
		if p.Done || c.events[p.ID].AssignmentID != a.ID || (p.Op != "assign" && p.Op != "close") {
			continue
		}
		if err := c.settle(id, "operation_failed", object{"assignment": a.ID}, conflict("lost worker revoked")); err != nil {
			return nil, err
		}
	}
	return c.finish("worker_revoked", object{"assignment": a.ID, "revoked": true, "terminal_closed": false}, nil)
}

func (s *state) pendingRun(id string) bool {
	for _, p := range s.actions {
		if p.Op == "run" && !p.Done && s.events[p.ID].AssignmentID == id {
			return true
		}
	}
	return false
}

func (c *command) observe(a *assignment) (any, error) {
	q, err := decode[struct {
		request
		Wait    *int64 `json:"wait_ms"`
		Receipt string `json:"receipt,omitempty"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	var wait time.Duration
	if q.Wait != nil {
		if *q.Wait <= 0 {
			return nil, invalid("wait_ms must be positive")
		}
		wait = c.waitLimit(time.Duration(min(*q.Wait, 86400000))*time.Millisecond, time.Now())
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	obs, observeErr := a.worker().Observe(wait)
	if err = c.begin(); err != nil {
		return nil, err
	}
	a = c.assignments[c.Assignment]
	if observeErr != nil && obs.Address == "" {
		return nil, reconcile("%v", observeErr)
	}
	if !blank(q.Receipt) {
		p := c.actions[a.Action]
		if p.Last != "delivery_requested" || p.Done || a.Address != obs.Address || observeErr != nil {
			return nil, conflict("no matching unconfirmed delivery")
		}
		if err = c.settle(a.Action, "assignment_delivered", object{"assignment": a.ID, "address": a.Address, "receipt": q.Receipt}, nil); err != nil {
			return nil, err
		}
	}
	result := object{"assignment": a.ID, "address": obs.Address, "state": obs.State, "status": obs.Status, "report": a.ReportID}
	if a.Role == executor {
		result["remaining_seconds"] = a.remaining(time.Now()).Seconds()
	}
	if _, err = c.append("worker_observed", result, true, observeErr); err != nil {
		return nil, err
	}
	result["screen"] = obs.Screen
	return result, observeErr
}
