# Role profiles and Herdr sessions

Open a fresh session for each independent worker. Run the commands below through `mise exec -- sdd` from the original project in the orchestrator's Herdr terminal. SDD opens the configured profile. A failed launch blocks the dependent assignment.

## Fixed role profiles

SDD CLI binds each role to a launch profile. Changing a shared profile affects all its roles.
Only `sdd-setup` writes these settings. For each profile the first explicit entry
in `subagents.profiles` wins, in this order.

1. The current user's `~/.sdd/settings.json` applies across projects.
2. The orchestrator's project supplies `.sdd/settings.json`.
3. SDD CLI supplies the built-in profile.

Choose the whole entry. The [settings schema](../schemas/settings.schema.json)
allows `cli: codex` with `model` and `effort`, or another CLI with optional literal
`args`. A null Codex model calls for the observed parent model. A null effort
uses observed parent effort for the same model, or the model's own default.
A missing file or invalid settings format contributes no profiles. Reading never
writes a file. Use `sdd-setup` to review any invalid level.

| Role | Profile |
| --- | --- |
| `sdd-architect.architect` | `sdd-architect` |
| `sdd-spec.explorer` | `sdd-explorer` |
| `sdd-spec.reviewer` | `sdd-spec-reviewer` |
| `sdd-spec.judge` | `sdd-judge` |
| `sdd-apply.executor` | `sdd-executor` |
| `sdd-apply.reviewer` | `sdd-reviewer` |
| `sdd-apply.judge` | `sdd-judge` |

The `sdd-architect` skill uses the architect role for audits. In `sdd-spec`, the agent in the user's session writes the specification and records decisions and progress through SDD CLI.
The two `sdd-spec` review lenses use separate sessions of the same reviewer role.
The judge has a separate profile and session.

For `sdd-apply-legacy`, use the [legacy role bindings and resolver](../legacy/apply.md#execution-roles).
The same profile precedence and session rules apply.

For `sdd-apply`, follow the [assignment lifecycle](#sdd-apply-assignments) below.
Its commands resolve the profile, launch the worker and record delivery.
Use the separate `sdd agent` commands in the following sections only for
workflows that manage their own dispatch.

## sdd-apply assignments

1. From the original project, use `mise exec -- sdd skill apply assign --change ID`.
   Include the task, role, instructions, scope and required result. The CLI
   resolves the profile in the original project and launches the worker in the
   prepared task worktree. Check that the worker can use the CLI there.
2. Give the executor sole write access to that task. Use a fresh read-only
   reviewer for each lens (`quality` and `requirements`) on the same candidate.
   Use a separate judge to assess findings. Only reviewers take a lens.
3. Each worker submits its own `assignment` through the supplied
   `mise exec -- sdd skill apply report --change ID` command in its worktree.
   Check the recorded report and candidate before relying on the result.
4. Use `observe` with the original `assignment` to check the terminal and report.
   If launch or delivery was interrupted, reconcile the recorded worker,
   terminal, report and actual changes before retrying. A delivery receipt
   alone says nothing about completion. Use `close` with an explicit reason
   and confirm the previous writer and its checks have stopped before handoff.

## Resolve the profile

Resolve the role before opening a session and keep the complete result. Check `definition.source` (`user`, `project` or `default`) and `definition.sha256`. The built-in profile has a null path.

```sh
mise exec -- sdd skill shared resolve-agent --role sdd-spec.reviewer
mise exec -- sdd agent open-session --profile sdd-spec-reviewer --role sdd-spec.reviewer --review R-1 --lens consistency
```

For specification preparation only, start the process as its author and use
`--role` with the role you resolved. Replace `R-1` with the ID from `review start`.
Both reviewers and the judge need `--review`. Only reviewers need `--lens`.
Explorers take neither. For other workflows omit these flags even when they
share a profile with `sdd-spec`.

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

Serialize deliveries to an address. Record the assignment ID and pending delivery before sending it. A send can confirm delivery with `reason: sent` and `ended: false`. Check the assigned output to establish completion. If startup is blocked, inspect the screen. After an interrupted send or a timeout, inspect the terminal and the expected artifacts and wait for the same turn. Resend only after reconciling delivery. A partial open returns the worker name and any known address. Inspect the named terminal with `hc get` before retrying. A wait reports terminal activity. Inspect and read return terminal text, which can include a prompt or truncated output. For workflows using files, specify a fresh result path in the assignment and verify its contents and identity before acceptance.

For `sdd-spec`, the CLI records the launch and the assignment before sending it.
It adds the assignment ID and the `report` command to the message. Include
the required report fields in the worker instructions. Retrieve the original
report with `mise exec -- sdd skill spec read --change ID --assignment A-1`,
using the returned ID. Only `result.assignment.report` confirms the result.
To supplement it, pass `--previous A-1` on a new `send-assignment`. Keep
significant findings and source references in the change documents. Close
the workers from the author session before finishing the process.

Use a fresh session for every required clean context. Reuse an address only for an authorized continuation of that worker. Inspect the original address on resume and confirm closure before handing writing to a successor. A missing address or interrupted close requires reconciliation under the [coordination contract](coordination.md).
