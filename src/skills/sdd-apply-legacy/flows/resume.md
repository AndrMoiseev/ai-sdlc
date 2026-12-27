# Resume execution

Use installed `sdd legacy apply help --event <type>` for the selected recovery operation's exact payload.

Before continuing any work, read the full manifest (`read` with `view: "full"`).
Use `read-object` for referenced fields. Compare `basis.instruction`, its
source, the admitted plan and the latest user restrictions. A saved run or
approval alone grants no permission. Preserve progress on pause, cancellation,
missing authorization or a scope conflict. Reuse applicable permission after
an interruption without asking again.

Verify `state/state.yaml` and the journal against the saved instruction and the
unchanged plan. Check unresolved questions and later decisions. No separate
approval, new initialization, document copies or plan replacement is needed.
Stop if `state/state.yaml` is missing or the root also contains `state.yaml`.

1. Inspect actual host role liveness. Preserve logs, partial changes and external-operation intents. Call `resume` with `host_trace` and `live_contexts`. Include `resolutions` only for concretely resolved blockers, each with `reason`, applicable `task_id` and `evidence`. Resolve each lost role separately using its `role_id` and reconciled successor. The CLI reconciles basis, branch, execution HEAD and lost roles. A recorded active role is not proof that its process survived.
2. Inspect drift, worktrees, index, HEAD and pending effect results through supported operations. After a pre-existing defect is fixed on the execution branch, use [worktree recovery](../references/worktree-recovery.md) for unfinished tasks still based on the old revision. Reuse an identical event after a lost response; let its journal establish whether the effect happened. Do not replay transfer or commit under a new ID merely because the response was missing.
3. For a lost executor, preserve files and hand the successor completed work, remaining AC, findings, decisions and rejected approaches. Register a fresh successor and resolve the lost-role blocker through supported API operations. Resume the saved task phase and active budget reservation; retain prior evidence only where still applicable.
4. Preserve the admitted plan scope when working documents change. For a substantive conflict, submit `spec_conflict` with `reproduction`, `criteria` and `contract`, plus affected tasks. Present it to the user with the completed task IDs. Keep the original documents intact. Return the conflict to `sdd-spec` and stop. The execution can only resume the unchanged plan.
5. Verify task-worktree isolation. Preserve files and evidence if the stored state cannot be verified.
6. Regenerate derived views using [progress](../references/progress.md) and show current blockers, budget use, next supported action and dashboard. Read [execute-parallel](execute-parallel.md). When a necessary reconciliation operation is missing, return a partial result with the exact limitation.

## Source reconciliation

For a lost task/run explorer, retain its assignment, launch trace, evidence and
batch deadline. Register the same-kind successor with a fresh context and a new
assignment at the current basis. In the lost-role resolution list every unfinished
predecessor check in `abandon_procedures`. Resume records those attempts as
`abandoned`; the successor begins a new procedure rather than completing the old
one. The replacement shares the existing deadline and lifetime repair counters.
A missing research answer stays unfinished. The role's `DONE` result never supplies
a verification conclusion.

Resume and new task worktree creation require a clean main source tree; execution artifacts remain separately managed. Preserve dirty changes and ask for the user's commit or discard decision. A clean unexpected HEAD produces `execution_head_changed`. Inspect the changes and their compatibility with the saved execution instruction, task scope and dependencies. When compatible, reconcile autonomously with that reason, the exact observed `head`, inspection `evidence`, and `compatible: true`; report the reconciliation without requesting renewed approval. A substantive conflict with user intent needs the user's decision. The resolution advances only `execution_head`; it preserves admitted tasks and document records. Known apply commits advance the execution source automatically. Worktree refresh requires the main HEAD to have already been reconciled. In-flight task worktree edits remain preserved.
