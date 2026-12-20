# Shared API v2

Use the SDD CLI from the project root. Follow [runtime setup](runtime-setup.md)
and check that [api.json](../api.json) declares integer `api_version` 2 before
using shared formats or roles. Pass absolute paths for request files and keep
temporary inputs outside the project and skill collections.

## Document and plan checks

For a plan authored by sdd-spec with a root `spec.md`, run
`mise exec -- sdd skill spec check --change ID --stage plan`.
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

## Check evidence and summaries

sdd-apply owns check registration, execution and evidence storage. Use
`mise exec -- sdd skill apply event --request FILE` for the `checks_register`
and `check_run` events. Inspect the payload for each event with
`mise exec -- sdd skill apply help --event TYPE`.

In shared verification records, a command defaults to `deterministic`.
For a procedure, set `execution_kind` to `deterministic`, `behavioral` or
`manual` alongside the single-key `run` object. sdd-apply accepts only
deterministic checks. Explorer executes the assigned checks. Reviewers
assess the saved evidence without running checks.

The CLI runs the registered argument array directly, captures exit code, start
time and duration, and reports timeout or launch failure as `unavailable`.
It preserves stdout and stderr bytes in the execution's artifact store.
Declare structured reports in the check's `configuration` object.

```json
{"structured_reports": [{"format": "pytest-junit", "path": "reports/results.xml", "required": true}]}
```

Each entry requires a format, a path and a boolean `required` flag. The CLI
reads only the registered paths. Relative paths resolve against the command's
working directory. Absolute external paths are supported. The CLI also treats
`--junitxml` and `--junit-xml` arguments in the command as required reports,
whether the path follows a space or `=`. It captures each report or read
failure before the next check can overwrite the file. Other report formats
remain primary artifacts with unknown test counts.

Schema version 1 summaries bind work, run, assignment, check, role/launch trace,
stage, before/after basis, registry revision, configuration and actual execution
metadata to immutable artifact references. The aggregate names requested,
completed and missing checks, per-check outcomes, source_unchanged and
evidence_complete. Missing or malformed required reports make evidence incomplete
while preserving the actual exit code and command outcome. A failed command
with intact output remains failed even if an agent diagnosis claims success.

Counts use `null` and `unknown_fields` for unobservable values. Generic commands
have no known counts. Pytest JUnit supplies passed, failed (including errors),
skipped and explicitly marked xfailed counts. Xfailed cases are separate from skips.
Collected and xpassed remain null because JUnit cannot establish collection
before selection and non-strict XPASS can appear as an ordinary passing testcase.
Skips describe observed execution, without deciding coverage of required AC.

Each diagnostic excerpt contains at most 4096 characters, the stream reference,
character offset, one-based starting line and truncation flag. It is a tail of
stderr when present, otherwise stdout. Complete streams and structured reports
remain in primary objects. The generated aggregate initializes `diagnosis` to
`null` so agent interpretations stay separate from machine observations.

Use `mise exec -- sdd skill apply read-object --request FILE` with the
execution `directory` and the saved object `reference` to inspect a summary
or raw output without running the check again. Raw envelopes carry identity
and encoding. Report envelopes also retain format and registered path.
Evidence gates verify object digests, identity, current basis and completeness.
Missing, altered or foreign raw objects cannot establish acceptance.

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
