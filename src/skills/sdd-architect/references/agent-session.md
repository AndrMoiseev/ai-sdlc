# Herdr sessions for audit roles

Read `mise exec -- sdd agent --instructions coordination sessions` before dispatch. Use `mise exec -- sdd agent resolve --role ROLE` for both the architect and explorer. Resolve `sdd-architect.architect` or `sdd-spec.explorer` from the audit's original project. Use the context boundaries and output assignments in [orchestration](orchestration.md).

Save `assignments/<id>/request.json` with the instructions, report, phase, basis, exact outputs and limits. Open the selected profile, record its address and launch evidence in `assignments/<id>/launch.json`, then send one text assignment referencing the absolute request path. Instruct the worker to write its complete result to its assigned `assignments/<id>/result.json`. Preserve read-only task boundaries by assigning result publication to the orchestrator when required.

On timeout, inspect the saved address and the assigned outputs before deciding whether delivery completed. Compare the result's ID, role, report, phase, scope and basis to the saved request. Apply the audit assessment, including the required primary outputs and the worker's actual write state. Record the confirmed terminal stop before transferring write authority. Resume from the audit's saved evidence and terminal address.
