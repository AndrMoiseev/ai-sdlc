# Independent Codex explorer

Run the following operations through `mise exec -- sdd` from the parent session's
working directory in the original project. Use absolute paths for the session directory
and request when calling from a subdirectory.
Keep the existing audit request, phase boundaries, check registry and handoff rules.

1. Save `assignments/<id>/request.json`. Set `report` to the audit directory name.
   List the original project instructions, explorer instructions and phase instructions
   as absolute paths. Resolve inputs and primary output destinations. Relative
   output paths are relative to the audit. Include the assignment's own
   `assignments/<id>/result.json`. List only the files or dedicated directories this
   assignment may write. For a read-only session the result is its only output.
2. Choose a new external directory for the session, with an existing parent.
   From the orchestrator's `hc` terminal, run
   `skill architect open-session --session-dir <dir> --request <request.json>`.
   The CLI starts Codex with `--no-daemon` in a background child of that terminal, uses
   the caller's working directory and records its address in `<dir>/session.json`
   as `terminal_address`. Use this address if the user wants to view the terminal.
   In `workspace-write` mode the CLI grants write access to `<dir>/work/` and
   the named audit outputs. In `approve-for-me` mode Codex can write to the project
   and `<dir>/work/` and automatically reviews requests for additional permissions.
   In `danger-full-access` mode Codex runs commands
   without its sandbox, with the filesystem and network access of the Herdr core
   process. Write audit artifacts only to the assigned outputs.
   Publication may name the three tech-debt status files.
   Record the shared capability observations before sending dependent work. In
   read-only mode verify that the worker can return a complete response and the
   orchestrator can save it to the assigned result. Any other required artifact
   needs a worker with write access to its destination.
   A sandbox denial on a registered check is a blocked check. Report its exact command
   and missing permission. Keep the assigned limits when continuing.
3. Save the observed launch in the audit's `launch.json`, including `worker_id`,
   the session directory, selection, actual arguments and the output of `open-session`.
   Record unknown effective model and effort as null. If Codex has not reported its
   status, use `inspect-session` to check its screen for readiness. Register the launch before
   `skill architect send-assignment --session-dir <dir> --request <request.json> --timeout 30s`.
   Choose the waiting interval within the remaining assignment budget.
   The CLI reserves this assignment ID before submitting its request.
4. On timeout or interrupted delivery, use `skill architect inspect-session --session-dir <dir>` for
   the current screen and status, or up to 200 recent rows when the worker is idle.
   Use `skill architect wait-session --session-dir <dir> --timeout 30s`
   to wait again. If the program status stays unset, publish the previous result
   before sending another assignment.
   Compare repeated commands or a quiet terminal with the assignment
   and primary outputs. Handle a visible question within existing authority.
   To interrupt a working turn use `skill architect interrupt-session --session-dir <dir>` and
   inspect the resulting state. Preserve partial work. For a bounded clarification,
   save a new assignment ID and send it to the same ready worker when phase, report,
   kind and granted primary output paths still match. Use a fresh session when
   any of these boundaries change. The result file has a separate path per assignment.
5. Run `skill architect read-session-result --session-dir <dir> --request <request.json>` to publish the
   worker's complete JSON into the audit. In read-only mode the orchestrator saves the
   worker's verbatim JSON response to the candidate path printed by the send operation.
   If the terminal response is incomplete, obtain the missing output before publication.
   The command verifies the saved request, result identity, scope and basis. Run the
   ordinary audit assessment against the required artifacts and the saved launch.
6. To relinquish writes run `skill architect close-session --session-dir <dir>`. Save its confirmed
   closure in the host observation. A timeout, idle screen, missing occupant or
   interrupted close requires reconciliation before another writer takes over.
   Repeat `close-session` to confirm the original terminal has finished. If a check started
   background processes, verify they also stopped writing before handing off outputs.
   On orchestrator restart use the recorded directory and inspect the original worker.
   On partial startup inspect the recorded worker name and terminal address before creating another
   session. A stale `dispatch.lock` contains the controlling process ID. Release it
   only after verifying the owner has ended and inspecting the reserved assignment.
