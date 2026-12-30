package apply

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Only real Git can establish that merge-tree's stages survive a checkout,
// that commit hooks run against the task index and that recovering the CAS
// observes the very same commit. Keep those boundaries in a single repository.
func TestGitTaskTransfer(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.org")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.org")
	root := t.TempDir()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	run := func(dir string, args ...string) string {
		t.Helper()
		out, err := gitRun(dir, args...)
		check(err)
		return out
	}
	write := func(dir, path, text string) {
		t.Helper()
		check(os.WriteFile(filepath.Join(dir, path), []byte(text), 0644))
	}
	read := func(dir, path string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, path))
		check(err)
		return string(b)
	}
	run(root, "init", "--quiet")
	write(root, ".gitignore", "*.tmp\n")
	write(root, "commands", "start\n")
	write(root, "remove", "obsolete\n")
	check(os.Mkdir(filepath.Join(root, "links"), 0755))
	check(os.Symlink("../commands", filepath.Join(root, "links", "commands")))
	check(os.Symlink("links/commands", filepath.Join(root, "alias")))
	run(root, "add", ".")
	run(root, "commit", "-m", "initial")
	base, err := gitHead(root)
	check(err)
	write(root, "commands", "user edit\n")
	write(root, "other", "unrelated\n")
	run(root, "add", "other")
	userIndex := run(root, "write-tree")
	a, err := gitPlan(root, "", base)
	check(err)
	check(gitPrepare(root, a, true))
	check(gitPrepare(root, a, true)) // journal write interrupted after worktree add
	b, err := gitPlan(root, a.Branch, base)
	check(err)
	check(gitPrepare(root, b, false))
	registration := read(a.Worktree, ".git")
	write(a.Worktree, ".git", read(b.Worktree, ".git"))
	if _, err := gitOwnedHead(root, a); err == nil {
		t.Fatal("accepted a pointer to another worktree's index")
	}
	write(a.Worktree, ".git", registration)
	foreign := b
	foreign.Worktree = root
	if gitPrepare(root, foreign, false) == nil || gitRemove(root, foreign, base) == nil {
		t.Fatal("accepted the user's checkout")
	}
	write(a.Worktree, "commands", "start\nA\n")
	write(a.Worktree, "new\nfile", "A\n")
	write(a.Worktree, "ignored.tmp", "build")
	check(os.Remove(filepath.Join(a.Worktree, "remove")))
	check(os.Chmod(filepath.Join(a.Worktree, "commands"), 0755))
	write(b.Worktree, "commands", "start\nB\n")
	treeB, _, err := gitSnapshot(root, b)
	check(err)
	treeA, paths, err := gitSnapshot(root, a)
	check(err)
	if !reflect.DeepEqual(paths, []string{"commands", "new\nfile", "remove"}) || treeA == treeB {
		t.Fatalf("snapshot paths = %q, trees %s and %s", paths, treeA, treeB)
	}
	// Only a real Git snapshot distinguishes the candidate (including an
	// untracked file) from HEAD, the index and subsequent edits in the worktree.
	write(a.Worktree, "commands", "later edit\n")
	replacement := "mutated"
	edit := mutation{File: "commands", Find: "start", Replace: &replacement}
	var experiment string
	check(withExperimentTree(context.Background(), a.Worktree, treeA, &edit, func(dir string) error {
		experiment = dir
		if read(dir, "alias") != "mutated\nA\n" || read(dir, "new\nfile") != "A\n" {
			t.Fatal("mutation used working files or lost the new file")
		}
		for _, name := range []string{".git", "ignored.tmp", "remove"} {
			if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				t.Fatalf("unexpected experiment path %q", name)
			}
		}
		write(dir, "output.tmp", "generated")
		return nil
	}))
	if _, err := os.Stat(experiment); !os.IsNotExist(err) || read(a.Worktree, "commands") != "later edit\n" {
		t.Fatal("experiment retained its checkout or changed the original")
	}
	err = withExperimentTree(context.Background(), a.Worktree, base, nil, func(dir string) error {
		if read(dir, "commands") != "start\n" {
			t.Fatal("baseline did not use the original commit")
		}
		write(dir, "commands", "unverified\n")
		return nil
	})
	if err == nil {
		t.Fatal("accepted results after the command rewrote a source file")
	}
	write(a.Worktree, "commands", "start\nA\n")
	if staged := run(a.Worktree, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("snapshot changed task index: %s", staged)
	}
	run(a.Worktree, "add", "commands")
	write(a.Worktree, "commands", "other contents\n")
	if _, _, err := gitSnapshot(root, a); err == nil {
		t.Fatal("accepted a partially staged file")
	}
	write(a.Worktree, "commands", "start\nA\n")
	write(a.Worktree, "late", "unchecked")
	if gitCheckTransfer(root, a, treeA) == nil {
		t.Fatal("accepted an extra source file")
	}
	check(os.Remove(filepath.Join(a.Worktree, "late")))
	aligned, conflicts, same, err := gitAlign(root, a, treeA, base)
	check(err)
	if !same || aligned != treeA || len(conflicts) > 0 {
		t.Fatal("alignment on the same base changed the candidate")
	}
	commit, published, err := gitRecoverCommit(root, a, treeA, "first", "")
	check(err)
	if commit != "" || published {
		t.Fatal("found a commit before preparation")
	}
	prepared, err := gitPrepareCommit(root, a, treeA, "first", "implement A")
	check(err)
	if _, _, err := gitRecoverCommit(root, a, treeA, "different", prepared); err == nil {
		t.Fatal("accepted a different action")
	}
	// A concurrent unrelated change requires realignment even for a clean merge.
	tip := run(root, "commit-tree", userIndex, "-p", base, "-m", "unrelated")
	run(root, "update-ref", a.Branch, tip, base)
	if gitPublish(root, a, treeA, "first", prepared) == nil {
		t.Fatal("overwrote concurrent branch update")
	}
	aligned, conflicts, same, err = gitAlign(root, a, treeA, tip)
	check(err)
	if !same || aligned == treeA || len(conflicts) > 0 || read(a.Worktree, "other") != "unrelated\n" {
		t.Fatal("did not retain the complete patch on a new base")
	}
	a.Base = tip
	prepared, err = gitPrepareCommit(root, a, aligned, "second", "implement A")
	check(err)
	commit, published, err = gitRecoverCommit(root, a, aligned, "second", "")
	check(err)
	if commit != prepared || published {
		t.Fatal("could not recover interrupted preparation")
	}
	check(gitPublish(root, a, aligned, "second", prepared))
	commit, published, err = gitRecoverCommit(root, a, aligned, "second", prepared)
	check(err)
	if commit != prepared || !published {
		t.Fatal("could not recover interrupted publication")
	}
	if gitRemove(root, a, commit) == nil || read(a.Worktree, "ignored.tmp") != "build" {
		t.Fatal("cleanup lost ignored files")
	}
	check(os.Remove(filepath.Join(a.Worktree, "ignored.tmp")))
	run(a.Worktree, "update-index", "--assume-unchanged", "commands")
	if gitRemove(root, a, commit) == nil {
		t.Fatal("cleanup accepted a hidden index entry")
	}
	run(a.Worktree, "update-index", "--no-assume-unchanged", "commands")
	check(gitRemove(root, a, commit))
	_, conflicts, same, err = gitAlign(root, b, treeB, commit)
	check(err)
	if same || !reflect.DeepEqual(conflicts, []string{"commands"}) {
		t.Fatalf("conflicts = %q, same patch = %t", conflicts, same)
	}
	write(b.Worktree, "commands", "partial\n")
	_, _, _, err = gitAlign(root, b, treeB, commit)
	check(err)
	if read(b.Worktree, "commands") != "partial\n" {
		t.Fatal("lost partial conflict resolution")
	}
	b.Base = commit
	if _, _, err := gitSnapshot(root, b); err == nil {
		t.Fatal("accepted unmerged index entries")
	}
	write(b.Worktree, "commands", "start\nA\nB\n")
	run(b.Worktree, "add", "commands")
	resolved, _, err := gitSnapshot(root, b)
	check(err)
	hook := ".git/hooks/pre-commit"
	write(root, hook, "#!/bin/sh\necho changed > commands\ngit add commands\n")
	check(os.Chmod(filepath.Join(root, hook), 0755))
	if _, err := gitPrepareCommit(root, b, resolved, "third", "implement B"); err == nil {
		t.Fatal("accepted a tree modified by a pre-commit hook")
	}
	if run(root, "rev-parse", a.Branch) != commit || run(root, "rev-parse", "HEAD") != base ||
		run(root, "write-tree") != userIndex || read(root, "commands") != "user edit\n" {
		t.Fatal("unexpected mutation of the development branch or user checkout")
	}
}
