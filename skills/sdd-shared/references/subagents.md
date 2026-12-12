# Role profiles and Herdr sessions

In `sdd-architect`, `sdd-spec` and `sdd-apply`, open a fresh session for each independent worker. Run the commands below through `mise exec -- sdd` from the original project in the orchestrator's Herdr terminal. SDD opens the configured profile. A failed launch blocks the dependent assignment.

## Fixed role profiles

SDD CLI binds each role to a launch profile. Projects configure the profiles through `sdd-setup`. A change to `sdd-explorer` affects both explorer roles.

If `.sdd/settings.json` is missing or its format is invalid, SDD uses the default CLI (`codex`) for every profile and reads its named Codex definition as usual. Reading leaves the file untouched. For an invalid file, `sdd-setup` offers to configure the profiles again.

| Role | Profile |
| --- | --- |
| `sdd-spec.architect` | `sdd-architect` |
| `sdd-spec.explorer`, `sdd-apply.explorer` | `sdd-explorer` |
| `sdd-spec.reviewer` | `sdd-spec-reviewer` |
| `sdd-spec.editor` | `sdd-editor` |
| `sdd-apply.executor` | `sdd-executor` |
| `sdd-apply.reviewer` | `sdd-reviewer` |

## Resolve the profile

Resolve the role before opening a session and keep the complete result. Use `sdd-setup` to correct a missing or ambiguous profile.

```sh
mise exec -- sdd skill shared resolve-agent --role sdd-spec.reviewer
mise exec -- sdd agent open-session --profile sdd-spec-reviewer
```

Use the actual `result.launch.profile` for the second command. Pass `--cwd DIR` to open the worker in the assigned task worktree. By default it uses the caller's directory. Profile lookup still uses the orchestrator's project. Keep the launch's `selection` and `definition` aligned with the resolver evidence. Close an unused worker and reconcile if either changed before dispatch.

When the parent model is observable, pass `--parent-model ID` to both commands. Include `--parent-effort LEVEL` if observed. SDD applies these values when the profile calls for inheritance. The calling workflow assigns the task and its writable outputs.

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

Serialize deliveries to an address. Record the assignment ID and pending delivery before sending it. A send can confirm delivery with `reason: sent` and `ended: false`. Check the assigned output to establish completion. If startup is blocked, inspect the screen. After an interrupted send or a timeout, inspect the terminal and the expected artifacts and wait for the same turn. Resend only after reconciling delivery. A partial open returns the worker name and any known address. Inspect the named terminal with `hc get` before retrying. A wait reports terminal activity. Inspect and read return terminal text, which can include a prompt or truncated output. For a complete report, specify a fresh result path in the assignment and verify its contents and identity before acceptance.

Use a fresh session for every required clean context. Reuse an address only for an authorized continuation of that worker. Inspect the original address on resume and confirm closure before handing writing to a successor. A missing address or interrupted close requires reconciliation under the [coordination contract](coordination.md).
