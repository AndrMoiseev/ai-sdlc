# Mode 1: CREATE

## Step 1: Capture Intent

Before writing anything, extract 2–3 concrete scenarios.

Ask:

- "What specific task should this skill handle?"
- "What would a user say to trigger it?"
- "What should NOT trigger it?"

Record whether invocation is explicit only or automatic. For explicit-only skills, retain explicit behavior evaluations and skip discovery tests and description optimization; test the invocation policy in the target harness.

Don't move on until you have a clear picture of what the skill does, for whom, and when. This prevents the most common failure: a skill that does _something_ but triggers for the wrong things.

## Step 2: Baseline (TDD RED)

When agent runs are authorized, establish the baseline before writing the skill.

1. Take one scenario from Step 1
2. Run it in a clean session without the skill
3. Document what went wrong — what the agent guessed, what it missed

If the agent already handles it perfectly, the skill is unnecessary. This sounds obvious, but it's the most skipped step and the most valuable one.

## Step 3: Architecture

Choose a primary pattern from `references/patterns.md` (can combine):

| Pattern                 | Use when                                 |
| ----------------------- | ---------------------------------------- |
| Sequential workflow     | clear step-by-step process               |
| Iterative refinement    | output improves with cycles              |
| Context-aware selection | same goal, different tools by context    |
| Domain intelligence     | specialized knowledge beyond tool access |
| Multi-MCP coordination  | workflow spans multiple services         |

Choose degrees of freedom — this determines how much control vs. flexibility the skill gives the agent:

| Freedom             | When                                        | Example                 |
| ------------------- | ------------------------------------------- | ----------------------- |
| Low (scripts)       | fragile, error-prone, must be exact         | PDF rotation, API calls |
| Medium (pseudocode) | preferred pattern exists, some variation ok | data processing         |
| High (text)         | multiple valid approaches, judgment needed  | design decisions        |

**Freedom test:** ask "if the agent makes a mistake here, what is the consequence?" High consequence → low freedom (an exact script it must not modify). Low consequence → high freedom (prose, let it judge). Calibrate per step, not per skill — one skill can hold both.

Apply the [authoring principles](sop-practices.md) from the entry point.
Use the [quick reference](resources.md) for categories, file purposes, budgets
and description examples.

## Step 4: Scaffold

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/init_skill.py <skill-name> --path <output-dir> [--resources scripts,references,assets]
```

Or create manually:

```
skill-name/
├── SKILL.md          # required — the brain
├── scripts/          # deterministic operations (executed, not loaded)
├── references/       # detailed docs (loaded on demand)
└── assets/           # templates, images for output (never loaded)
```

## Step 5: Write SKILL.md

### Frontmatter

```yaml
---
name: kebab-case-name
description: >
  [What it does]. Use when [4-5 phrasing variations users actually say] — even
  if they don't explicitly say "[canonical term]". Do NOT use for [negatives].
---
```

The description is the single most important line — it decides whether the skill triggers at all. The full formula, the pushy clause and worked GOOD/BAD examples live in `references/sop-practices.md` Principle #2. Read it before writing one.

- `name`: lowercase, digits, hyphens only. No consecutive hyphens. Matches folder name. Max 64 chars
- `description`: max 1024 chars. No angle brackets. No process/workflow steps
- **Don't put workflow in the description** — tested: when the description lists process steps, the agent follows it and skips the body entirely

### Body structure

```markdown
# Skill Name

## Overview

What this enables. 1-2 sentences. Core principle.

## [Main sections]

Step-by-step with numbered sequences.
Concrete templates over prose.
Imperative voice throughout.

## Common Mistakes

What goes wrong + how to fix.

## Troubleshooting (if applicable)

