package apply

import "os"

func (a *assignment) reviewsTests() bool {
	return a.Role == reviewer && a.Lens == tests
}

func (a *assignment) directory(t *task) string {
	if a.reviewsTests() {
		if a.TestWorktree == nil {
			return ""
		}
		return a.TestWorktree.Worktree
	}
	return t.Worktree
}

// Plan the path before the intent is committed. No branch or temporary
// commit is needed: HEAD is the base and the index holds the candidate.
func (a *assignment) planTestTree(root string, t *task) error {
	w, err := newWorktree(root)
	if err != nil {
		return err
	}
	w.Branch, w.Base = t.Branch, t.Base
	a.TestWorktree = &w
	a.InputTree = t.Current.Tree
	return nil
}

func (a *assignment) prepareTestTree(root string, t *task) error {
	w := a.TestWorktree
	if !a.matchesTestTree(t) || !gitOID(a.InputTree) || !gitOID(w.Base) {
		return conflict("expected a dedicated worktree for the submitted candidate")
	}
	if err := w.checkLocation(root); err != nil {
		return err
	}
	if _, err := os.Lstat(w.Worktree); !os.IsNotExist(err) {
		return conflict("test worktree path already exists")
	}
	if _, err := gitRun(root, "worktree", "add", "--detach", "--lock", "--reason", w.owner(), "--no-checkout", w.Worktree, w.Base); err != nil {
		return err
	}
	if _, err := gitRun(w.Worktree, "read-tree", "-m", "-u", a.InputTree); err != nil {
		return err
	}
	return a.checkTestTree(root, t)
}

func (a *assignment) matchesTestTree(t *task) bool {
	w, v := a.TestWorktree, t.Current
	return a.reviewsTests() && w != nil && w.Worktree != t.Worktree && v != nil &&
		v.ID == a.Candidate && v.Tree == a.InputTree && w.Base == v.Base && w.Branch == t.Branch
}

func (a *assignment) checkTestTree(root string, t *task) error {
	if !a.matchesTestTree(t) {
		return conflict("test worktree no longer matches candidate")
	}
	return a.verifyTestSnapshot(root)
}

func (a *assignment) verifyTestSnapshot(root string) error {
	w := *a.TestWorktree
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return err
	}
	if head != w.Base {
		return conflict("unexpected test worktree HEAD")
	}
	index, err := gitRun(w.Worktree, "write-tree")
	if err != nil {
		return err
	}
	if index != a.InputTree {
		return conflict("test worktree index differs from reviewed snapshot")
	}
	return gitCheckTree(w, a.InputTree)
}

// Remove only a verified, restored review checkout after its worker has
// stopped. Leave unexpected edits and foreign worktrees for inspection.
func (a *assignment) releaseTestTree(root string, result object) {
	if !a.reviewsTests() || a.TestWorktree == nil {
		return
	}
	w := *a.TestWorktree
	err := a.verifyTestSnapshot(root)
	// Restoring a mutation replaces the inode. Refresh stat data only after
	// independently verifying that the index and files equal the candidate.
	if err == nil {
		_, err = gitRun(w.Worktree, "update-index", "--refresh")
	}
	if err == nil {
		_, err = gitRun(w.Worktree, "read-tree", "-m", "-u", a.InputTree, w.Base)
	}
	if err == nil {
		err = gitUnlockAndRemove(root, w)
	}
	if err != nil {
		result["retained"] = w.Worktree
		result["reason"] = err.Error()
	}
}
