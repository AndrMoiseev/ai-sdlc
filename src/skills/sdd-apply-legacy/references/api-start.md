# Start API

Read the [common API contract](api.md) and installed operation help. Run the
selected operation from the original project root. See [start](../flows/start.md)
for the admission rules.

## Common inputs

Use `instruction: {text, source}` for the actual execution request and its
message or saved source. The CLI checks presence. The orchestrator checks
that the words authorize implementation, that the scope still matches and
that no later cancellation, replacement or pause applies. Set `isolation: true`
only after verifying task worktrees. The CLI requires a clean working tree,
named branch, unchanged admission HEAD, Git identity and no index conflicts.

Initialization stores `basis.instruction`, the admission HEAD and parsed tasks
in the execution basis, creates the run and renders its dashboard. Existing
state requires [resume](../flows/resume.md). Unsupported states from older versions are
rejected without rewriting them. Read the original documents at `HEAD` of
`basis.project_root` using the role packet's `sources`. The main branch advances
during execution. Uncommitted edits and task worktree HEADs are outside the
document inputs.

## sdd-spec

Inspect `mise exec -- sdd skill spec check --change <id> --stage plan`,
including `open_questions`. To inspect readiness without writing execution
state, use `mise exec -- sdd legacy apply validate --request <file>` with
`change` and `instruction`. Initialization repeats the check. Keep all
original documents, the journal and state tracked in Git. To initialize,
save this JSON outside the project, replacing the example text and source
with the user's actual decision.

```json
{
  "change": "export",
  "instruction": {
    "text": "Приступай к реализации экспорта.",
    "source": "sdd/changes/export/state/journal.jsonl#J-7"
  },
  "isolation": true
}
```

Run `mise exec -- sdd legacy apply initialize --request <file>`.
The work kind is `change`. An omitted `change` permits discovery, including
a compact plan inside `spec.md`. Resolve ambiguous matches explicitly.
A nonempty `open_questions` blocks the entire launch. Return to the authoring
skill to resolve questions and update dependent documents before retrying.
Preserve any applicable execution instruction.

The basis keeps `document_paths` from the checked layout, including optional
`context.md`. A role receives those paths, `spec_review` and `spec_checks`.
Its task includes the original ID, title, dependencies, full `covers` references
and verification descriptions. Prepare [runnable checks](api-checks.md#check-registry)
before starting each task. An execution retains its admitted plan.

## Inspect progress

For read/progress operations use installed help. `read`, `list-available-tasks`,
`render-dashboard`, `recover-lock`, `serve-dashboard` and `stop-dashboard` accept
`directory`. `serve-dashboard` also accepts `port`, default 0. Follow
[progress](progress.md) for dashboard lifecycle.
