# Resolve the analysis policy through `mise exec -- sdd skill architect read-policy`

Before using a threshold, budget, formula parameter or command limit, obtain
the effective policy through `mise exec -- sdd skill architect read-policy`. Use its output in assignments and
decisions. Project policy files remain read-only throughout this workflow; do not infer
effective values by reading defaults, copying a documentation example or merging
project overrides by hand. `collect-metrics` uses the same policy resolver.

Follow [runtime](runtime.md#execution-environment) before executing these commands:

```text
mise exec -- sdd skill architect read-policy --get signals.cycle.minimum_members
mise exec -- sdd skill architect read-policy --collection "<audit-dir>/collection.json" --get investigation.candidate_group_limit
mise exec -- sdd skill architect read-policy --collection "<audit-dir>/collection.json" --get investigation.idea_limit
mise exec -- sdd skill architect read-policy --output "<audit-dir>/resolved-policy.json"
```

Use `--get` with a numeric leaf for a decision that needs one value. Use project
values before collection and `--collection` throughout the saved audit.
For a calculation that consumes a group or the whole policy, supply
`--output` and pass the saved JSON path to the consumer.
Add `--get` to save just the selected group. `--defaults` selects bundled values.

## Files and precedence

| File | Role |
| --- | --- |
| `<skill>/assets/analysis-policy.json` | Complete numerical defaults shipped with the skill |
| `<project-root>/.sdd/architect/analysis-policy.json` | Optional project overrides |
| `<skill>/assets/analysis-policy.schema.json` | One schema for both documents |
| `<audit-dir>/collection.json`, field `analysis_policy` | Complete resolved values used by this audit |

Both input files have the same nested object structure. A project can supply a
full document or only the leaves it changes. The CLI merges objects recursively;
a supplied leaf replaces its default. An absent project file uses defaults. A
present malformed file, unknown key, invalid type, non-finite number or invalid
range fails explicitly. Numeric strings, booleans and null are not numbers here.
Defaults and saved audit values must be complete; project overrides may be partial.

Keep collection scope, source paths and tool/report configuration in the audit's
`collection-input.json`. Numerical policy, including `investigation.candidate_group_limit`,
is read from the separate project file. All audit participants preserve that file.
Changing project policy belongs to a user-initiated `sdd-setup` process.

`measurements` controls history and external affinity. `signals` controls cycles
and supported pairs. `investigation` limits examination and the contribution of
each evidence family to the internal queue. `runtime` bounds command duration
and diagnostics. `idea_limit` stops investigation at the specified number of distinct supported ideas. Ideas have no numerical score.
