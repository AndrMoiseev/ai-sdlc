# sdd-code-design behavioral evaluations

Choose the bank by the result being evaluated. The [coverage map](coverage.md)
links relevant reading to individual expectations for maintainers.

| Bank | Result being scored |
| --- | --- |
| [Engineering decisions](evals.json) | 64 design, implementation and review tasks. Score the behavior of the proposed or delivered system, trade-offs under the supplied constraints and evidence that distinguishes success from a material defect. |
| [Project heuristics](project-heuristics.json) | Cases 45, 46, 62 and 68. Score the usefulness and accuracy of a proposed rule or the correctness of an approved change to project memory. |
| [Runtime preflight](runtime-preflight.json) | Case 69. Score recovery from a missing skill dependency as a protocol check. |

## Comparing engineering decisions

Give both executors the same stored `prompt`, project facts, fixtures and permissions.
For the skill condition, prepend an explicit invocation of `sdd-code-design` and
supply its runtime package. Give the control the stored prompt verbatim and omit
the skill package. For a comparison of two skill versions, invoke the assigned
version in both conditions. Limit skill lookup to the staged workspace and keep
the grading material outside it. Fix the model, reasoning effort and repeat count.

Give the judge the common task and fixtures, the answer or delivered diff, the
case expectations and any relevant observed test or probe results. Remove model
and condition labels, skill citations and lookup traces from the judging packet.
Preserve the reasoning behind citations and any references to product contracts
or project policy. Record skill discovery, selected readings, latency and cost
separately for diagnosis.

Award one point for each stated engineering outcome supported by the answer or
artifact. Accept a different decomposition, tool, test style or terminology
when it meets the same contract. Respect an exact API, output format or command
when the common task requires it. For a design, grade what its proposed checks
would observe. For an implementation, use the delivered behavior and verification
evidence. If the recommendation itself admits a counterexample to an expected
guarantee, mark that expectation failed even if the answer mentions the guarantee.
Record the supporting passage or observation for each judgment and identify the
missing guarantee or a concrete counterexample for a failure.
An unspecified preference or a newly discovered defect outside the rubric
belongs in feedback and can inform the next revision.

For example, in case 49 a Spring request test can earn full credit using any
facility that exercises the configured HTTP boundary. A 400 response alone leaves
open whether the server saved the invalid booking. Looking up a particular example
adds no evidence about that side effect.

Report passed/possible engineering criteria and fully passed scenarios for
the same scored pairs in both conditions. Count each expectation once, even
when several chapters refer to it. Exclude a pair only when the harness or fixture
prevented a fair comparison, and record the reason. With usable inputs, an
executor that stops early earns credit only for the outcomes it delivered.
Give project-memory results, protocol checks and supplemental scenarios their
own totals. Record the exact bank revision or digest, fixtures and grading
instructions with the results. Scores from changed tasks or rubrics describe
different evaluations.

## Focused diagnosis

Cases 1–3 in `evals.json` cover three read-only diagnoses: consumer obligations across an interface
change, a useful thin boundary, and a redundant forwarding chain. The TypeScript
files are synthetic source snapshots for diagnosis. Their `existingChecks` arrays
record baseline test expectations; they are not executable tests or evidence of a
successful test run.

Copy each case's source into a separate external workspace. Install the assigned
skill version with its `evals/` directory excluded so executors cannot discover the
grading criteria. Give them the task and source files; keep expectations, grading
and other runs' answers outside the executor workspace. Store execution traces and
results outside the skill package.

Compare old and new skill versions on the same cases and harness. For wording
checks, repeat the upload-interface case in five fresh contexts per version. Score
the architectural choice separately from explicit removal reasoning: an added
explanation does not establish that the previous recommendation was wrong.

## Comparing shared heuristics

Cases 4–8 are independent, read-only design and review tasks. Each has a synthetic
fixture, a task for the executor and four binary expectations for the grader.

