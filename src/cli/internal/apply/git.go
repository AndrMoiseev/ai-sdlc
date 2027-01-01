package apply

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// gitWorktree is journalled before prepare. The random path also identifies
// the worktree in Git's own registry after an interrupted worktree add.
type gitWorktree struct {
	Branch   string `json:"branch"`
	Base     string `json:"base"`
	Worktree string `json:"worktree"`
}

type gitCommand struct {
	dir, index, input, reflog string
}

func (g gitCommand) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.dir
	cmd.Stdin = strings.NewReader(g.input)
	// The CLI may itself have been called by a hook in another worktree.
	for _, entry := range cmd.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE",
			"GIT_SHALLOW_FILE", "GIT_REFLOG_ACTION", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.Env = append(cmd.Env, "GIT_OPTIONAL_LOCKS=0", "GIT_NO_REPLACE_OBJECTS=1", "GIT_TERMINAL_PROMPT=0")
	if g.index != "" {
		cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+g.index)
	}
	if g.reflog != "" {
		cmd.Env = append(cmd.Env, "GIT_REFLOG_ACTION="+g.reflog)
	}
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
	}
	return strings.TrimSuffix(string(out), "\n"), err
}

func gitRun(dir string, args ...string) (string, error) {
	return gitCommand{dir: dir}.run(args...)
}

func gitExitOne(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1
}

func gitOID(oid string) bool {
	_, err := hex.DecodeString(oid)
	return err == nil && (len(oid) == 40 || len(oid) == 64)
}

func gitHead(root string) (string, error) {
	return gitRun(root, "rev-parse", "--verify", "HEAD^{commit}")
}

const gitBranchPrefix = "refs/heads/sdd-apply/"

func gitBranchHead(root, branch string) (string, error) {
	if !strings.HasPrefix(branch, gitBranchPrefix) {
		return "", fmt.Errorf("expected a local sdd-apply branch, got %q", branch)
	}
	if _, err := gitRun(root, "check-ref-format", branch); err != nil {
		return "", err
	}
	if _, err := gitRun(root, "symbolic-ref", "--quiet", branch); !gitExitOne(err) {
		return "", fmt.Errorf("expected a direct branch reference %s", branch)
	}
	return gitRun(root, "show-ref", "--hash", "--verify", branch)
}

func gitIsAncestor(root, ancestor, commit string) (bool, error) {
	if !gitOID(ancestor) || !gitOID(commit) {
		return false, errors.New("expected two full Git commit IDs")
	}
	_, err := gitRun(root, "merge-base", "--is-ancestor", ancestor, commit)
	if gitExitOne(err) {
		return false, nil
	}
	return err == nil, err
}

func newWorktree(root string) (gitWorktree, error) {
	var w gitWorktree
	temp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return w, err
	}
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return w, err
	}
	id := hex.EncodeToString(token[:])
	w.Worktree = filepath.Join(temp, "sdd-apply-"+id)
	w.Branch = gitBranchPrefix + id
	if err := w.checkLocation(root); err != nil {
		return w, err
	}
	return w, nil
}

func gitPlan(root, branch, base string) (gitWorktree, error) {
	w, err := newWorktree(root)
	if err != nil {
		return w, err
	}
	w.Base = base
	if branch != "" {
		w.Branch = branch
		w.Base, err = gitBranchHead(root, branch)
		if err != nil {
			return w, err
		}
	}
	ok, err := gitIsAncestor(root, base, w.Base)
	if err != nil {
		return w, err
	}
	if !ok {
		return w, fmt.Errorf("branch %s does not contain %s", w.Branch, base)
	}
	return w, nil
}

func (w gitWorktree) checkLocation(root string) error {
	project, err := gitRun(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(w.Worktree))
	if err != nil {
		return err
	}
	if !filepath.IsAbs(dir) || dir != filepath.Dir(w.Worktree) || strings.HasPrefix(w.Worktree+"/", project+"/") || strings.Contains(dir+"/", "/skills/") {
		return fmt.Errorf("worktree %q must be a canonical path outside the project and skill collections", w.Worktree)
	}
	return nil
}

func (w gitWorktree) owner() string {
	return w.Branch + " " + filepath.Base(w.Worktree)
}

