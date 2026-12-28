# Shared API v2

Use the SDD CLI from the project root. Follow [runtime setup](runtime-setup.md)
and check that [api.json](../api.json) declares integer `api_version` 2 before
using shared formats or roles. Pass absolute paths for request files and keep
temporary inputs outside the project and skill collections.

## Document and plan checks

For a plan authored by sdd-spec with a root `spec.md`, use
`mise exec -- sdd skill spec read --change ID` for status. For a fresh
check in the active author session, run
`mise exec -- sdd skill spec check --change ID --stage plan`.
It records the result. The current preparation workflow relies on local
history and exports decisions to `decisions.jsonl`.
Use the following commands for [documents with `sdd_record` entries](document-format.md).

```text
mise exec -- sdd skill shared check-documents --change ID [--work-kind change|refactoring]
mise exec -- sdd skill shared check-plan --change ID [--work-kind change|refactoring]
```

`check-documents` validates document structure and cross-references.
`check-plan` also checks tasks, dependencies and coverage. Choose the work
kind before reading the documents.

- `change` (default) selects `sdd/changes/ID/` with specs under `specs/`.
- `refactoring` selects `sdd/refactoring/ID/`. Use the
  [refactoring format](document-format-refactoring.md) with explicit
  `work_kind: refactoring`, proposal and design, plus tasks for a plan.
  This model has no specs.

`api.json` lists supported `work_kinds` and `document_schemas`. Select
`schema_version` by work kind and document type. State, review and decisions
use version 2 with explicit `work_kind` and `change_id`. The other listed
document types use version 1. Review and approval apply only to the selected
work identity, even when two work directories share the same commit.
If the CLI reports `migration_required`, stop and report the affected
documents. Migration requires separate authorization.

Read `errors` and `warnings` in the version 2 report, then inspect
`checkpoint_status`, `discussion_status`, `review_status` and `approval_status`
separately. Exit 0 means structural success, 1 indicates validation errors,
and 2 indicates an invocation error or unsupported or inaccessible input.
Structural success grants no permission to execute the plan.

In shared verification records, a command defaults to `deterministic`.
For a procedure, set `execution_kind` to `deterministic`, `behavioral` or
`manual` alongside the single-key `run` object.

## Roles and Explorer assignments

```text
mise exec -- sdd skill shared resolve-agent --role ROLE [--parent-model ID] [--parent-effort LEVEL]
mise exec -- sdd skill shared validate-explorer-assignment --request FILE
```

Use the resolved `result.launch.profile` with `sdd agent open-session` as
described in [role profiles and settings](subagents.md). For a saved
[Explorer assignment](explorer.md), supply the assignment and recorded host
capabilities. Check `ready`, `required` and `unavailable` before dispatch.
A missing capability blocks the dependent work.

## Git checkpoint operations

Run `mise exec -- sdd skill shared <operation> --work-kind change|refactoring --change <id>` with operation `inspect-checkpoint`, `initialize-checkpoint`, `accept-checkpoint` or `create-checkpoint`.

The ref is `refs/sdd/checkpoints/<work_kind>/<change-id>/<worktree-key>`.
The key is the SHA-256 digest of the worktree's absolute Git directory path
after resolving symlinks. The CLI updates the ref through Git with a
compare-and-swap check.
Clone/push do not automatically transfer this ref. A missing ref for existing work
requires explicit acceptance; a symbolic ref or a non-commit target is an error.

Initialization establishes the starting point of an explicitly requested new work.
With a clean HEAD and no current ref, `inspect-checkpoint` returns `initialization_required`
only if the work path (`sdd/changes/<id>` or `sdd/refactoring/<id>`) does not exist
and no ref under `refs/sdd/checkpoints/<work_kind>/<id>/` exists in any worktree.
An empty/ignored directory or dangling symlink occupies the ID too. Existing work
without its current ref returns `acceptance_required`; missing artifacts alone do
not authorize a new work. The calling workflow determines new versus resume intent.

`initialize-checkpoint` requires --expected-head OID and --instruction JSON_FILE with text/source
of the request to start the new work. It rechecks the unused identity and clean HEAD,
then creates the ref with compare-and-swap expecting no previous ref and the same HEAD.
It returns `initialized`, writes no working files and creates no commit. Run it before
creating the work directory. Keep the starting HEAD and instruction source in the
first state.md; initialization does not invent a USER state_acceptance decision.
A repeated initialization is not recovery: inspect and resume the now existing work.

`inspect-checkpoint --review-changes` adds reviewed_changes with paths, tree and index_tree.
Review the complete repository diff and staged index before using that observation.
`accept-checkpoint` requires --expected-head OID, --expected-accepted OID|null and
--decision JSON_FILE with id, response, source, date, accepted_commit.
It accepts only clean, unchanged HEAD and writes no working files.
`create-checkpoint` requires `--expected-head OID` and `--expected-accepted OID`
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

## Legacy

Use the [frozen execution contract](../legacy/apply.md) only for
`sdd-apply-legacy`. It covers execution roles, check events and stored evidence.
