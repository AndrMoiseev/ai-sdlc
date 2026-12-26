# Architecture audit

Use the current Kotlin/JVM Gradle checkout. Ask for its location only if the
working context does not identify it. An explicit full audit covers all four
stages without intermediate approvals. Supplied reports alone do not narrow it.
For an explicitly narrower task use the [focused routes](continuation.md#explicit-focused-routes).

The orchestrator sets up the [audit directory](runtime.md#report-storage),
saves [state](continuation.md#save-continuation-state) and follows the
[assignment contract](orchestration.md) throughout. Run registered commands from
the project root. Keep each participant within the requested scope and permissions.

## 1. Establish scope

Read [collection](collection.md) and [analysis policy](analysis-policy.md).
An explorer researches the declared module tree, packages outside it, production
sources, build outputs and Git history. The orchestrator validates the proposed
configuration with `configure-collection`, saves `collection-input.json` and
registers commands in `collection-plan.md`. Record exclusions and gaps.

## 2. Collect dependencies and co-change

A fresh explorer runs `collect-metrics` as assigned. Check `collection.json`,
the [measurements](measurements.md), their coverage of the intended scope and
the [candidate groups](candidate-groups.md). A full audit requires both fresh
sources and valid [indicators](quality-indicators.md). If a prerequisite fails,
retain evidence, explain what failed and how to unblock it, and preserve the
previous project status. Do not silently narrow the audit.

## 3. Examine module boundaries

Start `investigation` as an empty array. Follow the [saved queue](candidate-groups.md)
one group at a time. An architect examines the current group for changes to
existing boundaries and opportunities for new modules using [boundary analysis](diagnosis.md).
Obtain extra evidence only for this question. Keep the supporting references
and any competing explanation in the private result. Record progress and
check the stopping condition after each group, including the last.

## 4. Deliver the report

A fresh architect writes [the private draft](decision-output.md) from the
accepted findings. The orchestrator checks scope, evidence, limitations,
distinct ideas and every reference. Follow [report publication](runtime.md#report-storage)
on both routes. For a full audit, register and verify the private
[status update](quality-indicators.md#publication) as the final operation
(`phase: publication`). A focused audit ends with the published report.
Verify the handoff and save `phase: complete`. Give the user a short summary,
a link to the project report and any material gaps. Mention an updated
personal summary separately.
