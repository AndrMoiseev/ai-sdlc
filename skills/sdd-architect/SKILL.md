---
name: sdd-architect
description: Use when explicitly invoked for a Kotlin/JVM project on Gradle. The default task is mapping current modules in modules.yaml. Architecture audits, quality assessments, refactoring recommendations and tech debt plan edits require an explicit user request. Do NOT use for implementing refactorings.
disable-model-invocation: true
---

# SDD Architect

Before starting, follow the [shared SDD preflight](../sdd-shared/references/runtime-setup.md#базовые-проверки). If the reference is missing, report it, suggest `$sdd-setup` and stop.

Run only after an explicit `$sdd-architect`, `/sdd-architect`, or user selection
of this skill. Follow-up messages continue the selected workflow without another invocation.

## Choose the workflow

| User request | Workflow |
| --- | --- |
| Bare `$sdd-architect` or `/sdd-architect`, skill selection without task text, or a request to map current modules | **Default to [module declaration](references/module-declaration.md)**, even when the root `modules.yaml` already exists. |
| Edit only the tech debt plan | Apply the [requested plan changes](references/tech-debt-plan.md#apply-user-changes-and-resume-safely) directly, without an audit. |
| Conduct an architecture audit | Run the [full audit](references/workflow.md) unless the user specifies a narrower task. |
| Analyze supplied reports, compare proposals, review a diff or reassess a completed change | Follow only the [requested focused route](references/continuation.md#explicit-focused-routes). |
| Resume an audit | [Continue the requested audit](references/continuation.md#resume-after-interruption) in its existing directory. |

For module declaration, agree on the current boundaries with the user. Write
`modules.yaml` only after the user confirms the complete YAML. The declaration
is complete when the full `sdd lint kotlin-modules` check passes against the
application's JVM classes. End this workflow by reporting the result or blocker.
Do not collect audit metrics or write to `memory/tech-debt/` during module declaration.

## Audits by explicit request

Start or resume an audit only when the user explicitly requests it. A general
request for refactoring ideas, an existing report or a successful module check
does not authorize an audit. If the requested scope is unclear, clarify it
before starting audit work.

Deliver source-grounded refactoring directions within the resolved report budget for human-involved
development through `sdd-spec`, a short investigation
queue, and the important rejected candidates. Rank ready directions by the configured weighted
sum of **modularity, regression risk reduction and change cost reduction**, using
the [effect and scoring contract](references/decision-output.md#judge-effects-and-readiness).
Preserve uncertainty and distinguish priority points from measured quality.

Use the project's root `modules.yaml` for architectural modules, their responsibilities,
contracts and dependency rules. Collection requires this file and measures every
declared subtree. If it is missing, pause collection and offer the module declaration route. Gradle projects describe build scope.
Describe proposed boundaries through responsibilities and dependency directions.
Detailed package contracts and ArchUnit checks belong to subsequent `sdd-spec`
work; creating or splitting Gradle projects is outside this method.

### Audit configuration, storage and tech debt plan

Before using numerical settings, read [analysis policy](references/analysis-policy.md)
and obtain actual values only through `mise exec -- sdd skill architect read-policy`. The CLI resolves bundled
defaults and `.sdd/architect/analysis-policy.json` with one schema. During an audit,
use its saved collection policy; thresholds, weights and budgets are not prescribed
numerically in these instructions.

Before producing audit materials, establish
`<project-root>/memory/tech-debt/audits/{date-time}/` using the
[report storage contract](references/runtime.md#report-storage). Save the final
report and all intermediate materials there for every audit route, including focused
analysis and reassessment.

For every audit route, the orchestrator saves researched audit configuration in
`<report-dir>/collection-input.json` through
[audit configuration](references/collection.md#prepare-audit-configuration).
Explorer proposes it; `mise exec -- sdd skill architect configure-collection` validates and saves it. All configuration
paths are relative to the project root. Run the CLI from that directory.
Each new audit researches current conditions; earlier configuration is evidence to
recheck, never an inherited authority.

Keep project settings, including `.sdd/` and build configuration, read-only for
every audit participant. Changing project settings belongs to a separate
user-initiated `sdd-setup` process. Audit-time approval does not transfer that
responsibility. Report unsupported setup options as limitations; do not implement
them in this audit or invoke setup automatically.

For full audits and focused audits needing fresh measurements, collect the six reports with
`mise exec -- sdd skill architect collect-metrics` using this audit’s `collection-input.json`.

Read [tech debt plan maintenance](references/tech-debt-plan.md) before selecting
candidates and again before completion. Reuse known diagnoses from the current
plan. Automatically copy only new `ready` and `needs_check` cards into
`memory/tech-debt/plan/tasks/{task-name}/task.md` and update `plan/plan.md`.
Keep all `ready` tasks before all `needs_check` tasks and preserve user assessments
and priorities. Finish with both report and plan links and explicit notification
about `observe` and `rejected` cards.

### Full audit

Start from the current project's checkout and discover its scope and build configuration.
Ask for a project location only when the working context does not identify a
suitable Kotlin/Gradle checkout.

Read the [workflow](references/workflow.md) before starting. Before
dispatch, continuation or handoff, read
[assignments and context](references/orchestration.md) for saved requests/results,
current input basis, fresh contexts and single-writer ownership.
The orchestrator maintains `state.json` through the
[continuation state contract](references/continuation.md#save-continuation-state)
and exclusively through its read/check/write helper. This is the audit's only continuation file.
The orchestrator runs the phases sequentially through report and plan delivery, without
intermediate user approvals for the already requested audit. Existing reports are
inputs to qualify within this cycle; their presence does not select a reports-only route.

| Phase | Assigned work | Completion artifact |
| --- | --- | --- |
| 1. Configuration | Explorer researches scope and proposes configuration; orchestrator saves it | Audit-local `collection-input.json` and `collection-plan.md` |
| 2. Collect | Fresh explorer executes assigned checks; `collect-metrics` calculates measurements, preliminary groups and investigation order | Raw inputs, JSONL measurements/selections, groups with overlaps and a budgeted queue; compact `collection.json` |
| 3. Analysis | Architect refines the computed shortlist; fresh architects diagnose groups and integrate recommendations | Six-section Markdown cards with evidence and open design questions; compact ranking metadata |
| 4. Ranking | Explorer executes assigned `rank-recommendations` against the cards, collection and current sources | Checked card structure, evidence addresses and priority groups |
| 5. Final report | Fresh architect authors the report from diagnoses, cards and ranking | `report.md`, using the resolved recommendation display limit |
| 6. Plan update | Orchestrator adds eligible new tasks and retains current user decisions | Updated `plan/plan.md`, new task cards and final notifications |
| 7. Project status | After every audit phase succeeds, publish the calculated project/module indicators | `memory/tech-debt/status.json`, rendered `status.md` and its companion indicator guide |

Every full audit requires all measurement sources, including configured coverage
from a successful test run. Missing, failed or incomplete required input blocks the
audit: preserve the previous project status and tell the user which prerequisite
to resolve. Do not continue with a reduced full-audit profile. Read the
[quality indicator contract](references/quality-indicators.md) during configuration
and before final publication. Focused routes do not publish project status.

### Read by stage or explicit focus

| Situation | Read at this point | Result |
| --- | --- | --- |
| Read thresholds, weights, formula parameters or budgets | [Analysis policy](references/analysis-policy.md) | Validated effective values returned by the CLI; project settings remain read-only |
| Research configuration or collect missing measurements | [Collection](references/collection.md), then [runtime](references/runtime.md) before collection | Justified scope, complete measurement catalog and explicit gaps |
| Explicit request to analyze existing reports, including reports without sources | [Focused routes](references/continuation.md#explicit-focused-routes), then [collection import](references/collection.md#import-existing-reports) | Qualified JSONL evidence; source-free results remain hypotheses |
| Calculate or interpret a signal | [Measurements](references/measurements.md) | Deterministic views and keyed signals |
| Collect project/module aggregates or publish the final status | [Quality indicators](references/quality-indicators.md) | scc statistics, D/L/U/Q and diagnostics; JSON as the source of rendered Markdown |
| Prepare or refine the investigation shortlist | [Candidate groups](references/candidate-groups.md) | Computed groups and ordering; source-grounded shortlist adjustments |
| Diagnose candidates and compare directions | [Diagnosis](references/diagnosis.md), including its explicit `sdd-code-design` call | Source-grounded findings and a justified refactoring direction |
| Author cards, prioritize and deliver | [Decision output](references/decision-output.md) | Six-section Markdown cards, tied priority groups and evidence for `sdd-spec` |
| Reuse known tasks, add audit results or apply a user's plan change | [Tech debt plan](references/tech-debt-plan.md) | Persistent tasks, ready-before-needs-check ordering and preserved user decisions |
| Review a diff or verify an implemented recommendation | [Reassessment](references/reassessment.md) | Comparable evidence for the affected code and consumers |
| Request more evidence, resume after interruption or reconcile a changed basis | [Continuation](references/continuation.md) | Bounded follow-up, verified saved work and the next affected phase |

For every architect or explorer, open a Herdr session at the boundary specified in
[assignments and context](references/orchestration.md#choose-the-context-boundary).
Read only the references required by the current phase. The orchestrator uses
the shared `sdd-spec.architect` and `sdd-spec.explorer`
[selection keys](../sdd-shared/references/subagents.md) and their role instructions;
this audit does not invoke the `sdd-spec` planning workflow. Role instructions
define work quality; this workflow defines assignments, documents and transitions.

Assign `mise exec -- sdd skill architect` commands `collect-metrics`, `read-evidence`, `rank-recommendations` and the final `show-project-status` to explorer
through the shared checks contract. The CLI calculates observations; architects establish
responsibilities, mechanisms and effects. The orchestrator launches all roles
and handles requests for further research or checks.

For calculations on already collected evidence, write result tables,
per-file records and intermediate datasets directly to an assigned file under
`<report-dir>`. Pass its path to the next step. Keep successful console output to
paths, counts or a value needed for the current decision. On failure, surface
the diagnostic on stderr and return a nonzero exit code.

Use current source paths, task scope and keyed JSONL evidence throughout the audit,
including continuation and reassessment. The audit has no source-version binding:
do not capture or compare commit IDs, working-tree cleanliness, source fingerprints
or artifact checksums. A later commit containing the report supplies only its
ordinary repository history. Historical commit IDs may address change events.

Before declaring a recommendation ready, apply the six-section card and readiness
contract in [decision output](references/decision-output.md). Readiness means enough
evidence to discuss the direction with a human in `sdd-spec`. It does not require
a finished design or implementation plan and never follows from a metric threshold.

### Boundaries and common mistakes

- End this task with directions and evidence. Start detailed design or implementation only under a separate instruction.
- Preserve required product behavior. Add compatibility work only when explicitly required.
- Select investigation candidates from static dependencies and co-change. Use local
  complexity, coverage and CRAP to describe inspected code in the final report. Cap related investigation signals by
  evidence family; sum only distinct recommendation effects under the scoring contract.
- Keep zero, unknown and not-applicable distinct. Keep source locations and declarations;
  resolve overload signatures from code before publishing a card.
- Request more evidence only when a feasible check can change the decision.
  A stable shared contract, high external affinity or a high Martin distance can be acceptable.

The method and its limits are traced in [provenance](references/provenance.md).
