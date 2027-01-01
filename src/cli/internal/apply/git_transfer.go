package apply

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

func gitCheckBranch(root string, w gitWorktree) error {
	tip, err := gitBranchHead(root, w.Branch)
	if err != nil {
		return err
	}
	if tip != w.Base {
		return fmt.Errorf("branch %s moved from %s to %s, align again", w.Branch, w.Base, tip)
	}
	list, err := gitRun(root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	if strings.Contains(list, "\x00branch "+w.Branch+"\x00") {
		return fmt.Errorf("branch %s is checked out in a worktree", w.Branch)
	}
	return nil
}

func gitCheckTransfer(root string, w gitWorktree, tree string) error {
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return err
	}
	if head != w.Base {
		return fmt.Errorf("worktree HEAD changed from %s to %s", w.Base, head)
	}
	if err := gitCheckTree(w, tree); err != nil {
		return err
	}
	return gitCheckBranch(root, w)
}

// Bind a detached commit to the journalled operation without changing the
// commit message or exposing the caller-supplied action ID in Git history.
func gitTransferReason(actionID string) string {
	return fmt.Sprintf("sdd-apply transfer %x", sha256.Sum256([]byte(actionID)))
}

func gitVerifyCommit(w gitWorktree, tree, actionID, commit string) error {
	if !gitOID(commit) {
		return errors.New("expected a full prepared commit ID")
	}
	shape, err := gitRun(w.Worktree, "show", "--no-patch", "--no-notes", "--format=%T%n%P", commit, "--")
	if err != nil {
		return err
	}
	if shape != tree+"\n"+w.Base {
		return fmt.Errorf("commit %s does not have the checked tree and sole parent %s", commit, w.Base)
	}
	last, err := gitRun(w.Worktree, "reflog", "show", "-1", "--format=%H %gs", "HEAD")
	if err != nil {
		return err
	}
	prefix := "sdd-apply transfer "
	if actionID != "" {
		prefix = gitTransferReason(actionID) + ":"
	}
	if !strings.HasPrefix(last, commit+" "+prefix) {
		return fmt.Errorf("cannot link detached commit %s to this transfer", commit)
	}
	return nil
}

// The caller must journal this OID before gitPublish. Running git commit in
// the task worktree preserves normal hook and signing behaviour.
func gitPrepareCommit(root string, w gitWorktree, tree, actionID, message string) (string, error) {
	if actionID == "" || strings.TrimSpace(message) == "" {
		return "", errors.New("a transfer needs an action ID and a commit message")
	}
	if err := gitCheckTransfer(root, w, tree); err != nil {
		return "", err
	}
	if _, err := gitRun(w.Worktree, "read-tree", tree); err != nil {
		return "", err
	}
	staged, err := gitRun(w.Worktree, "write-tree")
	if err != nil {
		return "", err
	}
	if staged != tree {
		return "", fmt.Errorf("prepared index differs from checked tree %s", tree)
	}
	g := gitCommand{dir: w.Worktree, reflog: gitTransferReason(actionID)}
	if _, err := g.run("-c", "core.logAllRefUpdates=true", "commit", "-m", message); err != nil {
		return "", err
	}
	commit, err := gitOwnedHead(root, w)
	if err != nil {
		return "", err
	}
	if err := gitVerifyCommit(w, tree, actionID, commit); err != nil {
		return "", err
	}
	return commit, nil
}

// A missing prepared OID is an unknown outcome. Only an unchanged detached
// HEAD and a still valid candidate allow another attempt at git commit.
func gitRecoverCommit(root string, w gitWorktree, tree, actionID, prepared string) (string, bool, error) {
	if actionID == "" {
		return "", false, errors.New("missing transfer action ID")
	}
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return "", false, err
	}
	if prepared == "" && head == w.Base {
		return "", false, gitCheckTransfer(root, w, tree)
	}
	if prepared != "" && prepared != head {
		return "", false, fmt.Errorf("prepared commit %s differs from detached HEAD %s", prepared, head)
	}
	if err := gitVerifyCommit(w, tree, actionID, head); err != nil {
		return "", false, err
	}
	tip, err := gitBranchHead(root, w.Branch)
	if err != nil {
		return "", false, err
	}
	if tip != w.Base {
		contains, err := gitIsAncestor(root, head, tip)
		if err != nil {
			return "", false, err
		}
		if !contains {
			return head, false, fmt.Errorf("branch %s moved to %s without prepared commit %s", w.Branch, tip, head)
		}
		return head, true, nil
	}
	return head, false, gitCheckTree(w, tree)
}

func gitPublish(root string, w gitWorktree, tree, actionID, commit string) error {
	if !gitOID(commit) {
		return errors.New("missing prepared commit")
	}
	_, published, err := gitRecoverCommit(root, w, tree, actionID, commit)
	if err != nil || published {
		return err
	}
	if err := gitCheckBranch(root, w); err != nil {
		return err
	}
	_, err = gitRun(root, "update-ref", "--no-deref", "-m", gitTransferReason(actionID), w.Branch, commit, w.Base)
	return err
}
