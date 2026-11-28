# Runtime and storage

Run SDD commands through `mise exec -- sdd` from the project root. Fresh measurements use the
configured [project collection command](collection.md#project-collection-command).

## Report storage

Before producing materials, establish
`<project-root>/memory/tech-debt/audits/<date-time>/` and use its absolute path as
`<report-dir>`. Use a UTC start timestamp `YYYY-MM-DDTHH-mm-ssZ`, for example
`2026-11-14T14-30-00Z`. For a collision use fractional seconds before `Z` (up to
six digits) and create an unused directory. Keep a descriptive audit title inside
the report. Resume an unfinished audit in its existing directory. Retain completed
audit materials; later investigations use a new timestamp and link their predecessors.

The current plan is separate: `memory/tech-debt/plan/plan.md` and
`memory/tech-debt/plan/tasks/<task-name>/task.md`. Follow
[plan maintenance](tech-debt-plan.md) for automatic additions and user changes.
Measurement and ranking commands write only inside audit directories.
After the complete full audit succeeds, the final `status` command alone replaces
`memory/tech-debt/status.json`, `status.md` and `status-indicators.md` under the
[publication contract](quality-indicators.md#publication).

| Material | Location relative to `<report-dir>` |
| --- | --- |
| Final report and continuation state | `report.md`, `state.json` |
| Audit configuration and collection plan | `collection-input.json`, `collection-plan.md` |
| One retained copy of each raw input and tool logs | `raw/`, `logs/` |
| Collection parameters, output links and outcomes; no value tables | `collection.json` |
| Effective numerical policy | `collection.json.analysis_policy`, read through `mise exec -- sdd architect metrics policy --collection` |
| Calculated project/module aggregates, awaiting final publication | `metrics/quality-indicators.json` |
| One metric at one granularity | `metrics/<metric>/<granularity>.jsonl` |
| Keyed sorting and threshold selections | `selections/rankings.jsonl`, `selections/signals.jsonl` |
| Preliminary groups with overlaps and complete investigation queue | `selections/candidate-groups.jsonl`, `selections/investigation-queue.jsonl` |
| Candidate shortlist and diagnosis index | `diagnosis.md` |
| Separate bounded diagnoses | `diagnoses/<group-id>/diagnosis-<n>.md` |
| Saved assignment, launch and worker result | `assignments/<assignment-id>/request.json`, `launch.json`, `result.json` |
| Six-section Markdown recommendation cards | `recommendations/<id>.md` |
| Compact ranking metadata, validated ordering and optional rendered table | `cards.json`, `ranked-<n>.json`, `ranked-<n>.md` |

Source paths are relative to the project with `/`. Markdown links are relative to
the containing document; measurement addresses are relative to the report directory,
and the metadata's `card` path is relative to `cards.json`. Resolve writes inside the intended report,
including symlinks. `collect --output` accepts the report directory itself, including
pre-existing `raw/` and plans, but rejects an existing `collection.json`, `metrics/`
or `selections/`. Further collection uses a new timestamped audit directory, linked from
the audit being continued. Do so only for a measurement need, never a version check.

The aggregate document is separate from keyed JSONL diagnostics. Do not copy source trees.
Keep each audit's input in `collection-input.json` beside its output `collection.json`,
which records used measurement parameters and resolved [analysis policy](analysis-policy.md).
All paths in input configuration are project-relative with `/`, including report
paths and command arguments. Pass the project root as runtime `--repository` for
`configure`, `collect`, `evidence`, `rank` and `status`; cwd and the input file's location do
not define the path base.
Project numerical overrides in `.sdd/architect/analysis-policy.json` are read-only;
changing project settings belongs to user-initiated `sdd-setup`. Copy external
reports once into `raw/` before saving their project-relative input paths;
the collector reuses inputs already there.

Retain partial outputs and concrete gaps. The collection description starts with
`status: incomplete` and every planned output marked incomplete. Normal completion
accounts for each output as `complete`, `unavailable` or `error`; an interrupted
calculation remains distinguishable from a successful empty JSONL file. Outcome
metadata, parameters and gaps stay outside metric rows.
In a full audit, a required source failure sets collection `status: blocked` and
raises an actionable error. No live status file is touched. Independent partial
chains are allowed only for explicitly focused work.

Use the [assignment contract](orchestration.md) for roles and output ownership.
The orchestrator writes requests, launch evidence, plans and continuation state;
workers write named outputs. Retain finished diagnoses; further work uses a new
numbered diagnosis. Verify the previous writer has stopped before transferring
an output. Current inputs are described by scope and paths, without content hashes.

## Execution environment

Keep temporary inputs and workspaces outside the project and skill collections. Verify `mise exec -- sdd architect metrics policy --help` and pass absolute paths.

```text
mise exec -- sdd architect metrics policy --repository "<project-root>" --get investigation.candidate_group_limit
mise exec -- sdd architect metrics configure --repository "<project-root>" --input "<external-temporary-dir>/collection-candidate.json" --output "<report-dir>/collection-input.json"
mise exec -- sdd architect metrics collect --repository "<project-root>" --config "<report-dir>/collection-input.json" --output "<report-dir>"
mise exec -- sdd architect metrics evidence --repository "<project-root>" --collection "<report-dir>/collection.json" --group group-0001 --output "<report-dir>/diagnoses/group-0001/evidence-1.json"
mise exec -- sdd architect metrics policy --collection "<report-dir>/collection.json" --get recommendations.report_limit
mise exec -- sdd architect metrics rank --repository "<project-root>" --collection "<report-dir>/collection.json" --recommendations "<report-dir>/cards.json" --output "<report-dir>/ranked-1.json" --markdown "<report-dir>/ranked-1.md"
mise exec -- sdd architect metrics status --repository "<project-root>" --collection "<report-dir>/collection.json"
```

`configure` reads candidate JSON from `--input` or stdin and validates before
writing the audit's `collection-input.json`. It rejects absolute paths on either
OS, drive-relative paths, parent traversal and host paths embedded in provenance.
It can update the input only before collection artifacts exist; started collections
retain their configuration. Use this helper for every configuration write.
`collect` revalidates input and checks resolved project paths, including symlinks.

`policy` is the read-only numerical-settings interface for agents. `collect` prepares the complete catalog, selections, preliminary groups and their
queue before substantive analysis. Its stdout gives the path to `collection.json`
and counts of outputs, candidate groups and gaps. Gap details are in the file. `rank` runs
after cards are authored; it checks their six-section Markdown structure and reads
only cited metric files and current source paths. Narrative stays in the Markdown
cards; JSON carries addresses, statuses and effects for ranking.
Generated Markdown is an input to the final report; the assigned architect authors
`report.md`. Existing ranked output files are rejected to preserve retained results.
`status` runs only after report and plan completion. For an explicitly focused route,
add `--focused` to `collect`; that collection cannot publish project status.

Register resolved commands, cwd, paths, expected outputs and limits in
`collection-plan.md` before assigning checks. Execute only the exact assigned set.

The collector launches the project's configured argument array directly in the project
root. Its runtime policy bounds the command. Treat per-report commands only as
provenance. Focused import of supplied reports requires no project command.

On filesystem errors, report the first failing path. Probe with the same interpreter
and launch method, then use the host's normal permission mechanism if necessary.
Preserve sandbox and ACLs. Windows commands launched by the collector are hidden;
timeouts stop their process trees. Report command text is never executed implicitly.

## Continuation state commands

The orchestrator runs this helper directly; it does not dispatch state maintenance
to a worker. These commands are the exclusive agent interface to saved `state.json`:
read through `read`, prepare the changed document, and persist through `write`.
Use `check` for material consistency. Run from the same environment as the metric commands:

```text
mise exec -- sdd architect audit-state read --report-dir "<report-dir>"
mise exec -- sdd architect audit-state check --report-dir "<report-dir>"
mise exec -- sdd architect audit-state write --report-dir "<report-dir>" --input "<external-temporary-dir>/state-input.json"
```

`write` also accepts the whole JSON document on stdin when `--input` is omitted.
Prepare candidates outside the project/package, preserve exact user constraints,
and use `write` for each update. It validates the schema and internal relationships,
flushes a temporary sibling in the audit directory and atomically replaces
`state.json`; it cleans up the sibling when the operation returns. A failure before
replacement preserves the old file. The orchestrator is the only writer.

`read` validates and returns the saved JSON. `check` additionally verifies linked
material through the [continuation contract](continuation.md#save-continuation-state)
and returns `valid` and `issues`, with a nonzero exit code for issues. `write` applies
these material checks before saving `phase: complete`. Saving unfinished state is
possible while linked evidence is unavailable, so recovery work can be retained.
Run `check` before dependent work and obtain fresh host observations on resumption.

## Developer validation

The repository's `scripts/tests/sdd/check_packages.py sdd-architect` checks packaged
resources and detekt service descriptors. The host ABI tests and reproducible build
are maintained in `tools/detekt-measurements/`.
