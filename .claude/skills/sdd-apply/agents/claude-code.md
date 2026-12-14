# Claude Code adapter

Users invoke `/sdd-apply` in Claude Code. `disable-model-invocation: true` in `SKILL.md` disables automatic invocation. For an authorized handoff from `sdd-spec` or `sdd-spec2`, read the linked `SKILL.md` directly without using the Skill tool.

Apply [role coordination](../references/role-coordination.md).

For every worker follow [Herdr profile selection and registration](../references/subagents.md). Save the actual address, open the worker in its assigned worktree, register it before delivery and send the generated packet path. Confirm access to the specified resources and record host evidence when resuming or replacing a worker.
