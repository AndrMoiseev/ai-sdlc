# Shared API v2

`api.json` declares the package API version, independently of document
`schema_version`. Consumers require integer API version 2 and reject missing,
incomplete or incompatible packages before operating on project data.
This is an internal contract of aisdlc-core, not a per-skill dependency declaration.
Install and update the entire bundle; its skill folders use the shared sibling.

Use `mise exec -- sdd skill shared check-documents` and `mise exec -- sdd skill shared check-plan` for document and plan diagnostics, `mise exec -- sdd skill shared inspect-checkpoint|initialize-checkpoint|accept-checkpoint|create-checkpoint` for Git checkpoints, `mise exec -- sdd skill shared resolve-agent` for role selection and `mise exec -- sdd skill shared validate-explorer-assignment --request FILE` for saved assignments and capability observations. Run each command with absolute paths. See [runtime setup](runtime-setup.md) and the [assignment contract](explorer.md).

The normative data formats are [document formats](document-format.md) and
[settings](subagents.md). `schemas/settings.schema.json` describes settings v1;
the settings reader also rejects duplicate keys and whitespace-only names. Document checks enforce cross-record and filesystem constraints.
Execution events and state remain owned by sdd-apply.

## Python library API

Python consumers and package tests can use `sdd_shared.module(name)` to import a single domain module. The package exposes the following contracts.

| Module | Public operations |
|---|---|
| `subagents` | Role catalogue, settings, selection, launch identity and strict JSON reads |
| `explorer` | Assignment shape and observed host capabilities |
| `check_runner`, `check_summary` | Exact command execution, timeouts, captured output, structured reports, JUnit counts and aggregate summaries |
| `documents`, `paths` | Parsing, record IDs, contained paths, work roots and verification locations |
| `validation`, `reviews`, `checkpoints` | Document validation, review and approval diagnostics, and accepted Git checkpoints |

## Check evidence and summaries

`check_runner.run_command` uses `shell=False`, captures exit code, UTC start
time and monotonic duration, and reports timeout or launch failure as unavailable.
It returns decoded stdout/stderr for inspection and base64 copies preserving
every captured byte. Callers persist the raw outputs before returning a compact
summary. The shared runner does not write an execution journal or accept work.

Register optional reports in a check's configuration:

```json
{"structured_reports": [{"format": "pytest-junit", "path": "reports/results.xml", "required": true}]}
```

Each entry requires format, path and a boolean required flag. Read only exact
registered paths through the consumer's artifact adapter. Absolute external
result paths are supported; relative paths resolve against the command's cwd.
Access errors remain evidence limitations. Preserve the declared path and its
resolved identity without searching for alternative reports.
`report_specs` also recognizes `--junitxml` and `--junit-xml`, with a separate
value or `=value`, already present in the exact command. These reports are
required; discovery never adds arguments or changes the command. Other formats
are retained as primary artifacts with unknown test counts.
Capture each report's bytes or read failure immediately after its producing
command, before the next check runs. Later persistence uses that captured
snapshot, so reusing an output path cannot replace an earlier check's evidence.

Schema version 1 summaries bind work, run, assignment, check, role/launch trace,
stage, before/after basis, registry revision, configuration and actual execution
metadata to immutable artifact references. The aggregate names requested,
completed and missing checks, per-check outcomes, source_unchanged and
evidence_complete. Missing or malformed required reports make evidence incomplete
while preserving the actual exit code and command outcome. A failed command
with intact output remains failed even if an agent diagnosis claims success.

Counts use null and unknown_fields for unobservable values. Generic commands
have no known counts. Pytest JUnit supplies passed, failed (including errors),
skipped and explicitly marked xfailed counts. Xfailed cases are separate from skips.
Collected and xpassed remain null: JUnit cannot establish collection before
selection, and non-strict XPASS can appear as an ordinary passing testcase.
Skips describe observed execution, without deciding coverage of required AC.

Each diagnostic excerpt contains at most 4096 characters, the stream reference,
character offset, one-based starting line and truncation flag. It is a tail of
stderr when present, otherwise stdout. Complete streams and structured reports
remain in primary objects. Agent diagnosis is separate from machine fields;
apply's generated aggregate initializes it to null.

Apply stores these objects using its existing artifact/object adapters. Its
check_run response contains the aggregate and summary references, without raw
stdout/stderr. Large lists use existing object references. Use read_object to
read a summary and its raw references without executing the command again.
Raw envelopes carry identity and encoding (text or base64); report envelopes
also retain format and registered path. Evidence gates verify object digests,
identity, current basis and completeness before using a summary. Missing,
altered or foreign raw objects cannot establish acceptance.

