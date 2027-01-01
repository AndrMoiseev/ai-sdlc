# Explicit plan edit

Only when the user separately requests a plan edit, read the specified plan and
affected entries. Apply only the requested changes, preserving unrelated user
decisions and the plan's organization. If the target is ambiguous, clarify it.
Return the changed paths. This route does not start an audit or publish status.
An audit never reads the plan as a required input or adds findings to it.
