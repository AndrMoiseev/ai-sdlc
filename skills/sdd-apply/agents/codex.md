# Codex adapter

Apply [role coordination](../references/role-coordination.md). `agents/openai.yaml` allows routing with `allow_implicit_invocation: true`; execution still requires an explicit user instruction, directly or in a verified sdd-spec handoff. Plan approval alone does not authorize execution.

For every worker follow [Herdr profile selection and registration](../references/subagents.md). Save the actual address, open the worker in its assigned worktree, register it before delivery and send the generated packet path. Confirm access to the specified resources and record host evidence when resuming or replacing a worker.
