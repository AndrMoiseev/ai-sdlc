# Mode 3: VALIDATE

Run the applicable stages in order. Stage 1 is deterministic. Check
[permissions](../SKILL.md#permissions-and-verification) before agent runs in stages 2 and 3.

## Stage 1: Structural Validation

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/eval_skill.py <skill-folder>
```

Checks: frontmatter, naming, description quality, process leak detection, body size, structure, scripts. Target: 10/10, no warnings.

## Stage 2: Discovery (trigger testing)

Skip this stage for explicit-only skills. Run their behavior scenarios with explicit invocation instead; do not report skipped discovery checks as passed.

Generate 6 test prompts:

- 3 that SHOULD trigger the skill
- 3 that should NOT (similar-sounding but wrong domain)

Run each in clean session. Target: 6/6 correct.

For automated trigger testing at scale, use:

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/run_eval.py --harness auto --eval-set <path> --skill-path <path> --runs-per-query 3
```

## Stage 3: BinEval Scoring

Evaluate with atomic binary yes/no questions across 5 dimensions — each answered 1/0 after a written critique citing evidence. See `references/bineval-method.md` for the method, `references/quality-questions.md` for the question bank, and `agents/bineval.md` for the evaluator that emits `bineval.json`.

The 5 dimensions: **Discovery, Clarity, Structure, Robustness, Completeness**.

Questions for the skill-artifact come from two sources (`question_source: "hybrid"`):

- **Deterministic** — emitted by `scripts/eval_skill.py --json` (the sole emitter), e.g. `DET-STRUCT-SKILLMD-EXISTS`, `DET-DISCOVERY-DESC-PRESENT`. Some are flagged critical.
- **Fixed bank** — the versioned llm questions in `references/quality-questions.md`; the judge answers them, never invents its own. (Generated per-task questions via the two-step meta-prompt belong to output grading in Modes 1–2, `agents/grader.md` — not to artifact scoring.)

The judge only answers the questions. YOU aggregate: per-dimension `dimension_scores` S_d = mean of that dimension's answers; overall S = mean of all answers. Never put the bands or the GATE into a judge prompt — a judge that knows the bar is biased toward it (`references/bineval-method.md`).

**Display bands:** S≥0.90 production-ready · 0.70–0.89 solid · 0.50–0.69 needs-work · <0.50 rewrite.

**GATE** = every critical question (deterministic + critical bank questions) answered 1. The GATE is the pass criterion — not the scalar S.
