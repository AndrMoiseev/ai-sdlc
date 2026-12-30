package apply

import (
	"encoding/json"
	"fmt"
	"os"
	"syscall"
)

// A process-scoped lock prevents simultaneous replays of one Git intent.
// It holds no state, vanishes on process exit and never blocks a worker run.
func lockGit(root string) (*os.File, error) {
	f, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, reconcile("another Git operation is running: %v", err)
	}
	return f, nil
}

func (c *command) prepare(t *task) (any, error) {
	if _, err := decode[struct {
		Action string `json:"action_id"`
		Task   string `json:"task"`
	}](c.Raw); err != nil {
		return nil, err
	}
	if t.Worktree != "" {
		return nil, conflict("worktree already allocated")
	}
	var w gitWorktree
	if a := c.actions[c.Action]; a != nil {
		if err := json.Unmarshal(a.Result, &w); err != nil {
			return nil, err
		}
	} else {
		var err error
		w, err = gitPlan(c.Project, c.branch, c.base)
		if err != nil {
			return nil, err
		}
		if err := c.verifyPredecessors(t, w.Base); err != nil {
			return nil, err
		}
		if _, err = c.append("tree_requested", w, false, nil); err != nil {
			return nil, err
		}
	}
	createBranch := c.branch == ""
	if err := c.commit(); err != nil {
		return nil, err
	}
	if err := gitPrepare(c.Project, w, createBranch); err != nil {
		return w, reconcile("%v", err)
	}
	if err := c.begin(); err != nil {
		return nil, err
	}
	return c.finish("tree_prepared", w, nil)
}

func (c *command) verifyPredecessors(t *task, tip string) error {
	for _, id := range t.DependsOn {
		p := c.tasks[id]
		if p == nil || p.Commit == "" {
			return notReady("missing predecessor %s", id)
		}
		ok, err := gitIsAncestor(c.key.Project, p.Commit, tip)
		if err != nil {
			return err
		}
		if !ok {
			return conflict("branch no longer contains predecessor %s", id)
		}
	}
	return nil
}

func (c *command) checkFiles(t *task) error {
	if t.Current == nil || t.Conflict != 0 {
		return notReady("no conflict-free candidate")
	}
	tree, _, err := gitSnapshot(c.key.Project, t.gitWorktree)
	if err != nil {
		return err
	}
	if tree != t.Current.Tree || t.Base != t.Current.Base {
		return conflict("task files or base changed since candidate %d", t.Current.ID)
	}
	return nil
}

type alignment struct {
	Base      string     `json:"base"`
	Candidate *candidate `json:"candidate,omitempty"`
	Conflicts []string   `json:"conflicts"`
	Review    bool       `json:"review_required"`
}

func (t *task) versionEvent(kind string, id int64, data json.RawMessage) error {
	if kind == "candidate_recorded" {
		var v candidate
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		v.ID = id
		t.Current = &v
		return nil
	}
	var a alignment
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	t.Base = a.Base
	t.Paths = a.Conflicts
	if kind == "conflict_detected" {
		t.Conflict = id
		return nil
	}
	if a.Candidate == nil {
		return fmt.Errorf("missing aligned candidate")
	}
	t.Conflict = 0
	t.Current = a.Candidate
	if t.Current.ID == 0 {
		t.Current.ID = id
	}
	return nil
}

func (c *command) alignedResult(a *action) (any, error) {
	var v alignment
	if err := json.Unmarshal(a.Result, &v); err != nil {
		return nil, err
	}
	result := object{"base": v.Base, "conflicts": v.Conflicts, "review_required": v.Review}
	if v.Candidate == nil {
		result["conflict"] = a.ID
	} else {
		id := v.Candidate.ID
		if id == 0 {
			id = a.ID
		}
		result["candidate"] = id
	}
	return result, nil
}

type versionRequest struct {
	Action    string `json:"action_id"`
	Task      string `json:"task"`
	Candidate int64  `json:"candidate"`
}

func (c *command) gate(t *task, id int64) error {
	v := t.Current
	if v == nil || v.ID != id || v.Checks != t.Checks || t.Correction {
		return notReady("wrong candidate, changed regression or mandatory fixes")
	}
	var idle *assignment
	if c.Op == "align" {
		idle = c.waitingReviewer(t)
	}
	if err := c.closedExcept(t, idle); err != nil {
		return err
	}
	run := c.runs[v.Run]
	if run == nil || !run.finished || !run.Passed || run.Candidate != v.ID || run.Checks != t.Checks {
		return notReady("no matching complete regression")
	}
	b, err := c.approvedBrief(t)
	if err != nil {
		return err
	}
	if err := b.checkResults(run); err != nil {
		return err
	}
	a := c.assignments[c.events[v.Reports[requirements]].AssignmentID]
	if a == nil || a.Candidate != v.ID && !v.Aligned {
		return notReady("missing requirements review for this brief")
	}
	if err := c.checkReviewer(t, a); err != nil {
		return err
	}
	return c.reviewed(v)
}

