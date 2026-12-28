# Codex adapter

Users invoke `$sdd-apply-legacy` or select the skill in Codex. `allow_implicit_invocation: false` in `agents/openai.yaml` disables automatic selection. An authorized handoff from `sdd-spec` uses the direct link to `SKILL.md`.

Apply [role coordination](../references/role-coordination.md).

For every worker follow [Herdr profile selection and registration](../references/subagents.md). Save the actual address, open the worker in its assigned worktree, register it before delivery and send the generated packet path. Confirm access to the specified resources and record host evidence when resuming or replacing a worker.
