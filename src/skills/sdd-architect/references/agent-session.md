# Herdr sessions for audit roles

Before the first dispatch obtain
`mise exec -- sdd agent --instructions coordination sessions`.
Follow the [context and assignment rules](orchestration.md) when reusing these
topics or restoring missing instructions.

For **every launch**, check `hc` and `HC_TERMINAL_ID` in the orchestrator's
Herdr terminal. Run `mise exec -- sdd agent resolve --role ROLE` immediately
before opening the profile for `sdd-architect.architect` or `sdd-spec.explorer`
from the audit's original project. Verify the selected CLI, inherited arguments,
profile source and definition hash against the actual launch.

Save `assignments/<id>/request.json` with the instructions, report, phase, basis, exact outputs and limits. Open the selected profile, record its address and launch evidence in `assignments/<id>/launch.json`, then send one text assignment referencing the absolute request path. Instruct the worker to write its complete result to its assigned `assignments/<id>/result.json`. Preserve read-only task boundaries by assigning result publication to the orchestrator when required.

On timeout, inspect the saved address and the assigned outputs before deciding whether delivery completed. Compare the result's ID, role, report, phase, scope and basis to the saved request. Apply the audit assessment, including the required primary outputs and the worker's actual write state. Record the confirmed terminal stop before transferring write authority. Resume from the audit's saved evidence and terminal address.
