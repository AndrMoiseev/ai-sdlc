# Mode 4: REVIEW

Quick quality gate for third-party skills.

## Checklist (pass/fail)

```
[ ] SKILL.md exists, exact case
[ ] Valid YAML frontmatter (name + description)
[ ] name: kebab-case, matches folder, ≤64 chars
[ ] description: ≤1024 chars, no angle brackets
[ ] description describes intended use (automatic skills also have triggers)
[ ] description has NO workflow/process steps
[ ] README, when present, meets references/readme-guidelines.md (manual review)
[ ] SKILL.md < 500 lines
[ ] References max 1 level deep
[ ] Scripts tested and executable
[ ] Package runtime checks completed (references/package-runtime.md)
[ ] No hardcoded paths/tokens/secrets
```

When agent runs are authorized, use [VALIDATE Stage 2](validate.md#stage-2-discovery-trigger-testing) for automatic skills or explicit behavior evaluations for explicit-only skills. Report score + checklist and identify skipped checks.

The deterministic subset of this checklist is emitted as binary BinEval question records by `scripts/eval_skill.py --json` (e.g. `DET-STRUCT-SKILLMD-EXISTS`, `DET-DISCOVERY-DESC-PRESENT`, `DET-ROBUST-NO-SECRETS`) — the sole emitter of those records.

The checklist exists because these are the failure modes that actually happen in practice — especially process-in-description, which causes the agent to skip the body entirely.