func (c *command) align(t *task) (any, error) {
	q, err := decode[struct {
		versionRequest
		Conflict int64  `json:"conflict,omitempty"`
		Reason   string `json:"reason,omitempty"`
		Review   bool   `json:"review_required,omitempty"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if err = c.gate(t, q.Candidate); err != nil {
		return nil, err
	}
	if t.Conflict != q.Conflict || q.Conflict != 0 && blank(q.Reason) {
		return nil, conflict("identify the conflict and explain its resolution")
	}
	v := *t.Current
	a := alignment{Base: t.Base, Conflicts: []string{}}
	if pending := c.actions[c.Action]; pending != nil {
		if err = json.Unmarshal(pending.Result, &a); err != nil {
			return nil, err
		}
	} else {
		if q.Conflict == 0 {
			a.Base, err = gitBranchHead(c.Project, t.Branch)
			if err != nil {
				return nil, err
			}
			if ok, err := gitIsAncestor(c.Project, t.Base, a.Base); err != nil || !ok {
				return nil, conflict("development branch no longer contains the previous base")
			}
		}
		if _, err = c.append("alignment_requested", a, false, nil); err != nil {
			return nil, err
		}
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	var tree string
	var identical bool
	if q.Conflict == 0 {
		tree, a.Conflicts, identical, err = gitAlign(c.Project, t.gitWorktree, v.Tree, a.Base)
	} else {
		tree, _, err = gitSnapshot(c.Project, t.gitWorktree)
	}
	if err != nil {
		return nil, reconcile("check task worktree before resuming alignment: %v", err)
	}
	if err = c.begin(); err != nil {
		return nil, err
	}
	if len(a.Conflicts) > 0 {
		return c.finish("conflict_detected", a, nil)
	}
	a.Conflicts = []string{}
	a.Review = !identical || q.Review || (v.Tree != tree || a.Base != v.Base) && c.hasTestReports(t.Checks)
	if v.Tree != tree || a.Base != v.Base || a.Review {
		v.ID, v.Run, v.Confirmed = 0, 0, 0
		v.Base, v.Tree = a.Base, tree
		files, err := gitRun(t.Worktree, "diff", "--name-only", "--no-renames", "-z", a.Base, tree, "--")
		if err != nil {
			return nil, err
		}
		v.Paths = gitPaths(files)
	}
	if a.Review {
		v.Reports = map[string]int64{}
		v.NeedEvidence = true
	}
	v.Aligned = true
	a.Candidate = &v
	return c.finish("candidate_aligned", a, nil)
}

type transferResult struct {
	Task      string `json:"task"`
	Branch    string `json:"branch"`
	Candidate int64  `json:"candidate"`
	Commit    string `json:"commit"`
}

func (c *command) transfer(t *task) (any, error) {
	q, err := decode[struct {
		versionRequest
		Message string `json:"message"`
	}](c.Raw)
	if err != nil {
		return nil, err
	}
	if blank(q.Message) {
		return nil, invalid("commit message required")
	}
	if err = c.gate(t, q.Candidate); err != nil {
		return nil, err
	}
	v, w := t.Current, t.gitWorktree
	if !v.Aligned || t.Conflict != 0 || v.Base != w.Base {
		return nil, notReady("align first")
	}
	result := transferResult{Task: t.ID, Branch: w.Branch, Candidate: v.ID}
	pending := c.actions[c.Action]
	if pending == nil {
		if err = c.verifyPredecessors(t, w.Base); err != nil {
			return nil, err
		}
		if err = gitCheckTransfer(c.Project, w, v.Tree); err != nil {
			return nil, conflict("%v", err)
		}
		if _, err = c.append("transfer_requested", v, false, nil); err != nil {
			return nil, err
		}
	} else if pending.Last == "commit_prepared" {
		if err = json.Unmarshal(pending.Result, &result); err != nil {
			return nil, err
		}
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	published := false
	if pending != nil {
		result.Commit, published, err = gitRecoverCommit(c.Project, w, v.Tree, c.Action, result.Commit)
		if err != nil {
			return c.transferError(w, result, err)
		}
	}
	if result.Commit == "" {
		result.Commit, err = gitPrepareCommit(c.Project, w, v.Tree, c.Action, q.Message)
		if err != nil {
			return c.transferError(w, result, err)
		}
	}
	if !published {
		if err = c.begin(); err != nil {
			return nil, err
		}
		if err = c.gate(c.tasks[t.ID], v.ID); err != nil {
			return nil, err
		}
		if c.actions[c.Action].Last != "commit_prepared" {
			if _, err = c.append("commit_prepared", result, false, nil); err != nil {
				return nil, err
			}
		}
		if err = c.commit(); err != nil {
			return nil, err
		}
		if err = gitPublish(c.Project, w, v.Tree, c.Action, result.Commit); err != nil {
			return c.transferError(w, result, err)
		}
	}
	if err = c.begin(); err != nil {
		return nil, err
	}
	reply, err := c.finish("task_transferred", result, nil)
	if err != nil {
		return nil, err
	}
	if err = c.commit(); err != nil {
		return nil, err
	}
	if err = gitRemove(c.Project, w, result.Commit); err != nil {
		return object{"task": result.Task, "branch": w.Branch, "candidate": v.ID, "commit": result.Commit, "retained": w.Worktree, "reason": err.Error()}, nil
	}
	return reply, nil
}

func (c *command) transferError(w gitWorktree, r transferResult, cause error) (any, error) {
	// Only a proven non-publication permits a new action. A lost receipt
	// after update-ref must be reconciled with this same action ID.
	head, err := gitOwnedHead(c.Project, w)
	if err != nil {
		return r, reconcile("%v: %v", cause, err)
	}
	tip, err := gitBranchHead(c.Project, w.Branch)
	if err != nil {
		return r, reconcile("%v: %v", cause, err)
	}
	if head != w.Base {
		ok, err := gitIsAncestor(c.Project, head, tip)
		if err != nil || ok || tip == w.Base {
			return r, reconcile("%v", cause)
		}
	}
	if err = c.begin(); err != nil {
		return nil, err
	}
	return c.finish("operation_failed", r, conflict("transfer stopped: %v", cause))
}
