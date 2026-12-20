# Start an execution

Read [start API](../references/api-start.md) and the installed operation help.

1. Select the change in `sdd/changes/`. Look for task headings in `spec.md`
   or `tasks.md` and the state in `state/state.yaml`. Resolve ambiguous
   matches with the user. If `execution/state.json` exists, [resume](resume.md).
2. Follow the [handoff](../../sdd-spec/references/handoff.md) for direct calls
   and handoffs alike. Stop if `state/state.yaml` is missing or a conflicting
   root `state.yaml` exists. Run `sdd skill spec check --change <id> --stage plan`.
3. Verify the user's actual instruction to execute **this** plan and record
   `instruction: {text, source}`. “Согласовываю план” gives no execution
   permission. Check for later cancellation, replacement or pause. Reuse a
   still applicable instruction. If none exists, show readiness and stop.
   Keep the decision in the specification journal under
   the handoff rules, including on direct invocation. Show the check results,
   review scope and unresolved remarks. Any choice affecting requirements
   belongs in `open_questions`. Resolve **all** questions in `sdd-spec`
   before executing even one task. No separate approval or specification
   review is required.
4. Check local execution branch, HEAD, Git identity, existing changes, commit
   capability and isolated task worktrees. Preserve unrelated work. Execution
   authorization covers local task commits, parallel workers, checks and code
   review. Missing isolation, incompatible tools and invalid input stop
   admission. Report the concrete blocker and route document issues to the
   authoring skill. Keep the original documents in place.
5. Run `initialize` with `isolation: true`. Read the saved
   state and show the dashboard link using [progress](../references/progress.md).
   Continue through [parallel execution](execute-parallel.md) with the ordinary
   baseline, independent checks, reviews and acceptance for each task.
