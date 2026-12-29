# Role coordination

Read before launching workers. Resolve [project role selection](subagents.md)
for every new launch. Each task's executor starts fresh. Each review lens uses
a separate fresh reviewer context, independent of every author and other lens,
even when all launches select the same model or profile.
Repair may reuse a surviving executor with its existing selection;
a replacement requires a fresh successor registered through `successor_of`
and reconciled through `resume`.

SDD opens the selected profile through Herdr. Execution events validate launch evidence and create packets.
Record observed context_id, launch_ref, raw launch/tool traces, selection and any
model/effort observations (unknown values are null). These strings do not prove
isolation cryptographically. Report inherited instructions, skills, filesystem
exposure and actual permissions; a read-only request is not a sandbox capability.

Launch in a waiting state with role identity, assigned lens and file boundaries.
After the full project checks pass, launch the required reviewers in parallel.
Register each observed launch with `kind: reviewer` and `lens_id: verification|code`,
reserve its `review_start`, then send the generated packet and lens instructions.
Both reservations belong to one round and the same frozen source/check run. Keep
role IDs active through their last API operation. Collect both results before
repair, extending checks or transfer. One passing lens cannot replace another.
For evidence-only continuation after `more_checks`, reuse the original passing
code verdict and launch only a fresh verification lens under the
[review reuse rule](review-policy.md#review-lenses).

Packets identify task, original REQ/AC/design/instructions, files/interfaces,
checks, commits, blockers and rejected approaches. Send paths
and a bounded summary; exclude author conversation, grading answers and unrelated
task histories. Workers read their contract and task material, not execution algorithms.

For ordinary changes and refactoring affecting software, also send executors and
code reviewers the absolute sibling `sdd-code-design/SKILL.md` path and the absolute
path of their selected workflow:

- Executor, ordinary change: `workflows/add-feature-outside-in.md`, **implementation**.
- Executor, refactoring: `workflows/refactor-code.md`, **implementation**.
- Code reviewer, either work kind: `workflows/diagnose-code.md`, **implemented code**.

For refactoring, include the accepted structural target, original behavior sources,
the task’s acceptance criteria, preserved guarantees and planned test changes.
Resolve the skill and workflow paths through
their [executor](../agents/executor.md) or [code lens](code-lens.md) instructions,
verify the files are readable, and explicitly assign that use in the fresh context.
Reading them in the orchestrator does not apply them in a worker. Missing files
block the dependent assignment; report the dependency gap. Explorer and verification
reviewers use their own contracts without these calls. Existing packets and result
formats remain the authority; no extra role or review round is required.

Use actual fresh-context and messaging capabilities. Busy slots require waiting;
missing capabilities block the dependent launch. Reconcile a lost worker's actual
work before replacement through [resume](../flows/resume.md). Fabricated launch
attestations and test stubs never count as real independent work.

## Explorer dispatch

Executor self-checks are local commands during implementation and repair. They
need no Explorer assignment or repair event and do not consume the failure budget.
The dispatch rules below govern registered Explorer checks.

Before registered baseline, self, independent or integration checks, prepare a checks assignment
with the check IDs in the order returned by `result.checks`, the returned registry revision and current basis.
Request the read-only `read-explorer-basis` operation through `mise exec -- sdd legacy apply read-explorer-basis --request <file>` with `directory`, `kind: checks`, the task ID in `task_id` and the check `stage`.
Use the result unchanged as `assignment.basis`. For research use `kind: research` with the task ID or null for the entire run.
Registration recomputes the basis and rejects stale assignments. Preserve the shared assignment format
from `mise exec -- sdd agent --instructions assignment`.

Launch the resolved `sdd-apply-legacy.explorer` in a waiting state, record the observed
capabilities under `capabilities.observations`, and register its `assignment`.
Use `role_id` as assignment `id`, the original project root as `scope.project`,
change ID as `scope.work`, and the task ID or null as `scope.task`. Pass the
resulting packet and the instructions from `mise exec -- sdd agent --instructions explorer`.
Persist assignments and actual launch evidence through `role_register`, results
through `role_result`, and check evidence through the existing
[checks API](api-checks.md) and [execution store](state-storage.md).

The sdd-apply-legacy context policy keeps Explorer separate from executors and reviewers.
Start its first assignment in a fresh context without their history.
A continued context gets a new role ID and current basis after the prior role
finishes. Reuse it for research or registered checks only within one task, with
the same host, selected profile and launch identity, during task work. Another
task, changed profile or lost context requires a fresh Explorer. Verify the live
context through the host before continuation. Changed inputs require current check
evidence. New assignments and contexts preserve repair/retry budgets and the
[whole-batch deadline](api-checks.md#execution-ownership-and-one-batch-deadline).

After the executor reports completion, stop writers and freeze the candidate.
The orchestrator inventories project instructions, CI and configuration, registers
all required tests and static checks, and supplies their exact IDs and commands.
Explorer reconciles that complete assignment through the check API, which retains
applicable original executions and runs only missing checks. Explorer neither
selects checks nor judges sufficiency, acceptance, repairs or the next workflow
action. Return its machine summary and raw artifact references to the orchestrator.
Manual and behavioral checks are not supported by this task flow.

Only successful complete current execution permits reviewer launch. The verification
lens packet supplies stage, basis, applicable criteria and saved check-run/log/summary
references. It reads needed raw artifacts through `read-object` and submits the
separate `verification_result` within its reserved round, followed by `review_result`.
The code lens receives its own task packet without the verification reviewer's
conclusions. Keep Explorer conversation and all peer-review conclusions out of both
contexts. After a changed candidate, launch fresh reviewers with current packets
for both lenses. Evidence-only additions use a fresh verification lens and the
original passing code review reference.
Transfer requires current passed execution, criterion conclusion and both lens
verdicts. Commit and acceptance retain that worktree evidence without another handoff.
