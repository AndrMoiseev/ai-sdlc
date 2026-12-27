# Describe the current modules

Work with the user in the conversation. The deliverable is the verified
`modules.yaml` at the project root. Keep the checkout read-only through step 4.
Document the responsibilities, contracts and dependencies the team intends
to govern the current system. Code shows what happens today. It can also
violate that intent. Keep future designs out of the declaration.

1. **Inspect the current application.** Identify the stack and application root.
   If several applications are possible, ask which one to describe. Run commands
   from the selected root and use its `modules.yaml`. The CLI command selects
   the stack. Never write a `stack` field. Obtain the installed CLI's
   shared rules and stack conventions before proposing any boundaries.

   - **Java or Kotlin/JVM on Gradle.** Read `mise exec -- sdd modules java --instructions`
     for Java or `mise exec -- sdd modules kotlin --instructions` for Kotlin/JVM.
     Inspect Gradle settings, production source sets, JVM packages, the candidate
     base package, entry points and wiring. Both linters check all classes in
     the selected `main` source sets, including mixed Java and Kotlin builds.
     Keep the application's chosen stack for all module commands. If a mixed
     project's stack is unclear, ask the user which one to use.
   - **Go.** Read `mise exec -- sdd modules go --instructions`. Select one
     directory containing `go.mod`. Inspect the module path, production imports,
     `internal` directories and every `package main`. Check whether
     the default top-level `internal` matches the layout. Confirm how each module
     assembles its implementation. Only its exact root package has implicit
     assembly rights within its subtree. An explicit `compositionRoot` replaces
     those rights. Respect native visibility and discuss any additional export
     restrictions. Avoid adding API or wiring packages just to fit the model.
   - **Python.** Read `mise exec -- sdd modules python --instructions`. Trace
     actual import names to one `sourceRoot` and the optional `basePackage`.
     Confirm both with the user, including defaults. Map only packages as
     modules. Identify startup files directly in the base directory and any
     explicit assembly files or packages. Check re-exports in `__init__.py`.
     Neither Python naming conventions nor `__all__` establish SDD permissions.
     Discuss which external imports to control, including standard library
     modules, and which paths to exclude relative to `sourceRoot`. Tests are
     included by default. Explain that excluded files can still be imported
     and that their outgoing imports are invisible to the check.

   For every stack inspect representative implementations and callers, decisions,
   boundary tests and any existing declaration.
2. **Propose boundaries and ask what they mean.** Show a candidate tree with concrete
   source paths. For each claim, state the hypothesis and ask a question the user can
   answer, correct or reject. For example, “Both checkout and refunds import
   `pricing.api.Quote`. Does pricing own the pricing rules? Does its current
   contract allow both callers to use this API?” Review ownership before questions about
   contracts.

   - **Write `purpose` in the team's language.** Say what outcome the module
     exists to provide or which decision it owns. For a technical module,
     name the capability its callers rely on. For a parent, explain what
     unites its children. Leave inventories of classes, endpoints, operations
     and submodules in the code. Check whether the description still holds
     after replacing the implementation and helps place a new change.
   - **Clarify plausible overlaps.** When a reader might assign a nearby
     responsibility to this module, state the exclusion in `purpose` and
     identify its owner if known. If ownership is unclear, present a concrete
     case before drafting the claim. For example, “The returns module picks
     a bank for each refund. If we change how we choose a bank, where should
     we change that rule?” Confirm the responsibility and any proposed
     `purpose` or `flavor` with the user.
   - **Keep discrepancies separate.** When the user confirms the boundary
     but the implementation appears to cross it, propose an optional
     `questions` entry on the affected module. Each string names the observed
     behavior and asks how it fits the agreed responsibility. For example,
     if the payments module owns bank selection, the purpose of returns could be
     “Decides whether a return qualifies for a refund and how much to refund.
     The payments module chooses the bank.” Its question could be “Why does
     the returns module choose a bank before requesting a refund?” Omit `questions`
     when there is no such issue. A question grants no permission.

   Ask which modules are shared, where implementations are wired,
   which modules expose all their own code (omit `exports`), none (`exports: []`)
   or selected paths (`exports: [api]`), and who can use each export. For Python,
   distinguish a single file from a package subtree and the root initializer
   (`exports: ["."]`). Ask about inheritance only for nested `regular`
   and `service` modules. For `shared`, explain the automatic permissions from
   the CLI reference and confirm the direction of dependencies between shared
   siblings. Build layout and package nesting are clues.
   An observed import might be a boundary violation. Ask whether the dependency is permitted.
