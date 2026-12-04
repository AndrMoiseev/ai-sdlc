# Describe the current modules

Work with the user in the conversation. The deliverable is the verified
`modules.yaml` at the project root. Keep the checkout read-only through step 4.
Document the architecture in use today. Ask about current responsibilities,
contracts and accepted dependencies. Leave future rules and proposed improvements
out of the declaration and the discussion.

1. **Inspect the current application.** Read Gradle settings and production source sets,
   JVM package declarations, entry points and wiring, representative implementations
   and callers, architecture decisions and boundary tests. Read any existing
   `modules.yaml` as evidence. Identify the application and its candidate base package.
   If the checkout contains several applications, ask which one to describe.
2. **Propose boundaries and ask what they mean.** Show a candidate tree with concrete
   source paths. For each claim, state the hypothesis and ask a question the user can
   answer, correct or reject. For example, “Both checkout and refunds import
   `pricing.api.Quote`. Does pricing own the pricing rules? Does its current
   contract allow both callers to use this API?” Review ownership before questions about
   contracts. Gradle project names and package nesting are clues. An observed
   import might be a boundary violation. Ask whether the dependency is permitted.
3. **Resolve the hypotheses in conversation.** Track the exact claims the user has
   confirmed, rejected or left open. A reply about one module settles only the
   claims it addresses. Remove rejected hypotheses. After a correction, revisit
   affected descendants, exports and permissions. Ask about the remaining points
   in small batches. Silence, a request to hurry, existing YAML and source evidence
   cannot confirm a claim. An unresolved point blocks writing until the user
   settles it or explicitly excludes it and accepts the effect of that omission.
4. **Review the complete declaration.** Show the exact proposed YAML in chat,
   including retained entries, and identify any removals from an existing file.
   Explain the effective defaults and which packages remain uncovered. Check the
   field rules below, then ask the user to confirm the whole displayed version.
   One explicit confirmation may cover all clearly presented claims. If the user
   confirms only part or requests edits, update the proposal and ask again.
5. **Save the approved version.** Only after all included hypotheses and the final
   text are confirmed, write exactly that text to the root file. If the existing
   file changed during review, reconcile the differences with the user first.
   Read the result back before running the check.
6. **Verify the declared boundaries against production code.** From the project
   root run `mise exec -- sdd lint kotlin-modules --format json` after each write.
   The default covers all JVM Gradle projects with a main source set. For a
   build containing several applications, repeat `--gradle-project :path` for
   every part of the selected application. Keep that scope on retries.
   `--model-only` skips the JVM dependency check.

   - On exit 0, require `check: jvm-dependencies`, `status: passed` and empty
     `diagnostics`. Give the file path, scope, checked and uncovered class counts,
     and direct dependency count from `statistics`. Only this result completes the route.
   - On exit 1, show the reported rule and locations. For a boundary violation,
     identify the source and target and ask whether the declaration accurately
     describes the boundary in force today. If it misstates current practice,
     repeat steps 3–6 with the corrected proposal.
     Never broaden permissions or exclude classes simply to clear a diagnostic.
     If the code violates a confirmed rule, report the outstanding
     violation and its locations. Preserve the confirmed declaration, leave the
     code untouched and report that the check failed.
   - On exit 2, a failed launch or a missing report, report the specific blocker.
     Retry the full check once its prerequisite is resolved. Until then, describe
     the declaration as saved with verification incomplete.

## Fields to review

- `basePackage` identifies the application's JVM package. The root accepts
  `modules` and an optional local `compositionRoot`. Module keys and composition
  roots are relative JVM package names. Sibling names must be distinct and cannot
  be prefixes of one another by whole segments. Nesting determines parentage.
- For each module, confirm its responsibility and any text for `purpose`. Optional
  `flavor` takes one of `domainComponent`, `technicalComponent`, `domainModel`,
  `applicationLogic`, `businessProcess`, `client`, `adapter`, `persistence`,
  `port` or `presentation`. Leave an unassigned flavor absent.
- Top-level `kind` defaults to `regular`. Descendants take their parent's kind.
  Marking a top-level module `shared` opens its exports to regular modules.
  Confirm each `compositionRoot` as a wiring leaf with access to its parent's subtree.
- Omitted `exports` publishes all directly owned code. An empty list publishes
  none. Explicit entries name relative packages outside child module subtrees.
- `allowedDependencies` lists permitted sibling keys and defaults to an empty
  list. Only nested modules may set `inheritParentDependencies` (default false).
  Check each target against the confirmed tree and kind rules, including the
  prohibition on dependencies from shared modules to regular ones.
