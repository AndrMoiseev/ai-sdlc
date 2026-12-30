---
name: sdd-skill-conductor
description: >
  Create, edit, evaluate, and package agent skills. Use when building a new
  skill from scratch, improving an existing skill, fixing a skill that never
  triggers or fires unreliably, running evals to test a skill, benchmarking
  skill performance, optimizing a skill's description, reviewing third-party
  skills for quality, or packaging skills for distribution — even if the user
  doesn't explicitly say "skill" (e.g. "teach Claude to do X", "make the
  agent always follow Y"). Not for using skills or general coding
  tasks.
---

# SDD Skill Conductor

Choose the mode that matches the user's task. Open its instructions and
follow links only when the corresponding step applies. When returning to a
step, reuse the text you still have for the current skill version.

## Runtime requirements (pre-flight)

Start with the [uv preflight](references/runtime-setup.md#check-uv). The only base tool dependency is uv, managed by mise.
Launch Python scripts through `uv` using their bundled dependency metadata and lockfiles. Apply this
rule to this skill's scripts and to script commands you author for other skills.
Before execution, follow [runtime-setup.md](references/runtime-setup.md) for the
exact command and storage requirements. uv installs missing dependencies on run.
If execution fails, report the actual missing tool, network or filesystem access.

Keep caches, environments, evaluation workspaces and generated results outside
projects and skill collections. Before creating a skill, changing a runtime
command or assessing a package for installation or distribution, follow
[package runtime requirements](references/package-runtime.md). Inspect hidden
and ignored files for generated state before handing over a package.

## Permissions and verification

- Follow the project's permissions for edits, behavioral tests and agent
  launches. Where explicit approval is required, a request to edit or check
  a skill alone does not authorize an agent run. This includes baselines,
  wording micro-tests, discovery, evaluation, grading and optimization.
- Run the applicable deterministic checks, including [structural validation](references/validate.md#stage-1-structural-validation).
  Report failures, limitations and skipped checks separately. Claim behavioral
  results only for completed runs.
- For authorized runs, isolate the candidate and control from each other.
  Prefer clean native subagents when the current harness provides the required
  isolation. Otherwise use the matching supported CLI. For other or unknown
  hosts follow the [arbitrary agent path](references/generic.md).
- For explicit-only skills, skip discovery tests and description optimization.
  Test their behavior with explicit invocation when authorized.

## Modes

Choose from the request and available context. Clarify only an unresolved choice.
Read the [authoring principles](references/sop-practices.md) before writing,
improving or reviewing a skill. Apply the procedural guidance there to workflows
with decisions and exceptions.

| Mode | When to use it |
|---|---|
| 1. [CREATE](references/create.md) | Capture intent, design, scaffold, write and test a new skill |
| 2. [IMPROVE](references/improve.md) | Diagnose and fix an existing skill, including unreliable invocation, excess context and inconsistent results |
| 3. [VALIDATE](references/validate.md) | Check structure, test discovery where applicable and score quality with BinEval |
| 4. [REVIEW](references/review.md) | Assess a third-party skill against the quality checklist |
| 5. [OPTIMIZE](references/optimize.md) | Tune automatic invocation using a train and held-out split |
| 6. [PACKAGE](references/package.md) | Validate, bundle and inspect a `.skill` archive |

## Using the references

Resolve paths in code spans and `<skill-root>` from the directory containing
this `SKILL.md`. Resolve Markdown links from the document containing them.
For a direct README request use the [README guidelines](references/readme-guidelines.md).
Consult the [resource index](references/resources.md) to locate a specific
script, template or reference. Open an `agents/*` file only when assigning
that role, and [schemas](references/schemas.md) when reading or writing
the corresponding JSON artifact.

## How to communicate

Adapt the level of detail to the author's experience. Explain material
trade-offs, use concrete examples and give the cause of failures when known.
Write direct instructions in the imperative.
