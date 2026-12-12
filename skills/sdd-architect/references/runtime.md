# Runtime and storage

Run SDD commands through `mise exec -- sdd` from the project root. Fresh measurements use the
scope saved in [this audit’s configuration](collection.md#prepare-audit-configuration).

## Report storage

Run `mise exec -- sdd skill architect audit-paths` once for a new audit.
For resumption add `--id "<UTC-timestamp>"` from the same checkout.
The command computes paths without creating files. Keep the returned `id`
as `report` in state and assignments. Use the absolute paths it returns.

- `audit_dir` is `<audit-dir>` throughout these instructions, including the
  value of `--report-dir`. Create it privately (mode `0700`). It is under
  `~/.sdd/architect/<checkout-key>/audits/<id>/`. The key is the SHA-256 of
  the canonical absolute checkout path. Keep **all** intermediate files here,
  including temporary inputs, worker records, redirected command output and
  personal notes. Never fall back to storing them in the checkout.
- `report` is the sole project output, `memory/tech-debt/audits/<id>/report.md`.
  During the report phase, after accepting the [draft](decision-output.md)
  and checking state, the orchestrator runs
  `mise exec -- sdd skill architect publish-report --report-dir "<audit-dir>"`.
  This checks file links against the Git index and rejects private references
  before creating the project report. Without file links the check needs no Git.
  If rejected, correct the draft and retry. On resume, verify an existing published report
  against the accepted draft and reuse it without overwriting.
- `status_dir` is the personal directory for this checkout. Only a successful
  full audit updates its [summary](quality-indicators.md#publication).
  Later investigations use fresh IDs. Retain earlier materials privately.

| Private material | Location relative to `<audit-dir>` |
| --- | --- |
| Draft and continuation state | `report-draft.md`, `state.json` |
| Audit configuration and collection plan | `collection-input.json`, `collection-plan.md` |
| One retained copy of each raw input and tool logs | `raw/`, `logs/` |
| Collection parameters, output links and outcomes; no value tables | `collection.json` |
| Effective numerical policy | `collection.json.analysis_policy`, read through `mise exec -- sdd skill architect read-policy --collection` |
| Calculated project/module aggregates, awaiting final publication | `metrics/architecture-indicators.json` |
| One metric at one granularity | `metrics/<metric>/<granularity>.jsonl` |
| Signals, candidate groups and internal queue | `selections/signals.jsonl`, `selections/candidate-groups.jsonl`, `selections/investigation-queue.jsonl` |
| Saved assignment, launch and worker result with analysis | `assignments/<assignment-id>/request.json`, `launch.json`, `result.json` |

Use `/` for relative paths. Resolve source roots, declared class paths and
command metadata against the project. Resolve imported reports under
`<audit-dir>/raw/` and measurement addresses against `<audit-dir>`.
Do not copy source trees. The collector accepts an existing plan and raw
inputs but refuses to replace `collection.json`, `metrics/` or `selections/`.
Use a new audit ID if fresh measurement is necessary.

Retain partial outputs and concrete gaps. The collection description starts with
`status: incomplete` and every planned output marked incomplete. Normal completion
accounts for each output as `complete`, `unavailable` or `error`; an interrupted
calculation remains distinguishable from a successful empty JSONL file. Outcome
metadata, parameters and gaps stay outside metric rows.
In a full audit, a required source failure sets collection `status: blocked` and
raises an actionable error. No live status file is touched. Independent partial
chains are allowed only for explicitly focused work.

Use the [assignment contract](orchestration.md) for roles and output ownership.
The orchestrator writes requests, launch evidence, the collection plan and continuation state;
workers write named outputs. Verify the previous writer has stopped before transferring
an output. Current inputs are described by scope and paths, without content hashes.

## Execution environment

Keep temporary inputs and workspaces outside the project and skill collections. Verify `mise exec -- sdd skill architect read-policy --help` and pass absolute paths.

```text
mise exec -- sdd skill architect read-policy --get investigation.candidate_group_limit
mise exec -- sdd skill architect configure-collection --input "<audit-dir>/collection-candidate.json" --output "<audit-dir>/collection-input.json"
mise exec -- sdd skill architect collect-metrics --config "<audit-dir>/collection-input.json" --output "<audit-dir>"
mise exec -- sdd skill architect read-evidence --collection "<audit-dir>/collection.json" --group group-0001 --output "<audit-dir>/evidence-group-0001.json"
mise exec -- sdd skill architect read-policy --collection "<audit-dir>/collection.json" --get signals.coupling.minimum_degree
mise exec -- sdd skill architect show-project-status --collection "<audit-dir>/collection.json"
```

`configure-collection` reads candidate JSON from `--input` or stdin and validates before
writing the audit's `collection-input.json`. Use the path bases above.
The helper rejects absolute paths and parent traversal.
It can update the input only before collection artifacts exist; started collections
retain their configuration. Use this helper for every configuration write.
`collect-metrics` revalidates input and checks resolved project paths, including symlinks.

`read-policy` is the read-only numerical-settings interface for agents. `collect-metrics` prepares the complete catalog, selections, preliminary groups and their
queue before substantive analysis. Its stdout gives the path to `collection.json`
and counts of outputs, candidate groups and gaps. Gap details are in the file. Use `read-evidence` for the precise queries in [measurements](measurements.md).
Run `show-project-status` only after accepting the full report. For focused imports
add `--focused` to `collect-metrics`. For a fresh focused collection add both
`--focused` and `--fresh`. Neither can publish status.

Register resolved commands, cwd, paths, expected outputs and limits in
`collection-plan.md` before assigning checks. Execute only the exact assigned set.

The CLI starts the verified Git executable from the project's mise configuration and runs the Gradle Wrapper from the project root.
The runtime policy bounds each process. Focused imports read the supplied reports.

On filesystem errors, report the first failing path. Probe with the same interpreter
and launch method, then use the host's normal permission mechanism if necessary.
Preserve sandbox and ACLs. On timeout, the collector stops the process tree. Report command text is never executed implicitly.

## Continuation state commands

The orchestrator runs this helper directly; it does not dispatch state maintenance
to a worker. These commands are the exclusive agent interface to saved `state.json`:
read through `read`, prepare the changed document, and persist through `write`.
Use `check` for material consistency. Run from the same environment as the metric commands:

```text
mise exec -- sdd skill architect read-audit-state --report-dir "<audit-dir>"
mise exec -- sdd skill architect check-audit-state --report-dir "<audit-dir>"
mise exec -- sdd skill architect write-audit-state --report-dir "<audit-dir>" --input "<audit-dir>/state-input.json"
```

`write` also accepts the whole JSON document on stdin when `--input` is omitted.
Prepare file inputs inside the private audit directory, preserve exact user constraints,
and use `write` for each update. It validates the schema and internal relationships,
flushes a temporary sibling in the audit directory and atomically replaces
`state.json`; it cleans up the sibling when the operation returns. A failure before
replacement preserves the old file. The orchestrator is the only writer.

`read` validates and returns the saved JSON. `check` additionally verifies linked
material through the [continuation contract](continuation.md#save-continuation-state)
and returns `valid` and `issues`, with a nonzero exit code for issues. `write` applies
these material checks before saving `phase: complete`. Saving unfinished state is
possible while linked evidence is unavailable, so recovery work can be retained.
For a queue-based analysis `check` returns `investigation.examined_groups`,
`distinct_ideas` and either `next_group` or `stop_reason`. Follow
[the queue](candidate-groups.md) and obtain fresh host observations on resumption.
