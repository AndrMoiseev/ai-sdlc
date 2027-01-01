# Continue or focus an architecture audit

Use [orchestration](orchestration.md) for assignments, launch records, results and
writer ownership. Continue work from current source paths, task scope and saved
primary materials; do not reconstruct, compare or require an earlier source version.

## Request bounded evidence

An architect requests additional evidence through the orchestrator with:

| Part | Required content |
| --- | --- |
| Question | One unresolved boundary question and its affected group |
| Evidence | Needed observation, source or artifact; what existing records establish |
| Decision | What positive and negative answers change, and what remains unknown |
| Bounds | Relevant owners and consumers, named output and feasible stopping condition |

First inspect retained primary evidence. Assign explorer research for source/report
inspection or checks for exact registered commands. Trace only dependencies that can answer this question. Never open another
investigation outside the selected sequence.
This independent-chain rule applies to explicitly focused work. A missing or failed
mandatory source blocks the full audit: retain intermediate materials and the
previous live status, explain the prerequisite and propose fixing it first.
Missing execution is a gap, not a successful check.

## Save continuation state

The orchestrator owns `<audit-dir>/state.json`. Save it before dispatch, after
recording the actual launch, after assessing a handoff and before context replacement.
Access the saved file exclusively through `mise exec -- sdd skill architect read-audit-state`, `write` and `check`
under the [runtime contract](runtime.md#continuation-state-commands). For an update,
read through the helper, prepare the changed JSON and pass it to `write`.
Direct file reads, editor patches and shell overwrites bypass this contract.
The [schema](../assets/audit-state.schema.json) defines its fields; start with the
[initial example](../assets/audit-state.example.json), replacing its identity,
objective and constraints with the actual request. Keep one continuation file.

| Field | Content and authority |
| --- | --- |
| `schema_version`, `report`, `route`, `phase` | Version 2, report identity matching requests, `full` or `focused`, and the current phase. Use `complete` only after delivery artifacts and the final handoff are verified. |
| `objective`, `constraints` | The sought result and exact conditions; each constraint has `text` and its authoritative `source`. |
| `basis` | Current `source_paths`, `configuration` pointing to this audit's `collection-input.json`, `collection_plan`, primary `artifacts` and decision sources in `decisions`. Configuration and imported inputs are audit-relative. Source paths in configuration are project-relative. Null means a path has not yet been established. |
| `assignments`, `active_assignment` | Recorded assignment IDs and the one pending assignment, or null. Read scope, outputs, limits and result facts from each assignment's primary files. |
| `assignments[].assessment` | Orchestrator's `status`: `pending`, `accepted` or `follow_up`; retain the `reason`. Link a created follow-up through `next_assignment`. A chain must end in an accepted result before completion. |
| `assignments[].host_observation` | `worker_id`, last observed `state` (`unknown`, `running`, `stopped`), UTC `observed_at` and host evidence `source`. Unknown observations stay null/unknown. |
| `investigation` | Use null before analysis or for a focused question without a queue. For a queue begin with `[]`. Append one entry per examined group in order, e.g. `{"group":"group-0001","ideas":["returns"]}`. Use short stable IDs (letters, digits, hyphens and underscores, starting with a letter or digit). Preserve the same ID across groups for the same idea. |
| `remaining`, `blockers` | Unfinished in-scope checks, missing evidence and open decisions. Preserve relevant object keys and their primary-artifact paths in these short descriptions. |
| `next_step` | One `action`, its recorded `assignment` or null, and its `prerequisite` or null. Complete work has null here. |

Follow [the stopping rule](candidate-groups.md#examine-in-order) on every
checkpoint. Groups beyond a stop are outside `remaining`. Record only
finished groups, even when interrupted. Keep supporting facts private.

Artifact paths are absolute or relative to the private audit directory. Source paths name
directories. Primary records are always `assignments/<id>/request.json`,
`launch.json` and `result.json`; the ID supplies their addresses. Use only existing
file paths in `basis.artifacts`, without Markdown anchors or JSONL keys. Keep those
keys in the relevant `remaining` description or the linked finding. Decision and
host sources can identify conversation/tool observations; they are not file-path fields.

Keep full requests, measurements and results in their primary files. An accepted
assessment records a semantic decision by the orchestrator; a worker's `completed`
status alone leaves the assessment pending. For a partial or blocked result, record
the usable portion and remaining question in the reason, then link the new bounded
assignment. Retain prior assessments and their request/result files.

`write` validates the shape and internal references and replaces the file atomically.
It can save unfinished recovery work while primary evidence is missing. Writing
`phase: complete` also requires all material checks to pass. Before dispatch,
phase transition or resumption, run `check`: it also reads primary records, checks
their identities, required paths, assessment evidence and writer observations.
Resolve reported issues before dependent work; preserve blockers and recovery steps
in state meanwhile. A successful check establishes structural consistency only.
The orchestrator still judges meaning, current host state, and permissions.
It can investigate a reported gap without repeating completed independent work.

## Resume after interruption

Resume only on the user's explicit request. A saved `state.json` alone does
not select this route on a new invocation.

1. Resolve [audit paths](runtime.md#report-storage) with the saved ID. Use
   `mise exec -- sdd skill architect read-audit-state` and `check`. Resume from
   `next_group` or proceed to the draft when `stop_reason` is set. Do not
   rebuild or rerank the queue. Open the active request, collection
   plan and primary artifacts needed for the next action. A missing record is a
   gap to resolve; its saved assessment cannot prove the lost evidence. Keep the
   next recovery action and blockers in state. A summary cannot prove an executed check.
   Resolve the saved collection's [analysis policy](analysis-policy.md) through `mise exec -- sdd skill architect read-policy`; project overrides edited later do not replace it during continuation.
2. Ask the host for the recorded worker's state and save the new observation.
   Verify that a previous writer has stopped before transferring an output; the
   saved observation is historical even when `check` passes. If interruption left
   an active request without a launch/worker ID, inspect host launch evidence before
   redispatch; absence of a launch file does not establish that no worker started.
   Unknown writer state blocks a successor.
3. Read the current sources needed for the pending question. Use the saved scope,
   paths, conclusions and limitations directly. Missing artifacts remain gaps.
4. Continue a live worker only within its bounded phase; new phases and
   replacement workers receive fresh contexts with primary references. Assign a
   new request when the task scope, outputs or limits change.
5. Revisit only findings affected by a changed scope, declaration, consumer or
   measurement. Retain any gaps and explain limitations on comparability.
   Finish the report. A full audit requires an accepted publication assignment.
   After verification clear the active assignment, remaining work, blockers and
   next step, and save `phase: complete`. Focused audits skip the status operation.

## Explicit focused routes

Use the same audit directory, state and assignment contracts for the requested
scope. Save the [configuration](collection.md#prepare-audit-configuration) and
record the inputs and any skipped collection step in `collection-plan.md`.
Only run collection if needed. Respect the applicable stages of the [workflow](workflow.md).
Keep conclusions within the evidence and finish with a [short report](decision-output.md).
Use the same selected order and stopping rule when investigating the
collected queue. For a specific comparison, diff or other direct question
without a queue, keep `investigation` null and stay within that question.
Publish only the report. A focused route never publishes project status.

| Request | Work |
| --- | --- |
| Existing reports with sources | [Import](collection.md#import-existing-reports) only the supplied sources of evidence. Check mappings and inspect the relevant responsibility and consumers. |
| Source-free reports | Record the known scope and limitations. Import what is available. Label ownership and extraction ideas as hypotheses and state what would confirm them. |
| Compare proposals | Explain how each option changes ownership and dependency direction. Note the assumptions that distinguish them. Do not assign scores or places. |
| Review a diff | Trace affected responsibilities and consumers across the changed boundaries using [reassessment](reassessment.md). |
| Reassess a change | Compare the earlier structural observation with current declarations, consumers and comparable measurements using [reassessment](reassessment.md). |

For fresh measurements on an explicit focused route, use `--focused --fresh`.
Do not downgrade a blocked full audit. A standalone [plan edit](tech-debt-plan.md)
is separate from all audit routes.