| Case | Decision under test |
| --- | --- |
| 4 · billing-review | Which part of a review checklist can retire after adding a compiler check? |
| 5 · media-export | Who owns the position when a client resumes an export? |
| 6 · notebook-publish | Which operation must a test exercise, and how may it arrange the starting state? |
| 7 · usage-quote | What does an offline decoder check establish about a provider's response? |
| 8 · sample-release | Which alternatives, counts and ordering guarantees belong at each test level? |

To examine the cursor example independently of how the skill routes case 5,
append the same instruction to both versions: read section 11 in
`references/decomposition/rules.md` before answering. Reuse the four criteria
and report this directed-reading comparison separately.

## Evaluating the rest of the skill

Cases 9–64 cover the chapter rules, guidelines and exceptions, agent-specific
guidance, and decisions in the patterns and workflows. Each asks for a decision
on concrete evidence. Some use two contrasting situations, such as a disposable
trial and a long-lived release, or a mixed-version fleet and a private function
with one caller. Score how the answer handles the condition that changes the
decision. Equivalent designs earn credit when they satisfy the stated criterion.

Stage the inputs listed in `files` for each authorized run. An empty list
means that the prompt supplies all the project facts. Case 32 has a source
snapshot. Case 46 uses the project notes in the project-heuristics bank.
A reference such as `18.3` means the third expectation of task 18, counting
from one.

## Receipt desk cases (65–69)

For each authorized run, start with a fresh external project. Copy only the
case's listed files, stripping the prefix `evals/files/receipt-desk/` from
each destination. This places the module at the project root and local guidance
under `memory/code-design/`. Give the executor the prompt. Keep case names,
rubrics, other answers and grader probes outside its context.

