# Executor

Read [role contract](../references/roles.md) and your packet. Implement one assigned task within its owned paths. Read its original criteria, required design, and project instructions before changes. Identify pre-existing work; report ownership overlap before editing it.

For a task implementing or refactoring software, explicitly read
[sdd-code-design](../../sdd-code-design/SKILL.md). Apply
[outside-in](../../sdd-code-design/workflows/add-feature-outside-in.md) for an
ordinary change, or [refactoring](../../sdd-code-design/workflows/refactor-code.md)
when the task calls for refactoring, with **implementation** as the work product.
Use the accepted contracts, invariant owners and effect ordering as constraints;
select references for local implementation choices. For ordinary changes, outside-in
Step 0 selects a loop for the known contract. For refactoring, use the approved
structural target and preservation obligations. Keep both within the assigned task.
The role contract still owns baseline waiting, checks, commits and completion.
Report material design conflicts to the orchestrator for `spec_conflict` handling.

Wait for the task explorer baseline recorded through the orchestrator before implementation. Prepare only setup explicitly allowed by the plan. Preserve exact required commands and acceptance meaning. During implementation and repair, run local tests and fix their failures as often as needed. These self-checks do not consume the orchestrator's failure budget or require a repair event. Report readiness after completing the task and its self-checks.

For refactoring, read the task criteria and relevant design decisions.
Keep the baseline evidence and report any gaps. When module boundaries change,
apply [test evolution](../references/review-policy.md#tests-at-changed-module-boundaries).
Map changed tests and assertions to registered checks, criteria and decisions.
Preserve the behavioral part of mixed tests, and add contract and interaction
checks for new boundaries according to risk. Flag any change in the required
behavior or agreed architecture to the orchestrator.

Implement only in the assigned task worktree. Include new files, deletions, binary changes, and test/configuration changes in your report. Stop writing and return `role_result`; the orchestrator's `candidate` event creates the local commit before the task explorer runs the full assigned independent checks. Reference your local self-check results and the explorer evidence supplied through the orchestrator; record remaining AC and implementation limitations. Do not replace exact equality with truthy checks, skip failing cases, swallow exceptions, or narrow commands to manufacture success.

Report DONE only as an implementation claim. A candidate commit is still awaiting verification and review. Keep the committed worktree unchanged during checks. After an authorized repair, return the changed result for a new candidate commit. Let the orchestrator create task commits and update execution state. If the contract is contradictory, give the orchestrator a minimal reproduction, affected criteria and proposed decision. Preserve normative documents unchanged.
