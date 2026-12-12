# Project and module indicators

The full collector saves `metrics/architecture-indicators.json` alongside the
keyed [measurements](measurements.md). Check `collection.json.architecture_indicators`,
complete input outcomes, history window and JVM mapping before publication.
The project includes unowned packages. Each declared module covers its entire
subtree, even when isolated. Parent and child counts overlap.

- Count distinct directed file edges inside, entering and leaving the scope.
  Count files in cycles of the whole file graph, including cycles across boundaries.
- Show each module's inter-package cohesion, distinguishing an undefined ratio
  from zero.
- Count supported live file pairs inside the scope and across its boundary
  using the same history window, changeset limit and pair thresholds as analysis.

## Publication

After accepting the full `report.md`, assign `show-project-status --collection
"<audit-dir>/collection.json"` through [registered checks](orchestration.md#register-checks-in-the-collection-plan).
Verify `status.json`, its rendered `status.md` and
`status-indicators.md` in the personal `status_dir` returned by `audit-paths`. The JSON records scope, tools, parameters and the audit
link. The summary may link to the report. Never link back from the project report. See the
[indicator guide](../assets/status-indicators.md) and [template](../assets/status.template.md).
Never publish for a focused, interrupted or blocked audit.