// Creating a ref with an empty expected OID is atomic. A collision is only
// ours if the reflog still identifies the exact preparation in the journal.
func gitPrepare(root string, w gitWorktree, createBranch bool) error {
	if !gitOID(w.Base) || !strings.HasPrefix(w.Branch, gitBranchPrefix) {
		return errors.New("invalid Git worktree preparation")
	}
	if err := w.checkLocation(root); err != nil {
		return err
	}
	if createBranch {
		if _, err := gitRun(root, "update-ref", "--no-deref", "--create-reflog", "-m", w.owner(), w.Branch, w.Base, ""); err != nil {
			reason, e := gitRun(root, "reflog", "show", "-1", "--format=%gs", w.Branch)
			if e != nil || reason != w.owner() {
				return err
			}
		}
	}
	tip, err := gitBranchHead(root, w.Branch)
	if err != nil {
		return err
	}
	if tip != w.Base {
		return fmt.Errorf("branch %s moved from %s to %s", w.Branch, w.Base, tip)
	}
	if _, err := os.Lstat(w.Worktree); errors.Is(err, os.ErrNotExist) {
		if _, err := gitRun(root, "worktree", "add", "--detach", "--lock", "--reason", w.owner(), w.Worktree, w.Base); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return err
	}
	if head != w.Base {
		return fmt.Errorf("worktree HEAD differs from %s", w.Base)
	}
	return gitRequireClean(w)
}

func gitOwnedHead(root string, w gitWorktree) (string, error) {
	list, err := gitRun(root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}
	for _, block := range strings.Split(list, "\x00\x00") {
		if !strings.HasPrefix(block, "worktree "+w.Worktree+"\x00") {
			continue
		}
		fields := "\x00" + block + "\x00"
		if !strings.Contains(fields, "\x00locked "+w.owner()+"\x00") || !strings.Contains(fields, "\x00detached\x00") {
			break
		}
		common, err := gitRun(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", err
		}
		actual, err := gitRun(w.Worktree, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir", "--git-path", "locked", "HEAD")
		if err != nil {
			return "", err
		}
		rest, ok := strings.CutPrefix(actual, w.Worktree+"\n"+common+"\n")
		if !ok {
			break
		}
		// A replaced .git file can point to a sibling with the same HEAD.
		lock, head, _ := strings.Cut(rest, "\n")
		reason, err := os.ReadFile(lock)
		if err == nil && strings.TrimSuffix(string(reason), "\n") == w.owner() &&
			gitOID(head) && strings.Contains(fields, "\x00HEAD "+head+"\x00") {
			return head, nil
		}
		break
	}
	return "", fmt.Errorf("cannot verify ownership or detached HEAD of worktree %q", w.Worktree)
}

func gitRequireClean(w gitWorktree) error {
	status, err := gitRun(w.Worktree, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=matching", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	if status != "" {
		return fmt.Errorf("worktree %q contains unrecorded files or changes", w.Worktree)
	}
	tree, err := gitRun(w.Worktree, "rev-parse", "HEAD^{tree}")
	if err != nil {
		return err
	}
	return gitCheckTree(w, tree)
}

// Call only after the transfer is recorded and all task sessions are closed.
func gitRemove(root string, w gitWorktree, commit string) error {
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return err
	}
	tip, err := gitBranchHead(root, w.Branch)
	if err != nil {
		return err
	}
	ok, err := gitIsAncestor(root, commit, tip)
	if err != nil {
		return err
	}
	if !ok || head != commit {
		return errors.New("cannot remove worktree without its transferred commit")
	}
	w.Base = commit
	if err := gitRequireClean(w); err != nil {
		return err
	}
	return gitUnlockAndRemove(root, w)
}

func gitUnlockAndRemove(root string, w gitWorktree) error {
	if _, err := gitRun(root, "worktree", "unlock", w.Worktree); err != nil {
		return err
	}
	if _, err := gitRun(root, "worktree", "remove", w.Worktree); err != nil {
		_, lockErr := gitRun(root, "worktree", "lock", "--reason", w.owner(), w.Worktree)
		return errors.Join(err, lockErr)
	}
	return nil
}
