---
name: sdd-architect
description: Use when explicitly invoked to map current modules in modules.yaml or view the module diagram in Herdr for Python, Go, or Gradle projects using Java or Kotlin/JVM. Architecture audits of dependencies and co-change are available for Kotlin/JVM on Gradle. Do NOT use for implementing refactorings.
disable-model-invocation: true
---

# SDD Architect

From the project root run
`MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target codex`.
For Claude Code replace `codex` with `claude`. If the command is unavailable or exits
nonzero, report the diagnostic, suggest `$sdd-setup` and stop before doing any work.
Reuse a successful check in this session while the project, agent, environment,
mise configuration, CLI and installed skills remain unchanged.

Run only after an explicit `$sdd-architect`, `/sdd-architect`, or user selection
of this skill. Follow-up messages continue the selected workflow without another invocation.

## Choose the workflow

| User request | Workflow |
| --- | --- |
| Show the module diagram, e.g. «покажи диаграмму модулей» or «открой схему модулей» | [View the saved declaration in a separate Herdr tab](references/module-diagram.md). Handle this request on its own, even during mapping or an audit. |
| Bare `$sdd-architect` or `/sdd-architect`, skill selection without task text, or a request to map current modules | **Default to [module declaration](references/module-declaration.md)**, even when the root `modules.yaml` already exists. |
| Edit only the tech debt plan | Apply the [requested plan changes](references/tech-debt-plan.md) directly, without an audit. |
| Conduct an architecture audit | Run the [full audit](references/workflow.md) unless the user specifies a narrower task. |
| Analyze supplied reports, compare proposals, review a diff or reassess a completed change | Follow only the [requested focused route](references/continuation.md#explicit-focused-routes). |
| Resume an audit | [Continue the requested audit](references/continuation.md#resume-after-interruption) in its existing directory. |

For module declaration, agree on the current boundaries with the user. Write
`modules.yaml` only after the user confirms the complete YAML. The declaration
is complete when `mise exec -- sdd modules <stack> lint --format json` passes
against the agreed code scope. Use `python`, `go`, `java` or `kotlin` in the command.
Keep the stack out of the YAML. Report the result or blocker.
Do not collect audit metrics or write to `memory/tech-debt/` during module declaration.

## Audits by explicit request

Start or resume an audit only when the user explicitly requests it. A general
request for refactoring ideas, an existing report or a successful module check
does not authorize an audit. If the requested scope is unclear, clarify it
before starting audit work.

Architecture audits and metric collection require Kotlin/JVM on Gradle. For
Java, Python or Go, explain this limit and offer module mapping or the diagram.
Do not start an audit or collect metrics for those stacks. Java uses Gradle
only for the full module lint check.

Use the root `modules.yaml` for ownership, responsibilities, public contracts and
permitted dependencies. Gradle projects determine build scope. When the declaration
is missing, pause collection and offer module declaration.

Follow the [workflow](references/workflow.md) through the requested scope.
Inspect only dependencies and co-change. Look both for misplaced responsibilities
across existing boundaries and for cohesive responsibilities that could form a
new module, including a child module or an unowned package. Check the meaning of
a signal against declarations, selected sources and consumers when available.

For a metric-driven investigation follow the CLI's [selected groups](references/candidate-groups.md)
one at a time in the saved order. Stop as soon as the distinct idea limit is
reached or the selected groups run out. Never rank the resulting ideas.

Deliver a **short [report](references/decision-output.md)** of potential trouble
spots and broad structural ideas. Keep the investigation queue internal.
Do not score or prioritize ideas, produce detailed designs, start specification
work, implement changes, or create or update debt tasks during an audit.
Leave product files, `modules.yaml`, build configuration and `.sdd/` settings
untouched. Project settings belong to a separate user-initiated `sdd-setup`.

For every audit route, use [audit storage](references/runtime.md#report-storage)
and the [continuation state](references/continuation.md#save-continuation-state).
Keep all work files and status in the user's directory. Only `publish-report`
may add the final `report.md` to the project. It must stand on its own and
contain no references to personal files, even in plain text or examples.
Before the first assignment read [assignments and context](references/orchestration.md).
Use the role keys
`sdd-spec.explorer` and `sdd-architect.architect` with the
[audit session contract](references/agent-session.md).
The orchestrator owns transitions and checks saved results.
Only a successful full audit publishes [project status](references/quality-indicators.md).
