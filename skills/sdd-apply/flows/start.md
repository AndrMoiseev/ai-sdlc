# Start an execution

Read [start API](../references/api-start.md) and the installed operation help.

1. Select the work in `sdd/changes/` or `sdd/refactoring/`. When discovering
   plans, include `TASK-` headings in `sdd/changes/<id>/spec.md` even without
   `tasks.md`. Resolve ambiguity with the user. If `execution/state.json`
   exists, [resume](resume.md) instead of initializing.
2. Check **both** state paths below the selected work root for direct calls
   and handoffs alike. The location of the plan does not select the operation.

   | State files found | Route |
   |---|---|
   | Only `state.yaml` | Use `sdd-spec`. Verify the [shared approval contract](../../sdd-shared/references/document-format-review.md#опциональное-ревью-и-разрешение-на-реализацию). Use `validate` to inspect readiness and `initialize` to start |
   | Only `state/state.yaml` | Use `sdd-spec2` under `sdd/changes/`. Read [handoff](../../sdd-spec2/references/handoff.md). Use `spec2 check` at the plan stage and `initialize-from-spec2` |
   | Both or neither | Report both paths and what was found. Stop before creating execution state or launching workers |

3. Verify the user's actual instruction to execute **this** plan and record
   `instruction: {text, source}`. “Согласовываю план” gives no execution
   permission. Check for later cancellation, replacement or pause. Reuse a
   still applicable instruction. If none exists, show readiness and stop.
   For `sdd-spec2`, keep the decision in the specification journal under
   the handoff rules, including on direct invocation. Show the check results,
   review scope and unresolved remarks. Any choice affecting requirements
   belongs in `open_questions`. Resolve **all** questions in `sdd-spec2`
   before executing even one task. No separate approval or specification
   review is required.
4. Check local execution branch, HEAD, Git identity, existing changes, commit
   capability and isolated task worktrees. Preserve unrelated work. Execution
   authorization covers local task commits, parallel workers, checks and code
   review. Missing isolation, incompatible tools and invalid input stop
   admission. Report the concrete blocker and route document issues to the
   authoring skill. Keep the original documents in place.
5. Run the selected initialization with `isolation: true`. Read the saved
   state and show the dashboard link using [progress](../references/progress.md).
   Continue through [parallel execution](execute-parallel.md) with the ordinary
   baseline, independent checks, reviews and acceptance for each task.
