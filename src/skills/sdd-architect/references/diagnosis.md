# Examine module boundaries

Examine only the current [candidate group](candidate-groups.md) or the explicit focused question. Start from the declared
responsibilities and contracts. Treat `purpose` as the intended responsibility.
Use a relevant entry in `questions` as a lead to verify against the code.
Its presence alone proves neither a violation nor an accepted exception.
Follow a representative
dependency or shared change just far enough to identify the responsibility,
its owner and its consumers. Check whether an apparent cycle crosses a contract
or exposes a private decision. Read selected declarations or diffs only where
needed. Stop when the structural interpretation and its limits are clear.

Consider both questions for this group. Respect the stopping condition throughout.

- **Would a different boundary help?** Look for a rule split across owners,
  consumers reaching into another module's internals, a dependency pointing
  against the intended responsibility, or a package tied to a different owner.
  Consider moving the responsibility, merging closely linked responsibilities
  or clarifying which module owns a shared rule.
- **Could a new module help?** Look for related packages or files within a
  module that change together for a distinct reason and have a recognizable
  set of consumers. Include single-package clusters, subtrees and packages
  outside the declaration. Consider a child or peer module with a named
  responsibility. If an existing module already owns it, consider that option.

Test each interpretation against a plausible explanation for keeping the current
structure. Shared stable contracts, assembly code, coordinated releases, renames
and mechanical edits can produce strong signals. Check what changed together
and why. Lack of a direct class edge alone cannot prove independence.
A signal or an uncovered package alone cannot justify extracting a module.

Save a concise finding with evidence and any competing explanation in the
assignment result. Combine symptoms with the same cause. Omit harmless patterns
and local code improvements from the report. Preserve meaningful uncertainty.
Do not conduct a general code review, redesign APIs, plan migrations or prescribe
Gradle projects. Use [decision output](decision-output.md) for the user-facing text.