Error: [message] → Cause: [why] → Fix: [how]
```

### Writing rules

- **One term per concept.** Pick "template" and stick with it — not template/boilerplate/scaffold (Principle 8)
- **SKILL.md = map, not prose.** Body is a table-of-contents pointing to references; detail lives there (Principle 3)
- **No secrets/env in SKILL.md.** No keys, passwords, tokens, env values, or user-absolute paths (`/home/<user>`, `/Users/<user>`) — reference them, never inline (Principle 9a)
- **Progressive disclosure.** SKILL.md = brain (<500 lines). References = details. One level deep
- **Token budget.** Frequently loaded: <200 words. Standard: <500 lines. Heavy: move to references/
- **User documentation.** When creating or updating a skill README, follow [readme-guidelines.md](readme-guidelines.md). Keep CHANGELOG and generated runtime state out of the skill package.
- **Scripts:** bundle when same code rewritten repeatedly, or operation is fragile. Must return descriptive stdout/stderr on failure
- **Python subprocesses:** pass an argument list with explicit `shell=False` so arguments stay data. Use Python APIs for cwd, environment and redirection. When a workflow requires a shell, register its interpreter and trusted script explicitly in the argument list; never automatically wrap command strings with `sh -c`. Review interpreter code as executable input.
- **Imperative voice.** Use "Extract the data", not "you should extract" or capitalized "MUST/NEVER" — explanation > rule (see `references/sop-practices.md` Principle 5, TWI)

## Step 5b: Write the README

For a new skill, write a user-facing `README.md` using [readme-guidelines.md](readme-guidelines.md). When improving a skill, update its README if the purpose, ecosystem role, or prompt-selected flows change. Apply the same guide to direct README requests.

## Step 6: Test Cases & Eval Loop

Run the following phases within the [permissions for agent runs](../SKILL.md#permissions-and-verification).

Before the full loop, micro-test the wording of anything you just wrote (5+ fresh-context reps, always with a no-guidance control) → `references/pressure-testing.md`. For a discipline skill — one that makes the agent follow a rule it's tempted to break — a pressure scenario from that file is mandatory, not optional.

### 6a. Pre-flight (before spawning anything)

- [ ] `evals/evals.json` exists with 3–5 prompts (see `references/schemas.md`)
- [ ] Workspace dir created: `<skill-name>-workspace/iteration-1/`
- [ ] Each eval has a descriptive name (not just `eval-0`) and `eval_metadata.json`
- [ ] Native subagents or the selected CLI can execute a clean run; see `references/runtime-setup.md`
- [ ] Each run has a separate fixture workspace and the baseline cannot discover the skill under test
- [ ] Fixture dependency inventory matches the tested flows; required resources pass the runtime-setup preflight inside each isolated workspace, including dependency skills
- [ ] `uv` and `eval-viewer/generate_review.py` are reachable from current working dir

If any item fails — fix before proceeding. A missing workspace dir mid-run loses outputs.

### 6b. Run loop (do all in one turn)

| What | Key move | Why |
|---|---|---|
| Spawn with-skill runs | One subagent per eval, skill active, save outputs to `iteration-N/<eval-name>/with_skill/` | Parallel = same wall time as one run |
| Spawn baseline runs in the same turn | Same prompt, no skill (or old version snapshot for IMPROVE), save to `without_skill/` or `old_skill/` | If you wait, baselines drift in time and aren't comparable |
| Draft assertions while runs execute | Pull verifiable statements from eval prompts | Don't waste the 5–15 min of subagent time |
| Capture timing on completion | Save measured duration and reported tokens to `timing.json`; use `null` for unavailable metrics | Missing telemetry is not zero usage |

### 6c. Post-run checklist

- [ ] All `timing.json` files written (one per run)
- [ ] Each run has a `grading.json` with fields `text`, `passed`, `evidence` (not `name`/`met`)
- [ ] `benchmark.json` aggregated: `mise exec -- uv run --locked --script <skill-root>/scripts/aggregate_benchmark.py <workspace>/iteration-N --skill-name <name>`
- [ ] Analyst pass done — see `agents/analyzer.md` for what to look for (non-discriminating assertions, high-variance evals, time/token tradeoffs)
- [ ] Eval viewer launched: `mise exec -- uv run --locked --script <skill-root>/eval-viewer/generate_review.py <workspace> --skill-name <name> --benchmark <path>`
  - In headless mode: `--static <output.html>` and send file to user
  - For iteration 2+: add `--previous-workspace <previous-iteration-path>`
- [ ] User saw the viewer **before** I started editing the skill

The last bullet is the trap. If you skip user review and "improve" based on your own reading of outputs, you optimize against your taste, not the user's.

## Step 7: Verify & Refactor

1. Does explicit invocation load the skill? If automatic invocation is enabled, does it trigger for the right queries?
2. Does the agent follow body instructions (not just description)?
3. Does the output meet use case requirements?
4. If automatic invocation is enabled, does it stay inactive on unrelated queries?

If any fail → iterate. Find how the agent rationalizes around the skill, plug loopholes, re-verify.
