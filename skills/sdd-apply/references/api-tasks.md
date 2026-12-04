# Task transitions

Use the [common event envelope](api.md) and `mise exec -- sdd skill apply help --event <type>`
for the current operation's fields. The selected execution flow owns ordering;
help owns payload names. Load [checks and evidence](api-checks.md) before check
or candidate work and [review policy](review-policy.md) before acting on findings.

Role registration attests an actual launch; role_result only ends that role's
work. Review_start reserves a round before review; review_result returns the
separate test_integrity assessment. Acceptance requires valid worktree execution
evidence and a passed `verification_result` on that basis, passing worktree review,
an intact recorded transfer and a confirmed integration commit.

`candidate` commits the stopped executor's owned changes locally before checks
and review. A candidate commit is an unaccepted result. Execution uses
task worktrees. After transfer, `candidate` freezes the recorded integration tree
and advances the task to `committing`. `commit` confirms that integration commit
and `accept` records task acceptance. These gates validate the unchanged worktree
evidence and transfer integrity; they do not execute checks or request another
criterion conclusion or lens reviews. Keep evidence bound to its original commit.
Use [candidate identity](api-checks.md#candidate-identity) for the commit transition and its scope.

For an approved refactoring check replacement, use the staged registry contract
in [checks and evidence](api-checks.md#approved-refactoring-revisions).
Acceptance confirms applicability atomically; resume returns the last confirmed
revision and unfinished transition separately. Preserve both during repair or
resume. A pending transition keeps its original authorization and budgets.

Load additional contracts at their transition: [repair](../flows/repair.md) for
failed checks or proven violations, [worktree recovery](worktree-recovery.md) for
a stale/conflicted worktree, [resume](../flows/resume.md) for lost roles, normative
conflicts, plan revision or authorization changes, and [finalize](../flows/finalize.md)
after all tasks are accepted. Preserve lifetime budgets across all transitions.

Task states: pending, running, verifying, reviewing, integrating, repairing,
committing, blocked, accepted. Run states: active, blocked, completed.

Explorer registration adds `assignment` to `role_register`; its ID equals the
role ID. Scope, basis and full check set are validated before execution. Research
accepts task or null scope and finishes with a typed `role_result.result` containing
`kind: research`, nonempty `answer`, and lists `references`, `inspected_scope`,
`limitations`, `assumptions`, `questions`. Preserve the actual host `trace`.
The saved role supplies the assignment identity, scope, basis and launch evidence;
research does not create a second event journal or accept a task.
