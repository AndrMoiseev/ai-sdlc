# Role profiles and Herdr sessions

In `sdd-architect`, `sdd-spec` and `sdd-apply`, every independent worker starts a fresh Codex CLI in a child terminal of the orchestrator's Herdr terminal. Run the commands below through `mise exec -- sdd` from the original project. Check `hc --version`, `codex --version` and the caller's `HC_TERMINAL_ID` before dispatch. A failed launch blocks the dependent assignment.

## Select the profile

Resolve the role before opening a session. Keep the complete resolver result. The resolver reads `.sdd/settings.json` at the project root, including the `subagents.roles` mapping. For an unmapped role it uses the profile name from the SDD role preset. The selected named TOML definition must exist in the project's `.codex/agents/` or in `$CODEX_HOME/agents/` (default `~/.codex/agents/`). The project definition wins. Missing or ambiguous profiles require correction through `sdd-setup`. See the [role mappings](../templates/settings.example.json).

```sh
mise exec -- sdd skill shared resolve-agent --role sdd-spec.reviewer
mise exec -- sdd agent open-session --profile sdd-spec-reviewer
```

Use the actual `result.launch.profile` for the second command. Pass `--cwd DIR` to open the worker in the assigned task worktree. By default it uses the caller's directory. Profile lookup still uses the orchestrator's project. Keep the launch's `selection` and `definition` aligned with the resolver evidence. Close an unused worker and reconcile if either changed before dispatch.

SDD takes only `model` and `model_reasoning_effort` from the selected definition. The profile's launch mode is fixed to `approve-for-me` on Herdr. Task instructions and writable outputs come from the calling workflow. An instruction to read only is a task constraint under this mode. When a profile inherits its model, supply the observed `--parent-model ID` to both commands. Supply `--parent-effort LEVEL` when observed for the same model. Explicit profile values take precedence. With an explicit different model and no effort, Codex uses its own effort setting.

## Dispatch and recovery

```sh
mise exec -- sdd agent send-assignment --timeout 30s "$address" 'Read the task in docs/review.md and return the requested findings.'
mise exec -- sdd agent wait-session --timeout 30s "$address"
mise exec -- sdd agent inspect-session "$address"
mise exec -- sdd agent read-session-result "$address"
mise exec -- sdd agent interrupt-session "$address"
mise exec -- sdd agent close-session "$address"
```

Save `result.terminal_address`, `worker_id`, actual arguments, requested profile and definition hash in the workflow's existing launch evidence before sending work. Use the address in the same Herdr core. An assignment is one literal text argument. Include the role, authority, instructions and required result, or refer to a worker-readable assignment file by its absolute path. The workflow owns its request, any result file and their validation. Record unobserved effective model/effort as null.

On a new terminal, `send-assignment` waits for readiness if Herdr has not reported a status. If startup is blocked, inspect the screen before dispatch. Serialize deliveries to an address. Record the assignment ID and pending delivery before sending it. After an interrupted send or a timeout, inspect the terminal and the expected artifacts and wait for the same turn. Resend only after reconciling delivery. A partial open returns the worker name and any known address. Inspect the named terminal with `hc get` before retrying. A wait reports terminal activity. Inspect and read return terminal text, which can include a prompt or truncated output. For a complete report, specify a fresh result path in the assignment and verify its contents and identity before acceptance.

Use a fresh session for every required clean context. Reuse an address only for an authorized continuation of that worker. Inspect the original address on resume and confirm closure before handing writing to a successor. A missing address or interrupted close requires reconciliation under the [coordination contract](coordination.md).
