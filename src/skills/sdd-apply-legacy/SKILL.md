---
name: sdd-apply-legacy
description: Start, resume, or accept implementation work on a plan from sdd-spec. Use when the user explicitly chooses sdd-apply-legacy or sdd-spec hands off a plan with permission to execute it. Plan approval alone does not authorize execution. Not for drafting specifications or OpenSpec workflows.
disable-model-invocation: true
---

# SDD Apply Legacy

This execution tool is frozen until removal. Do not add features to
`sdd-apply-legacy`, `sdd legacy apply` or the [legacy contract](references/execution.md).
The freeze does not restrict features in the project plan you execute.
Read [maintenance and test rules](references/maintenance.md) only when
working on this tool itself.

Use this skill only when the user explicitly invokes or selects `sdd-apply-legacy`, or when
an active `sdd-spec` links directly to this `SKILL.md` and passes the user's explicit
instruction to execute the plan. A request to implement a plan alone does not
invoke this skill. Follow-up messages can continue the active workflow.

From the project root run
`MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target codex`.
For Claude Code replace `codex` with `claude`. If the command is unavailable or exits
nonzero, report the diagnostic, suggest `$sdd-setup` and stop before doing any work.
Reuse a successful check in this session while the project, agent, environment,
mise configuration, CLI and installed skills remain unchanged.

Before starting or resuming, verify that the user's execution instruction still
covers this plan. Preserve its text and source. A status request or plan approval
alone grants no execution permission. Reuse applicable permission after checking
for cancellation, replacement or pause. Keep normative SDD documents unchanged.

For both direct invocation and handoff, [check the plan](flows/start.md)
under `sdd/changes/<id>/`. Read `state/state.yaml` and the decision journal.
Resolve every open question before execution. No separate approval or
specification review is required. For an existing execution,
[resume](flows/resume.md) the saved plan.

Before starting or resuming, exclude transient execution files from Git using
the [runtime setup policy](references/runtime-setup.md#transient-execution-files).

Before each fresh worker launch, follow [Herdr profile selection and registration](references/subagents.md).
Resolve the role's fixed profile with the launch settings from the execution's original project root.

## Coordination and progress

Before coordinating workers, read `mise exec -- sdd agent --instructions coordination`.

## Skill development acceptance

Use deterministic tests for task acceptance when changing skills. Run behavioral,
trigger and pressure evals only as separately authorized evaluation work outside
this task flow. There is no automatic final evaluation phase.

## Route

1. Before execution, read [runtime setup](references/runtime-setup.md), [API contract](references/api.md), and the host adapter: [Codex](agents/codex.md), [Claude Code](agents/claude-code.md), or [arbitrary agent](agents/generic.md) when neither host is established.
2. For an existing execution, read [resume](flows/resume.md). For a new execution, read [start](flows/start.md).
3. Execute independent tasks in parallel using isolated task worktrees. Explicit permission to execute the plan covers parallel workers without a separate parallel request. Unavailable isolation blocks execution. Reconcile unsupported execution states with the skill version that created them. Do not rewrite their mode.
4. Read [execute-parallel](flows/execute-parallel.md).
5. Before acting on code-review findings, read [review policy](references/review-policy.md). For a failed independent check after executor completion or proven review violation, read [repair](flows/repair.md). Executor self-checks remain within implementation and do not consume the failure budget. For a normative conflict, use [resume](flows/resume.md). After all tasks are accepted, read [finalize](flows/finalize.md).

Authorization to execute includes local task commits; delivery beyond those commits requires its own instruction.

When refactoring changes module boundaries and their tests, apply the
[test evolution policy](references/review-policy.md#tests-at-changed-module-boundaries).

## Execution and assessment

For ordinary changes and refactoring affecting software, the [executor](agents/executor.md) and
[code lens](references/code-lens.md) explicitly apply `sdd-code-design` within
their existing roles. Pass its entry point and selected workflow through
[role coordination](references/role-coordination.md).

After the executor reports completion, freeze its commit and direct Explorer to
execute the full project test and static-check set under
[role coordination](references/role-coordination.md#explorer-dispatch). Explorer
executes the exact assignment and reports results; the orchestrator selects and
registers the complete set. Only after it passes, launch the required
[review lenses](references/review-policy.md#review-lenses) in parallel, each in its
own fresh context. Reviewers inspect sources and saved evidence without executing
checks. Reuse applicable checks and code verdicts for evidence-only additions as
specified by the review policy; changed candidates require the full set again.
Resolve integration conflicts in task worktrees, then repeat checks and both
review lenses. Manual and behavioral checks are outside this task flow. Complete the plan
from accepted tasks using [finalize](flows/finalize.md).
