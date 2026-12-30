---
name: sdd-code-design
description: Apply shared and project heuristics to software design and review. Assess review feedback for reuse and compare project heuristics with shared guidance. Use when the user explicitly invokes sdd-code-design or an active skill explicitly calls it. Do not use for coding or review on task relevance alone.
disable-model-invocation: true
---

# SDD Code Design

Use the project root that supplied this skill, even when reviewing a separate
task worktree. From that root run
`MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target codex`.
For Claude Code replace `codex` with `claude`. If the command is unavailable or exits
nonzero, report the diagnostic, suggest `$sdd-setup` and stop before doing any work.
Reuse a successful check in this session while the project, agent, environment,
mise configuration, CLI and installed skills remain unchanged.

Engineering heuristics for sustainable software, based on Mark Seemann's 2021 book and clearly labelled agent-era amendments.

The shared rules are language-neutral. Project heuristics account for local conditions.

## Practical principles

1. **Successful software endures.** Prefer changes that preserve clear boundaries and keep future change affordable.
2. **Complexity is the enemy, not task size.** Agents can complete changes spanning tens of thousands of lines when architecture, plan, and acceptance criteria are sound. Reject needless coupling, duplication, hidden effects, and unverifiable bulk—not large scope by itself.
3. **Heuristics, not laws.** Understand the purpose of a rule before applying or relaxing it. Project policy overrides generic formatting and workflow conventions.
4. **Verification is part of design.** Types, tests, schemas, architecture checks, observability, and explicit acceptance criteria constrain both human- and agent-written code.
5. **Code is a liability.** Generated volume is not progress. Prefer the smallest coherent design that solves the problem without accumulating debt.

See `references/foundations/` for more on sustainability, readability, and brain-limited design.

## Invocation

Apply this skill when the user explicitly invokes it or an active skill explicitly instructs you to invoke `sdd-code-design` for the current task. Follow the calling skill's requested scope. Task relevance, a catalog entry, or a passing mention of the skill is not an invocation; do not select it implicitly.

For an explicit call from a sibling skill, read `../sdd-code-design/SKILL.md` relative to the calling skill's directory and apply it within the requested scope. Resolve this skill's references relative to its own directory. This file-based call does not require automatic skill selection or the Skill tool.

## How to Use This Skill

1. Identify the requested task, work product, scope and permissions.
2. When designing, implementing or assessing code, check `memory/code-design/heuristics.md` at the **target project's root**. If present, use relevant inline entries or follow only the group links whose situation matches the current decision. If absent, proceed with the bundled guidance.
3. If the caller specifies both the workflow and the work product, go directly
   to that workflow after the checks above. For example, a quality reviewer
   follows [Focused diagnosis](workflows/diagnose-code.md) for implemented code.
   Keep its three required questions and its limits on reference selection.
4. Use the relevant part of [guidelines](guidelines.md) when you need to choose
   a workflow, find a rule by symptom or select an example for C#, Kotlin/JVM
   or Go. Resolve an unclear scope before acting.
5. Apply each heuristic within its stated conditions. If local and shared guidance point to different choices, check whether the project exception applies. Requirements and acceptance criteria govern the decision. Use `references/practices-glossary/` for named practices and cross-references.
6. Use project memory as a read-only source during ordinary work. A focused diagnosis returns findings to its caller.

## Editorial amendments

The guidance in [agent-native](references/agent-native/knowledge.md) comes
from this project. It covers verification integrity, hallucinations, dependency
grounding, executable guardrails and accountable review. Do not attribute it
to Seemann.

## Workflows

| Task | Workflow |
|------|----------|
| Diagnose a proposed design or implemented code within a named scope | [Focused diagnosis](workflows/diagnose-code.md) |
| Assess a review comment, record its agreed lesson, or compare project heuristics with shared guidance | [Maintain project heuristics](workflows/maintain-project-heuristics.md) |
| Review a pull request / piece of code | [review-code](workflows/review-code.md) |
| Design or implement a new or changed feature | [Outside-in](workflows/add-feature-outside-in.md), selecting the work product |
| Design or implement a structural change with preserved behavior | [Refactoring](workflows/refactor-code.md), selecting the work product |
| Investigate and fix a defect | [debug-defect](workflows/debug-defect.md) |
| Threat-model a new endpoint | [threat-model](workflows/threat-model.md) |
| Enforce a stable, mechanically checkable rule and document its verification command | [Operationalize a finding](workflows/operationalize-finding.md) |
