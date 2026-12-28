# Project role selection and launch

Before every executor, explorer or reviewer launch read the [execution roles](../../sdd-shared/legacy/apply.md#execution-roles) and the [Herdr session contract](../../sdd-shared/references/subagents.md). The execution's `resolve-agent` operation resolves the role at `basis.project_root`:

```json
{"directory":"<change-root>/execution","kind":"reviewer"}
```

Supply observed `parent_model` and `parent_effort` if needed for inheritance. From the same original project, open `result.launch.profile` with `sdd agent open-session --profile NAME --cwd DIR`. Pass the same observed parent values to both commands when the profile inherits them. Use the task worktree for task work. Save the returned address as `context_id`, verify the launch and register the waiting worker with `host: herdr`, the resolver result as `agent_selection`, observed capabilities and the launch trace. Only then send the generated packet path and the role instructions as one string. On resume inspect the saved address before continuing a surviving worker.

Each reviewer receives a fresh session and one lens ID (`verification` or `code`) after the complete checks pass. Repair may continue the surviving executor. A successor gets a new address after reconciliation. Preserve [role coordination](role-coordination.md), candidate checks and source snapshots when settings or profiles change.
