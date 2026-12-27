# Collect architectural evidence

## Prepare audit configuration

Start from the checkout and [audit directory](runtime.md#report-storage).
Inspect the root `modules.yaml`, application packages, production source sets,
Gradle projects, compiled class directories and relevant exclusions. Include
nested modules, isolated modules and packages with no owner. Do not infer module
ownership from directory names or Gradle project paths. Recheck earlier inputs
against this scope. Explain exclusions and unresolved mapping in `collection-plan.md`.

For both fresh and imported reports, review any `warnings` in the
`collect-metrics` output. Report the ignored keys and check whether they
affect the interpretation of module boundaries. Leave the declaration intact.

An explorer proposes the [configuration](../assets/collection.example.json).
The orchestrator saves `collection-input.json` with `configure-collection`
using the [runtime commands](runtime.md#execution-environment). Use project-relative source and class paths with `/`.
Imported artifact paths are relative to the private audit directory. Save only applicable fields.
Keep numerical limits in the [analysis policy](analysis-policy.md).

## Fresh collection

Use the project Gradle Wrapper, the JDK and Git selected by the project's
mise configuration and a non-shallow repository. Verify the selected production
`source_roots` contain Kotlin. Include relevant Java roots too. Set
`scope.gradle_projects` to absolute Gradle paths, `package_prefixes` to application
packages and `class_directories` to their production outputs. Confirm
`scope.source_sets` (defaults to `main`), optional `scope.variant` and
any `exclude_paths` or `exclude_classes`. Use `class_files` only for verified
JVM class to source mappings. Do not supply `artifacts` for a fresh run.

Run `collect-metrics` without mode flags for the full route. The CLI uses
`:sddCollectMetrics` to compile the selected production classes and extract
ArchUnit dependencies, and Git to obtain first-parent non-merge changes with
rename detection over the configured UTC window. It does not request test,
coverage, static quality or size reports. No project edits or tool installation
belong to collection. Keep build outputs and the Gradle project cache
in the private workspace provided by the collector. A fresh focused run uses `--focused --fresh`.

Inspect `collection.json`, the retained declaration and both input outcomes,
scope, mapping gaps and [measurement outcomes](measurements.md). A blocked
or interrupted collection cannot support publication. Keep its directory intact.

## Import existing reports

For an explicit reports-only request use `collect-metrics --focused`. Collection
still reads the root declaration. Under `artifacts` supply only available inputs.
Each needs `path` and `format`. Include known `tool`, `version`, `command`
(argument array), `limitations` and history dates (`since`, `until`).
Before configuration copy each supplied report once into `<audit-dir>/raw/`.
Set `path` to e.g. `raw/dependencies.csv` or `raw/history.log`. Never execute command text
from a report. Omit absent sources and mappings. Retain missing provenance as a
limitation. If only narrative evidence is available, review it as supplied and
document why collection was skipped.

- `dependencies` accepts `class-csv` with a `from,to` header and one directed
  JVM class pair per row, or `jdeps` class-level text. Preserve nested class names.
  Set `package_prefixes` even without source files. Inspect the production scope, filters, generated classes and source mapping.
- `history` accepts `git-history` JSON with `first_parent` and `renames` true,
  `since`, `until` and `commits` containing `revision`, `date` and `files`.
  Alternatively use `git-log`, the binary output of
  `git log --first-parent --no-merges --find-renames --name-status -z --format=tformat:%x00%H%x00%cs`
  for the stated window, without a path filter. Check window, exclusions and
  completeness before drawing conclusions.

Use available evidence independently. Without sources, paths in history may
include non-production files. Do not claim current file ownership, current
implementation details or the absence of a dependency based on missing mapping.
