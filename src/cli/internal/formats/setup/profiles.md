# Launch profiles

SDD CLI binds each role to a launch profile. Changing a shared profile affects all its roles.
Only `sdd-setup` writes these settings. For each profile the first explicit entry
in `subagents.profiles` wins, in this order.

1. The current user's `~/.sdd/settings.json` applies across projects.
2. The orchestrator's project supplies `.sdd/settings.json`.
3. SDD CLI supplies the built-in profile.

Choose the whole entry. The settings schema (`mise exec -- sdd skill setup --instructions schema`)
allows `cli: codex` with `model` and `effort`, or another CLI with optional literal
`args`. A null Codex model calls for the observed parent model. A null effort
uses observed parent effort for the same model, or the model's own default.
A missing file or invalid settings format contributes no profiles. Reading never
writes a file. Use `sdd-setup` to review any invalid level.

| Role | Profile |
| --- | --- |
| `sdd-architect.architect` | `sdd-architect` |
| `sdd-spec.architect` | `sdd-architect` |
| `sdd-spec.explorer` | `sdd-explorer` |
| `sdd-spec.reviewer` | `sdd-spec-reviewer` |
| `sdd-spec.judge` | `sdd-judge` |
| `sdd-apply.brief-author` | `sdd-executor` |
| `sdd-apply.executor` | `sdd-executor` |
| `sdd-apply.reviewer` | `sdd-reviewer` |
| `sdd-apply.judge` | `sdd-judge` |
| `sdd-apply-legacy.executor` | `sdd-executor` |
| `sdd-apply-legacy.reviewer` | `sdd-reviewer` |
| `sdd-apply-legacy.explorer` | `sdd-explorer` |

Use `mise exec -- sdd skill setup --instructions example` for an example.
Inspect the effective values before changing a profile through sdd-setup.
