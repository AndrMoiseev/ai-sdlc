package apply

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func gitPaths(data string) []string {
	if data == "" {
		return []string{}
	}
	return strings.Split(strings.TrimSuffix(data, "\x00"), "\x00")
}

func gitSnapshot(root string, w gitWorktree) (string, []string, error) {
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return "", nil, err
	}
	if head != w.Base {
		return "", nil, fmt.Errorf("expected detached HEAD %s, found %s", w.Base, head)
	}
	tree, err := gitCapture(w)
	if err != nil {
		return "", nil, err
	}
	names, err := gitRun(w.Worktree, "diff", "--name-only", "--no-renames", "-z", w.Base, tree, "--")
	return tree, gitPaths(names), err
}

// Capture the files independently of the executor's index. The temporary
// index lives in this worktree's private Git directory, outside the checkout.
func gitCapture(w gitWorktree) (string, error) {
	dir, err := gitRun(w.Worktree, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	temp, err := os.MkdirTemp(dir, "sdd-apply-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	g := gitCommand{dir: w.Worktree, index: filepath.Join(temp, "index")}
	if _, err := g.run("read-tree", "--no-sparse-checkout", w.Base); err != nil {
		return "", err
	}
	if _, err := g.run("-c", "core.filemode=true", "-c", "core.fsmonitor=false", "add", "--all", "--", "."); err != nil {
		return "", err
	}
	// A gitlink cannot capture pending edits inside a nested checkout.
	if _, err := g.run("diff-files", "--quiet", "--ignore-submodules=none"); err != nil {
		return "", fmt.Errorf("files or submodules changed during snapshot: %w", err)
	}
	tree, err := g.run("write-tree")
	if err != nil {
		return "", err
	}
	if err := gitCheckIndex(w, tree); err != nil {
		return "", err
	}
	return tree, nil
}

// A path may be unstaged or fully staged. If the index differs from both
// the base and the files, choosing either version would silently drop work.
func gitCheckIndex(w gitWorktree, tree string) error {
	entries, err := gitRun(w.Worktree, "ls-files", "-v", "-z")
	if err != nil {
		return err
	}
	for _, entry := range gitPaths(entries) {
		if entry[0] == 'M' || entry[0] == 'S' || (entry[0] >= 'a' && entry[0] <= 'z') {
			return fmt.Errorf("unresolved conflict or hidden index entry for %q", entry[2:])
		}
	}
	staged, err := gitRun(w.Worktree, "diff", "--cached", "--name-only", "--no-renames", "-z", w.Base, "--")
	if err != nil || staged == "" {
		return err
	}
	other, err := gitRun(w.Worktree, "diff", "--cached", "--name-only", "--no-renames", "-z", tree, "--")
	if err != nil {
		return err
	}
	changed := make(map[string]bool)
	for _, path := range gitPaths(staged) {
		changed[path] = true
	}
	for _, path := range gitPaths(other) {
		if changed[path] {
			return fmt.Errorf("index and working files disagree on %q", path)
		}
	}
	return nil
}

func gitCheckTree(w gitWorktree, tree string) error {
	actual, err := gitCapture(w)
	if err != nil {
		return err
	}
	if actual != tree {
		return fmt.Errorf("candidate tree changed from %s to %s", tree, actual)
	}
	return nil
}

// The raw diff includes both blob IDs and modes for every changed path.
// A change to even one of those inputs calls for a fresh review.
func gitPatch(dir, base, tree string) (string, error) {
	return gitRun(dir, "diff", "--raw", "-z", "--no-abbrev", "--no-renames", "--ignore-submodules=none", base, tree, "--")
}

type gitMerge struct {
	tree      string
	conflicts []string
	stages    string
}

// merge-tree computes the result and all index stages without touching any
// checkout. With -z each record contains a single tab before the literal path.
func gitMergeResult(w gitWorktree, tree, tip string) (gitMerge, error) {
	var merged gitMerge
	out, err := gitRun(w.Worktree, "merge-tree", "--write-tree", "--merge-base="+w.Base, "--no-messages", "-z", tip, tree)
	if err != nil && !gitExitOne(err) {
		return merged, err
	}
	var stages string
	merged.tree, stages, _ = strings.Cut(out, "\x00")
	if !gitOID(merged.tree) || (err != nil) != (stages != "") {
		return merged, errors.New("Git did not return a complete merge result")
	}
	merged.conflicts = []string{}
	var input strings.Builder
	seen := map[string]bool{}
	for _, stage := range gitPaths(stages) {
		_, path, ok := strings.Cut(stage, "\t")
		if !ok || path == "" {
			return merged, errors.New("invalid conflict entry from git merge-tree")
		}
		if !seen[path] {
			seen[path] = true
			merged.conflicts = append(merged.conflicts, path)
			// Remove stage 0 before recording the common base and both sides.
			fmt.Fprintf(&input, "0 %s\t%s\x00", strings.Repeat("0", len(tree)), path)
		}
	}
	input.WriteString(stages)
	merged.stages = input.String()
	return merged, nil
}

func (m gitMerge) install(w gitWorktree, tree string) error {
	g := gitCommand{dir: w.Worktree}
	if _, err := g.run("read-tree", tree); err != nil {
		return err
	}
	if _, err := g.run("update-index", "--refresh"); err != nil {
		return err
	}
	// A two-tree checkout refuses to overwrite unrelated local changes.
	if _, err := g.run("read-tree", "-m", "-u", tree, m.tree); err != nil {
		return err
	}
	if m.stages != "" {
		g.input = m.stages
		_, err := g.run("update-index", "-z", "--index-info")
		return err
	}
	return nil
}

// On conflict, return the original paths even if the orchestrator has since
// edited them. Only an explicit resolution with its own evidence may proceed.
func gitAlign(root string, w gitWorktree, tree, tip string) (string, []string, bool, error) {
	if !gitOID(w.Base) || !gitOID(tree) || !gitOID(tip) {
		return "", nil, false, errors.New("expected full Git IDs for alignment")
	}
	head, err := gitOwnedHead(root, w)
	if err != nil {
		return "", nil, false, err
	}
	reason := "sdd-apply align " + w.Base + " " + tree
	replay := head == tip && tip != w.Base
	switch {
	case replay:
		last, err := gitRun(w.Worktree, "reflog", "show", "-1", "--format=%gs", "HEAD")
		if err != nil || last != reason {
			return "", nil, false, errors.New("cannot identify interrupted alignment")
		}
	case head != w.Base:
		// A failed branch update may leave the prepared commit detached.
		if err := gitVerifyCommit(w, tree, "", head); err != nil {
			return "", nil, false, err
		}
	}
	if !replay {
		if err := gitCheckTree(w, tree); err != nil {
			return "", nil, false, err
		}
	}
	if tip == w.Base && head == w.Base {
		return tree, []string{}, true, nil
	}
	result, err := gitMergeResult(w, tree, tip)
	if err != nil {
		return "", nil, false, err
	}
	if !replay {
		if err := result.install(w, tree); err != nil {
			return "", nil, false, err
		}
		if _, err := gitRun(w.Worktree, "update-ref", "--no-deref", "--create-reflog", "-m", reason, "HEAD", tip, head); err != nil {
			return "", nil, false, err
		}
	}
	if len(result.conflicts) != 0 {
		return "", result.conflicts, false, nil
	}
	oldPatch, err := gitPatch(w.Worktree, w.Base, tree)
	if err != nil {
		return "", nil, false, err
	}
	w.Base = tip
	if err := gitCheckTree(w, result.tree); err != nil {
		return "", nil, false, err
	}
	newPatch, err := gitPatch(w.Worktree, tip, result.tree)
	return result.tree, result.conflicts, oldPatch == newPatch, err
}
