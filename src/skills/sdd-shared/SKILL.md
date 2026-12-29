---
name: sdd-shared
description: Shared SDD document formats, CLI contracts, reusable role instructions and Herdr session profiles. Use when sdd-setup, sdd-spec, sdd-architect, sdd-apply or sdd-apply-legacy needs these resources, or when explicitly inspecting the shared SDD API. Do not use for starting planning, project setup or implementation workflows.
---

# SDD Shared

Before starting, follow the [shared SDD preflight](references/runtime-setup.md#базовые-проверки). If the reference is missing, report it, suggest `$sdd-setup` and stop.

Use this package as the common contract for SDD consumers. Read only the reference
needed by the calling operation; its workflow retains responsibility for user
decisions, review authorization and execution.

## Resources

1. Select the required interface in [API v2](references/api.md).
2. When using shared formats or roles, follow the
   [requirements for that operation](references/runtime-setup.md#использование-общего-пакета).
3. For sdd-spec, use the document contract supplied by that skill.
   The [shared format](references/document-format.md) applies to `sdd_record` checks. For agent launches, read
   [Herdr session profiles](references/subagents.md). For worker coordination, read
   [coordination](references/coordination.md).
4. For direct research in sdd-spec, follow that skill's explorer instructions.
   For file-based research or check delegation, read the
   [explorer assignment contract](references/explorer.md) and pass the
   [explorer instructions](agents/explorer.md) to the worker.
5. When the workflow assigns work to a separate architect, pass the
   [architect instructions](agents/architect.md) with the calling workflow's
   assignment, sources, output boundaries and result format.

## Ownership

The package defines document formats, settings schemas and reusable role instructions.
The SDD CLI implements validation, Git checkpoints and role resolution. The calling workflow defines phases, documents,
checks, worker lifecycle and context policy; the orchestrator executes it under
the [shared coordination invariants](references/coordination.md).
sdd-spec owns its authoring flow, templates and document checks.
Only sdd-setup writes configuration. A successful structural check reports
evidence. The calling workflow determines whether it may proceed.

## Legacy

Only `sdd-apply-legacy` uses the [legacy execution contract](legacy/apply.md)
for execution roles, check evidence and `sdd legacy apply` commands.
It owns execution state, criterion conclusions and task Git operations.
Do not add functionality to legacy or use it as a dependency of new workflows.
Launch profiles and the common Herdr and Explorer contracts remain shared.
