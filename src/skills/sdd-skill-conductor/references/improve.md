# Mode 2: IMPROVE

## Step 1: Diagnose

Read the existing SKILL.md completely. Identify the problem class:

| Problem             | Signal                      | Fix                                                      |
| ------------------- | --------------------------- | -------------------------------------------------------- |
| Undertriggering     | skill doesn't load          | add keywords, trigger phrases, file types to description |
| Overtriggering      | loads for unrelated queries | add negative triggers, be more specific                  |
| Skips body          | follows description only    | remove process/workflow from description                 |
| Inconsistent output | varies across sessions      | add explicit templates, reduce freedom, add scripts      |
| Too slow            | large context               | move detail to references/, cut body to <500 lines       |

## Improvement mindset

1. **Generalize from feedback.** You're iterating on a few examples, but the skill will be used on thousands of prompts. Don't overfit — avoid fiddly patches or oppressive MUSTs for one test case. Try different metaphors or patterns instead
2. **Keep the prompt lean.** Read transcripts, not just outputs. If the skill makes the model waste time on unproductive steps, remove those instructions and see what happens
3. **Explain the why.** LLMs have good theory of mind. Instead of ALWAYS/NEVER in caps, explain the reasoning — it's more powerful and robust. If you're writing rigid rules, reframe as explanations
4. **Look for repeated work.** If all test runs independently write the same helper script, bundle it in `scripts/`. Saves every future invocation from reinventing the wheel
5. Apply the [authoring principles](sop-practices.md) to the observed failure.
   For procedural skills, check branches and exceptions using the SOP guidance.

## Step 2: Eval Iteration Loop

For authorized agent runs, follow [CREATE Step 6](create.md#step-6-test-cases--eval-loop)
with a focus on the broken behavior. Micro-test each candidate wording before it enters the loop, and re-run the pressure scenarios if the skill enforces a rule → `references/pressure-testing.md`.

1. Run the failing case with current skill → document failure
2. Apply fix using the [writing rules from CREATE Step 5](create.md#step-5-write-skillmd)
3. Run eval again → grade with `agents/grader.md`
4. Launch viewer: `mise exec -- uv run --locked --script <skill-root>/eval-viewer/generate_review.py <workspace>`
   - **Headless/Cowork:** use `--static <output.html>` instead of live server
5. Review, provide feedback, iterate

## Step 3: Gated Self-Update Loop

Drive iteration off failing BinEval questions, not taste — and accept edits only against evidence the editor never saw. Full rules: `references/bineval-method.md` § Gated self-update loop.

1. **Freeze the split once per session:** `mise exec -- uv run --locked --script <skill-root>/scripts/split_evals.py <skill-root>/evals/evals.json --holdout 0.4 --write <workspace>/split.json` — deterministic, stratified by the optional per-eval `category`. Never re-split after seeing results
2. Run ALL evals on the current version and grade (see [Mode 3 Stage 3](validate.md#stage-3-bineval-scoring) and [BinEval](bineval-method.md)) → collect `failing[]`
3. Analyze failures on TRAIN cases only: spawn `agents/analyzer.md` with train transcripts + gradings to produce generalized, deduped lessons. Held-out grading stays unopened until the gate
4. Apply **at most 3 atomic edits** (add/delete/replace one rule, paragraph, or table row; one edit = one lesson, labeled). No wholesale rewrites — small diffs keep cause and effect attributable at the gate
5. Re-run ALL evals. **Gate — accept iff:** (a) no held-out assertion flips pass→fail vs the parent (a flip counts only once it reproduces in 2 consecutive runs — single runs are noisy); (b) train pass-rate strictly improves; (c) no NEW failing critical question. Held-out improvement is welcome but not required — with 5–8 held-out cases, demanding it measures luck
6. Record per-assertion transitions (improved / regressed / persistent-fail / stable-success) → `transitions` block in benchmark.json
7. Terminate when train `failing[]` (or its critical subset) is empty, or after 3 iterations. Keep the best ACCEPTED version by held-out pass-rate, then train pass-rate

## Step 3b: Blind Comparison (optional, for major changes)

When you have two meaningfully different versions:

1. Run both versions on the same evals
2. Spawn `agents/comparator.md` — answers the SAME binary questions for outputs A and B without knowing which skill produced which
3. Comparator reports per-dimension yes-rate for each version; winner = higher overall yes-rate, tiebreak = critical-dimension yes-rate
4. Spawn `agents/analyzer.md` — unblinds results, analyzes WHY the winner won
5. Apply insights to improve the losing version

This prevents bias. The comparator judges output quality, not skill design.
