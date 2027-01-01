# Git checkpoint operations

Run in the project root. Use absolute paths for JSON requests. Keep temporary
inputs outside the project and skill collections.

Run `mise exec -- sdd checkpoint <operation> --work-kind change|refactoring --change <id>` with operation `inspect`, `initialize`, `accept` or `create`.

The ref is `refs/sdd/checkpoints/<work_kind>/<change-id>/<worktree-key>`.
The key is the SHA-256 digest of the worktree's absolute Git directory path
after resolving symlinks. The CLI updates the ref through Git with a
compare-and-swap check.
Clone/push do not automatically transfer this ref. A missing ref for existing work
requires explicit acceptance; a symbolic ref or a non-commit target is an error.

Initialization establishes the starting point of an explicitly requested new work.
With a clean HEAD and no current ref, `inspect` returns `initialization_required`
only if the work path (`sdd/changes/<id>` or `sdd/refactoring/<id>`) does not exist
and no ref under `refs/sdd/checkpoints/<work_kind>/<id>/` exists in any worktree.
An empty/ignored directory or dangling symlink occupies the ID too. Existing work
without its current ref returns `acceptance_required`; missing artifacts alone do
not authorize a new work. The calling workflow determines new versus resume intent.

`initialize` requires --expected-head OID and --instruction JSON_FILE with text/source
of the request to start the new work. It rechecks the unused identity and clean HEAD,
then creates the ref with compare-and-swap expecting no previous ref and the same HEAD.
It returns `initialized`, writes no working files and creates no commit. Run it before
creating the work directory. Keep the starting HEAD and instruction source in the
first state.md; initialization does not invent a USER state_acceptance decision.
A repeated initialization is not recovery: inspect and resume the now existing work.

`inspect --review-changes` adds reviewed_changes with paths, tree and index_tree.
Review the complete repository diff and staged index before using that observation.
`accept` requires --expected-head OID, --expected-accepted OID|null and
--decision JSON_FILE with id, response, source, date, accepted_commit.
It accepts only clean, unchanged HEAD and writes no working files.
`create` requires `--expected-head OID` and `--expected-accepted OID`
to match the same commit. Pass the nested observation in `--reviewed-changes JSON_FILE`,
the request's `text` and `source` in `--instruction JSON_FILE`, and a nonempty
`--message TEXT`. The main agent verifies the user's authority and the reviewed
content. Subagents do not create commits or update refs.

Results include operation, status, work_kind, change_id, checkpoint_ref, head,
accepted_commit, dirty, changes, diagnostics; writes also include previous_accepted,
created_commit and ref_updated. Inspect exit 0 means observation succeeded, even
when status is dirty or head_mismatch. Write exit 0 means completed/unchanged;
exit 1 means unmet transition condition; exit 2 means tool/check failure.
A no-change transition creates no empty commit. Hooks run normally. Initialization
also reports partial ref writes and post-write races; do not blindly retry it.

Checkpoint creation requires HEAD still at the accepted point, exact reviewed
content and clean completion. Hook mutation, external HEAD changes or failed ref
CAS preserve data and report the actual partial result. A created but unaccepted
commit is recovered by inspect and a user's explicit acceptance of clean HEAD.
No blind retry, reset or automatic acceptance repairs a race.

Changed historical review evidence is diagnostic. Ordinary continuation
checks the accepted point and the next transition. State acceptance never
substitutes for a planning or implementation instruction.
