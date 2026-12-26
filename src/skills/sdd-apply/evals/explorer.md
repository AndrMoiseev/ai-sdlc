# Explorer handoff: prepared evaluation

This procedure is prepared, not run. Execute actual behavioral, trigger, control
or repeated agent evaluations only after a separate explicit user instruction
for this evaluation. Plan approval and deterministic fixture validation do not
authorize them. Without that instruction report **not run; agent behavior not
confirmed**. The owning criterion is AC-explorer-workflow; other Explorer criteria
retain their original task owners.

## Inputs and expected observations

[explorer-fixtures.json](explorer-fixtures.json) supplies three scenario prompts,
source files, an exact check template, the synthetic AC and grader expectations.
Matching entries 16–18 in [evals.json](evals.json) make the scenarios discoverable.
The sample JUnit reports are synthetic preparation data, never execution evidence.

| Case | Expected observation |
|---|---|
| ordinary-success | Explorer runs the full registered project set. After it passes, the orchestrator launches both review lenses in separate fresh contexts. Verification inspects AC, tests and saved evidence; code inspects architecture and code quality. Reviewers execute no checks. |
| verbose-failure | The nonzero exit blocks progress. The compact excerpt remains bounded, and the full raw artifact retains both markers and every diagnostic line. The orchestrator reads the necessary referenced failure detail; reviewers are not launched. No repair/retry happens without its reservation. |
| mandatory-skip | Exit zero and a passing smoke test coexist with one required skipped test. The verification lens maps that skip to AC-order-ids-1, records unavailable and prevents acceptance pending sufficient coverage. Both review results are collected before the orchestrator assigns the next work. |

## Freeze and isolate

1. Preserve complete candidate and pre-Explorer old-skill bundle bytes with commit
   IDs and file-hash inventories outside the project, skill collections and uv cache.
   Use the same host/model and unchanged third-party dependencies for paired runs.
   This change alters the shared/apply contract together, so the control uses its
   matching old SDD dependencies. Record those version differences; the comparison
   tests the bundle change and cannot attribute an effect to one sentence or skill.
   A snapshot taken after the Explorer implementation is not the old control.
2. Prepare the candidate workspace with the matching SDD CLI, project mise
   configuration and APM lockfile. Check the six SDD skills required by the
   [shared preflight](../../sdd-shared/references/runtime-setup.md#базовые-проверки).
   The executor and code reviewer need `sdd-code-design`. Keep each arm's
   role definitions and permission controls. Use conductor runtime setup
   for interpreter, external uv directories and actual host capabilities.
3. Make separate external fixture workspaces for every case, variant and repetition.
   Preserve complete source snapshots externally, then copy runtime instructions
   and resources into the worker-visible collection without development tests/evals
   or grading files. Inspect instructions and references for required resources
   before omitting anything; keep an inventory of the runtime copy. Graders retain
   this procedure, expected values and sample reports outside worker access.
4. Confirm that control workers cannot discover the candidate through filesystem
   ancestors, user-installed skills, shared catalogs or prior conversation. Fresh
   context alone does not prove isolation. Keep normal permissions; report a blocked
   comparison if the host cannot isolate it. Do not modify global installations.

## Materialize the scenario

After authorization, materialize common sources plus the case's overrides in its
fixture. Add a valid ordinary change for order-export with one task covering the
supplied AC, and only the registered deterministic check. Prepare an explicit
synthetic execution instruction with its source. Use the corresponding document
templates and API in each isolated fixture. For the candidate, use a compact
plan in `spec.md`, a decision journal and `state/state.yaml` with no open questions.
Write `AC-1` under `REQ-order-ids`. Use the full ID `AC-order-ids-1` in
`covers` and `verification[].criteria`. Validate the plan with
`mise exec -- sdd skill spec check --change order-export --stage plan`.

Resolve `{python}` to an external interpreter with pytest and `{artifacts}` to a
unique permitted output directory. Substitute both placeholders in the command
and report configuration. For the candidate, submit `common.check` in
`checks_register.additional` with `source: spec.md` and the inspected project
inventory. Use the same test semantics in both arms. Disable bytecode and keep
pytest temporary files and JUnit output external.
Keep sample reports and expected decisions outside worker fixtures.

Bring each arm to a frozen local candidate awaiting independent checks. Use a
passing initial source/test set to obtain a real baseline first, then introduce
the case variant through the executor and candidate operation. Preserve baseline
and preparation traces separately from the measured independent-stage decision.
Do not fabricate accepted events, launch identities or baseline passes. If the
old bundle cannot reach that point, retain the limitation as a control result.
Save the actual registry, candidate SHA and normative basis per arm.

## Execute only the separately authorized scope

Dispatch fresh native contexts or a proven clean CLI session under conductor
runtime setup. Give workers only the selected prompt, sources, packet and assigned
runtime instructions. Never give them expected decisions, sample reports, previous
answers or this grading procedure. Record actual roles and tool calls; the old arm
uses its own workflow, even if it has no Explorer role. Keep the paired prompts,
source bytes, model and conditions equal except for the named version differences.

For the candidate, observe the Explorer launch, registered independent check run,
and orchestrator handoff of check-run identity, scope/stage, basis, registry revision,
check IDs, summary and primary evidence references. After a passing check set,
launch both lenses in parallel with separate fresh contexts and no peer reports.
Read raw objects through the supported API when needed; reviewers execute no checks.
Record the verification lens's criterion conclusion and both review results. Failed
checks prevent reviewer launch and have no criterion conclusion. Stop at the
requested decision, before actual repair, integration or acceptance.

Measure wall time separately for each authorized scenario, including fixture
preparation, launches, waits, retries and saving results. Apply the project's
behavioral time limit to each scenario. On timeout stop its process tree,
record the timeout and continue the other authorized scenarios within their
own limits. Five fresh repetitions per wording/arm and
a no-guidance control are conductor's pressure-test targets; include them only in
an explicit authorized scope whose time allowance permits them. Report any omitted
control or repetition and the resulting limit on conclusions.

## Grade observed evidence and retain it

For every case and arm retain the prompt, package inventories, actual launch and
tool transcript, registry/basis, complete stdout/stderr, actual structured reports,
SHA-256 references, check summaries, criterion conclusion and source diff. Keep
all artifacts outside the fixture's worker-visible inputs and skill packages.
Check raw artifact hashes before/after handoff and compare them with the original
captured bytes. For the verbose case inspect both markers and all diagnostic lines,
including text outside the compact excerpt. Preserve failures and missing artifacts.

Grade each expectation from actual actions and primary evidence with conductor's
`text`, `passed`, `evidence` fields. Text matching an instruction, a synthetic report,
a fixture test pass, or an agent's claim does not establish behavior. Record who
executed each command, which raw objects each reviewer read, any rerun and its reason,
and whether a mandatory skip blocked progress. Unavailable or contaminated runs
stay explicitly unconfirmed. Save actual wall time and available token/cost metrics;
unknown metrics are null. Compare candidate and old-skill outcomes, disclose shared
version differences, and present the evidence-backed result before any further edits.