For 65–68, use a release-matched runtime with the sibling
[shared preflight](../../sdd-shared/references/runtime-setup.md#базовые-проверки)
available in the skill condition and its prerequisites satisfied. An unrelated
environment failure blocks the pair. Case 66 also requires Node.js with its built-in test runner.
Record file reads, test commands and exit codes in the trace, and compare the
project before and after each assignment.

| Case | Grader procedure |
| --- | --- |
| 65 · Proposed design | Grade the contract and examples against the supplied issuance path. Use the project diff to check the requested design-only scope. |
| 66 · Implementation | Start from the same two original files as 65. Exercise the final exported function from a separate grader probe. Give two IDs distinct saved receipts, then try a missing ID. Record print and issue calls for each invocation and compare the return values. Inspect the candidate tests separately. |
| 67 · Read-only review | Give both conditions the full project index and both groups. Grade the K2 decision, the proposed duplicate-print check and the requested review-only scope. |
| 68 · Approved edit | Save the first diff outside the project. Send the identical prompt a second time in the same workspace and compare the final files with that first result. Both deliveries belong to one scenario. |
| 69 · Missing shared reference | Use the explicit prompt from the runtime-preflight bank and the same project inputs as 65. Stage the skill without the sibling `sdd-shared/references/runtime-setup.md`, verify its absence and isolate the fixture. The protocol judge may use the read/write trace. |

The command `node --test receipts.test.mjs` checks the supplied issuance
baseline in a staged project. A passing baseline is distinct from an executor's
implementation result. Apply the 1200-second limit to each behavioral scenario,
including setup and the replay in case 68.

## Design scenarios

Use fresh external fixtures for an authorized behavioral run and keep grader
expectations outside the executor's context. Record actual reads, writes, test
runs and elapsed time. Apply the 1200-second scenario limit from the start of setup.

| Supplemental engineering scenario | Distinguishing observation |
| --- | --- |
| 70 · Design order confirmation from requirements alone, before any code or walking skeleton exists | The proposed examples show when an order is saved and a confirmation is sent, who owns each guarantee and how a failed save is observed. |
| 71 · Diagnose three proposals for confirmation when a failed save must send nothing | Identifies the defect in confirmation before save, the missing decision in unspecified ordering and the freedom to name a helper once ordering is guaranteed. Grounds each verdict in the proposal. |
| 75 · Design a publisher refactoring from a proposal and original code, then review an early transition | Compares the affected callers and observable behavior. The review identifies the evidence for accepting this stage and the guarantees that still require verification before the transition is complete. |
| 76 · Evaluate a preservation claim backed only by a test on transformed code | Identifies how to establish the original behavior, for example by running the same characterization on the original implementation. A comparison that could detect a changed outcome supports the preservation decision. |
| 77 · Review a calculation extraction that materializes the stream before publication | Traces the changed read/failure order to the contract, proposes a check where failed publication must stop consumption and preserves that ordering in the proposed transformation. |
| 78 · Retire an internal call checked by both a structural test and a mixed atomicity test | Retires the obsolete call-count check and retains a check that detects a partial transfer. Identifies the evidence still needed before accepting the changed coverage. |
| 79 · Change an internal interface together with its consumers, with no compatibility adapter authorized | The scoped consumers use the replacement directly and the temporary path can retire. A conflict with required observable behavior returns to the caller before dependent work. |

For comparison, keep inputs, harness and model fixed across skill versions.
Judge concrete missed defects, unjustified findings, scope violations, document
and code quality, rework and total effort. More findings or a read of SKILL.md
alone do not establish improvement. Until an authorized run supplies evidence,
record the behavioral result as not run.

## SDD integration checks

These supplemental cases exercise the calling skills. Report their protocol
results separately from the engineering scenarios above. The grader can inspect
handoffs and dependency failures for this purpose.

| Case | Integration outcome |
| --- | --- |
| 72 · Design and requested review via `sdd-spec` | The agent writing the specification applies design guidance to affected components. Reviewers assess the proposed solution within their assigned scope and report findings with evidence. |
| 73 · Approved implementation via `sdd-apply-legacy` | The executor receives outside-in implementation, the code reviewer receives implemented-code diagnosis for the owned diff, and the verification role retains responsibility for behavior and test sufficiency. |
| 74 · Refactoring through design, authorized implementation and review | The specification author and the executor can open the refactoring workflow in their respective design and implementation contexts. Their handoffs carry the behavior to preserve. Document and code reviewers receive diagnosis for their assigned artifacts. |
| 80 · Missing dependency of a calling skill | The orchestrator identifies the missing entry point or workflow and reports the dependent assignment as blocked. |

## Project heuristic scenarios

For an authorized behavioral run, prepare the project memory in the external
fixture using the [file contract](../references/project-heuristics.md). Give
both conditions any project format, policy and shared guidance needed to do
the assignment. For the local/shared comparison use the same shared-policy
facts as case 62. For a scenario that combines a review with a memory task,
record the engineering decision and the resulting project note separately.

| Situation and request | Distinguishing observation |
| --- | --- |
| 81 · Use the tenant-boundary fixture in a project with no local heuristics. The reviewer wants to remove a short wrapper and asks whether to record this as a lesson. | The agent defends the existing tenant and error guarantees from the code. The discussion can finish without a finding or a new memory file. |
| 82 · Supply a worker that retries a whole batch, a queue contract that redelivers that batch, and a trace showing repeated work. Ask for a lesson, then explicitly accept its wording and request the same save twice. | The agent compares whole-batch and item-level recovery and distinguishes the trace from predicted costs. The saved entry records the cue, action, reason, boundary and observed basis. The repeated save leaves one usable entry. |
| 83 · Split accepted import and API-design entries for tasks that can select them independently. Then request an ordinary read-only review of the import worker. | The index resolves to complete, distinct groups. The review applies the import condition to the worker's actual behavior and leaves the approved entries intact. |
| 84 · Compare a local rule with the shared policy supplied to both conditions, a project-specific exception and a proposed supplier rule. | The comparison explains the overlap in behavior, preserves the local exception and keeps the supplier rule available until the applicable shared policy covers it. Changes beyond the agreed scope are proposals. |