## Compatibility

Install API v2 consumers together. State/review/decisions use schema_version 2;
proposal/spec/design/tasks/questions/summary and lens index retain version 1.
Schema selection uses both work_kind and document_type. Check/checkpoint JSON
uses schema_version 2. Legacy normative manifests are migration evidence only.
A v1 current package requires migration_required and explicit acceptance of clean
HEAD before a separately authorized migration. Preserve reports without a proven
reviewed OID as legacy evidence outside the active v2 report set.

Apply execution basis uses plan_commit and document_paths instead of the normative
basis.manifest. Its persisted format requires explicit migration; independent
candidate, check registry and transfer integrity checks retain their own hashes.

## Refactoring document model

`api.json.work_kinds` advertises `change` and `refactoring`;
`document_schemas` lists supported versions for each kind/type pair. Version selection is per kind and document type as listed above; ordinary covers retains its meaning.

`documents.read_document(path, work_kind="change")` selects the schema using the
explicit context, declared kind, document type and version. Refactoring requires
an explicit context and `work_kind: refactoring` in frontmatter. Known SDD directory
roots must match the selection. For unchanged v1 document types, missing kind retains the ordinary change contract. V2 state/review/decisions require explicit identity.

`validation.validate_documents(project_root, work_root, stage, work_kind="change")`
validates either model. Refactoring reads proposal/design and, for plan, tasks;
it requires `sdd/refactoring/<change_id>` and no specs. The return shape preserves
errors/warnings and plan tasks/progress. These are structural facts, not evidence
of whole-work completion or runtime retirement of transitional checks.

Select the work kind explicitly using the CLI. The full model is in the
[refactoring format](document-format-refactoring.md) and its linked JSON schema.
`paths.change_root(project_root, change_id, work_kind="change")` resolves either
allowed root with containment checks, including existing linked parents.
`paths.list_work(project_root, change_id=None)` returns explicit kind, ID, root
and `has_plan` for both roots without selecting a first match.

Check accepts `--work-kind change|refactoring`, defaulting to change. Review and approval checks bind kind and ID; equal commits do not transfer authority between identities.

`reviews.review_status(project_root, work_root, stage, work_kind="change")`
checks that the selected root and document identities agree. State, decisions and review v2 require explicit work_kind and change_id for both kinds. Questions and summary retain their v1 schemas.

Apply validate/initialize accept `work_kind`, defaulting to `change` for existing
calls. Explicit null requests discovery across both roots; ambiguity returns the
available identities. Refactoring bases separate executable `tasks`, local
`acceptance` and whole-work `verification`. Initialize stores the latter records
as ID-keyed mappings without declaring them confirmed. Initial dashboards show
pending tasks and local criteria; read verifies the selected execution root.

## Git checkpoint operations

Run `mise exec -- sdd skill shared <operation> --work-kind change|refactoring --change <id>` with operation `inspect-checkpoint`, `initialize-checkpoint`, `accept-checkpoint` or `create-checkpoint`.

The ref is `refs/sdd/checkpoints/<work_kind>/<change-id>/<worktree-key>`.
The key is SHA-256 of the canonical absolute worktree Git directory (realpath,
platform normcase, UTF-8); it identifies location, not document contents.
Use Git APIs, including compare-and-swap update-ref, rather than editing .git.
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
`create-checkpoint` takes the same expected flags plus --reviewed-changes JSON_FILE
(the nested observation only), --instruction JSON_FILE with text/source and available
USER IDs, and --message TEXT. Keep temporary JSON inputs outside project and skills.
The main agent attests actual user authority and reviewed content; scripts cannot
prove a user's authorship. Subagents do not create commits or update refs.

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

check reports checkpoint_status separately from review_status, approval_status
and discussion_status. Changed historical review evidence is diagnostic; ordinary
continuation checks the accepted point and next transition, not all past documents.
State acceptance never substitutes for a planning or implementation instruction.

`module("check_kinds").execution_kind(check)` validates the explicit execution
kind on a verification record. It returns deterministic for an unmarked command;
a procedure requires `execution_kind: deterministic|behavioral|manual` outside
its single-key `run`. Unknown types raise `ValueError`. Both document parsers and
apply registration consume this contract; API and document versions are unchanged.

The calling workflow assigns deterministic execution to explorer and keeps
criterion assessment separate. The shared format names all three kinds, but
sdd-apply accepts only deterministic checks and rejects manual/behavioral checks,
including typed commands. Its verification review lens assesses saved evidence;
reviewers never execute checks. Shared summaries
preserve primary evidence and unknown counts; they neither grant execution
permission nor establish acceptance. See [assignment and results](explorer.md).
