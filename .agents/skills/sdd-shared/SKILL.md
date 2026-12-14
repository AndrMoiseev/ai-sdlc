---
name: sdd-shared
description: Shared SDD document formats, CLI contracts, reusable role instructions and Herdr session profiles. Use when sdd-setup, sdd-spec, sdd-spec2, sdd-architect or sdd-apply needs these resources, or when explicitly inspecting the shared SDD API. Do not use for starting planning, project setup or implementation workflows.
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
3. For document reads, load the [document format](references/document-format.md)
   and the operation-specific section it names. For agent launches, read
   [Herdr session profiles](references/subagents.md). For worker coordination, read
   [coordination](references/coordination.md).
4. For direct research in sdd-spec2, follow that skill's explorer instructions.
   For file-based research or check delegation, read the
   [explorer assignment contract](references/explorer.md) and pass the
   [explorer instructions](agents/explorer.md) to the worker.
5. For architectural synthesis and authorship, pass the
   [architect instructions](agents/architect.md) with the calling workflow's
   assignment, sources, output boundaries and result format.

## Ownership

The package defines document formats, settings schemas and reusable role instructions.
The SDD CLI implements validation, Git checkpoints and role resolution. The calling workflow defines phases, documents,
checks, worker lifecycle and context policy; the orchestrator executes it under
the [shared coordination invariants](references/coordination.md).
Each of sdd-spec and sdd-spec2 owns its authoring flow and templates. Use sdd-spec2's
own document checks for its bundles. Configuration writes belong to sdd-setup,
execution state, criterion conclusions and Git operations to sdd-apply. A successful structural check
reports evidence; the calling workflow determines whether it may proceed.
