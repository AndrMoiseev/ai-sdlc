# Quick Reference

## Skill categories

1. **Document/Asset Creation** — consistent output (docs, designs, code)
2. **Workflow Automation** — multi-step processes with methodology
3. **MCP Enhancement** — workflow guidance on top of tool access
4. **Procedural / Process** — business procedures with decision points and exceptions (handling a request, generating a quote, processing an invoice, onboarding, escalation). For these → read `references/sop-practices.md`

## File purposes

| Directory   | Loaded?              | Purpose                  |
| ----------- | -------------------- | ------------------------ |
| SKILL.md    | on trigger           | brain — instructions     |
| references/ | on demand            | detailed docs, schemas   |
| scripts/    | executed, not loaded | deterministic operations |
| assets/     | never loaded         | templates, images        |

## Progressive disclosure budget

| Level             | When loaded            | Budget     |
| ----------------- | ---------------------- | ---------- |
| Frontmatter       | always (system prompt) | ~100 words |
| SKILL.md body     | on trigger             | <500 lines |
| Bundled resources | on demand              | unlimited  |

## Description formula

`[What it does]` + `Use when [4-5 phrasings users actually say]` + `even if they don't explicitly say "<canonical term>"` + `Do NOT use for [negatives]` — full rules and examples in `references/sop-practices.md` Principle #2.

## Reference Files

| Path                             | What's inside                              |
| -------------------------------- | ------------------------------------------ |
| `agents/grader.md`               | Evidence-based assertion grading           |
| `agents/comparator.md`           | Blind A/B output comparison                |
| `agents/analyzer.md`             | Post-hoc analysis + benchmark notes        |
| `agents/bineval.md`              | BinEval evaluator — emits `bineval.json`   |
| `references/patterns.md`         | 5 architectural patterns + anti-patterns   |
| `references/schemas.md`          | JSON schemas for evals, grading, benchmark |
| `references/bineval-method.md`   | BinEval method: dimensions, scoring, GATE  |
| `references/quality-questions.md`| BinEval question bank (deterministic + bank)|
| `references/pressure-testing.md` | Micro-tests for wording + pressure scenarios for discipline skills |
| `references/sop-practices.md`    | **Canon: 10 authoring principles (universal)** + deep SOP methodology for procedural skills |
| `references/package-runtime.md` | External runtime state and checks before distribution |
| `references/runtime-setup.md`    | Harness selection, isolation, CLI and native runs |
| `eval-viewer/`                   | Interactive HTML viewer for eval results   |
| `assets/eval_review.html`        | Trigger eval set editor                    |
| `scripts/eval_skill.py`          | Structural validation (10-point scoring)   |
| `scripts/init_skill.py`          | Skill scaffolder                           |
| `scripts/harness.py`             | Shared Codex / Claude Code CLI adapter     |
| `scripts/run_task.py`            | Behavior run with trace and timing artifacts |
| `scripts/run_eval.py`            | Trigger evaluation runner                  |
| `scripts/run_loop.py`            | Eval + improve optimization loop           |
| `scripts/improve_description.py` | Harness-aware description improvement      |
| `scripts/aggregate_benchmark.py` | Benchmark statistics aggregator            |
| `scripts/generate_report.py`     | HTML report generator                      |
| `scripts/quick_validate.py`      | Quick validation for packager              |
| `scripts/test_smoke.py`          | Smoke tests for scripts and portable runtime |
| `scripts/package_skill.py`       | Skill → .skill packager                    |
| `scripts/utils.py`               | Shared utilities (parse_skill_md)          |