3. **Resolve the hypotheses in conversation.** Track the exact claims the user has
   confirmed, rejected or left open. A reply about one module settles only the
   claims it addresses. Remove rejected hypotheses. After a correction, revisit
   affected descendants, exports and permissions. Ask about the remaining points
   in small batches. Silence, a request to hurry, existing YAML and source evidence
   cannot confirm a claim. An unresolved point blocks writing until the user
   settles it or explicitly excludes it and accepts the effect of that omission.
   The user can approve recording a discrepancy for later investigation while
   confirming the intended boundary now. An unsettled boundary still needs
   an answer. Recheck existing questions and agree on any removal.
4. **Review the complete declaration.** Show the exact proposed YAML in chat,
   including retained entries, and identify any removals from an existing file.
   Keep unrecognized fields and their values unless the user agrees to remove
   or correct them. Use the CLI reference to check the tree and permissions. Explain how the
   defaults affect this application and which packages remain uncovered. Ask
   the user to confirm the whole displayed version.
   One explicit confirmation may cover all clearly presented claims. If the user
   confirms only part or requests edits, update the proposal and ask again.
5. **Save the approved version.** Only after all included hypotheses and the final
   text are confirmed, write exactly that text to the root file. If the existing
   file changed during review, reconcile the differences with the user first.
   Read the result back before running the check.
6. **Verify the declared boundaries against the selected code.** After each
   write run the full check for the selected stack from the application root.
   Keep the same scope on retries. A model-only check cannot complete mapping.

   | Stack | Command | Required check | Counts in `statistics` |
   | --- | --- | --- | --- |
   | Java | `mise exec -- sdd modules java lint --format json` | `jvm-dependencies` | `classes`, `uncoveredClasses`, `dependencies` |
   | Kotlin/JVM | `mise exec -- sdd modules kotlin lint --format json` | `jvm-dependencies` | `classes`, `uncoveredClasses`, `dependencies` |
   | Go | `mise exec -- sdd modules go lint --format json` | `go-imports` | `packages`, `uncoveredPackages`, `dependencies` |
   | Python | `mise exec -- sdd modules python lint --format json` | `python-imports` | `files`, `uncoveredFiles`, `excludedFiles`, `dependencies` |

   For a Gradle build containing several applications, repeat `--gradle-project :path`
   for every part of the selected application. For Go report the selected
   `go.mod` and current build configuration. Go excludes test files.
   For Python report the source root, base package and exclusions. Full lint
   needs uv and a system Python (3.10 or newer) that parses the project's syntax.
   Do not run the application or install its dependencies to resolve imports.
   Report `warnings` separately, including the paths of fields the CLI ignored.
   Identify each `DYNAMIC_IMPORT` by file and line. Its unknown target contributes
   no dependency and the warning alone does not fail the check.
   Check with the user whether a misspelling changed the effective rules.

   - On exit 0, require the matching `check`, `status: passed` and empty
     `diagnostics`. Give the file path, scope and counts from the table.
   - On exit 1, show the reported rule and locations. For a boundary violation,
     identify the source and target and ask whether the declaration accurately
     describes the boundary in force today. If it misstates the team's intent,
     repeat steps 3–6 with the corrected proposal.
     Never broaden permissions or exclude code simply to clear a diagnostic.
     If the code violates a confirmed rule, report the outstanding
     violation and its locations. Preserve the confirmed declaration, leave the
     code untouched and report that the check failed.
   - On exit 2, a failed launch or a missing report, report the specific blocker.
     Retry the full check once its prerequisite is resolved. Until then, describe
     the declaration as saved with verification incomplete.
