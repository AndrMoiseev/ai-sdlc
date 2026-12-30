# Mode 5: OPTIMIZE

Automated description optimization for skills with automatic invocation enabled. Use the current harness to measure its selection behavior; skip this mode for explicit-only skills. The same train/held-out principle gates body edits — see [Mode 2 Step 3](improve.md#step-3-gated-self-update-loop).

## How it works

1. Create an eval set: 20 queries (10 should-trigger, 10 should-not)

#### Writing good eval queries

Queries must be realistic — concrete, detailed, with file paths, context, abbreviations, typos. Not `"Format this data"` but `"my boss sent Q4 sales final FINAL v2.xlsx, add profit margin % column, revenue is col C costs col D"`.

**Should-trigger (10):** Different phrasings of the same intent — formal, casual, implicit. Include cases where user doesn't name the skill but clearly needs it. Add competing-skill edge cases.

**Should-NOT-trigger (10):** Near-misses that share keywords but need something different. Adjacent domains, ambiguous phrasing. "Write fibonacci" as negative for PDF skill = useless — too easy. Make negatives genuinely tricky.

**Triggering mechanics:** Skill selection depends on the harness and model. Use realistic tasks where consulting the skill would help, and measure actual skill reads in the execution trace.

2. Review queries in the browser: `assets/eval_review.html`
3. Run the optimization loop:

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/run_loop.py \
  --harness auto \
  --eval-set evals/eval_set.json \
  --skill-path <skill-dir> \
  --max-iterations 5 \
  --holdout 0.4 \
  --verbose
```

The loop:

- Splits queries into train (60%) and held-out (40%) to prevent overfitting
- Each iteration: evaluates current description → selected harness proposes improvement → re-evaluates
- Improvement model sees only train results (blinded to held-out)
- Selects the best description by held-out score
- Opens live HTML report automatically

## Supporting scripts

| Script                           | Purpose                                    |
| -------------------------------- | ------------------------------------------ |
| `scripts/run_eval.py`            | Run trigger evaluation on a description    |
| `scripts/improve_description.py` | Selected harness proposes improved description |
| `scripts/generate_report.py`     | HTML visualization of optimization history |
| `scripts/aggregate_benchmark.py` | Statistical aggregation of benchmark runs  |
