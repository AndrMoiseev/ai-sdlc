# Progress and derived views

Use the `render-dashboard` operation to regenerate `summary.md`, `technical-debt.md`, `dashboard.html`, and `dashboard-state.js` from execution state. The technical debt journal preserves recommendations from all recorded review rounds with stable finding IDs, task IDs, paths, problems, and proposed fixes. Regenerate it after each review; never hand-edit this derived journal. The initial dashboard exists before task admission. Provide its local link at start and when reporting completion or a blocker.

Open the HTML from disk first. It includes a retained snapshot and polls adjacent generated data without page reload; the visible revision and timestamp distinguish live progress from a saved snapshot. Inspect task states, evidence stages, both budget counters, blockers, commits and log links against state. A stale or inaccessible view is not evidence that the state changed.

Each wave groups tasks with the same set of dependencies. Follow the dependency links to see which tasks must be accepted before the wave can start. Waves can overlap. Membership and numbering come from the approved plan and stay fixed as statuses change.

Use `list-available-tasks` and the admission operations to launch work. Executor capacity, file ownership and resource availability determine which tasks can run together. The dashboard shows file and resource conflicts as reasons for waiting without regrouping tasks. Integration remains sequential.

If the browser cannot load local updates, use the CLI's loopback-only `serve-dashboard` operation. Retain its returned ownership information; stop only this run's server with `stop-dashboard`. Do not open public interfaces or terminate unrelated processes.

Expanded evidence preferences are browser-local and scoped to the page path, change and run. They survive data updates and page reloads; when browser storage is unavailable, evidence stays visible without a disclosure control. These preferences do not change execution state.

If state succeeded but view generation failed, run `render-dashboard` again. Preserve the accepted state and commit: regenerating HTML must not replay implementation or Git operations. Neither a manually edited summary nor dashboard grants acceptance.

Completion summarizes accepted tasks and their original evidence. For refactoring,
report `final.unassessed_criteria` explicitly; task contributions do not prove whole
results. The dashboard has no separate final-check panel.
