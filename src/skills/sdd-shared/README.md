# SDD Shared

`sdd-shared` provides the common document formats, checks and role contracts used
by the SDD skills. It lets those skills exchange requirements and evidence while
keeping user decisions with the workflow that requested them.

[sdd-architect](https://github.com/AndrMoiseev/ai-sdlc/blob/main/src/skills/sdd-architect/README.md)
investigates refactoring opportunities.
[sdd-spec](https://github.com/AndrMoiseev/ai-sdlc/blob/main/src/skills/sdd-spec/README.md)
plans a focused change against the working code using its own document format.
[sdd-apply](https://github.com/AndrMoiseev/ai-sdlc/blob/main/src/skills/sdd-apply/README.md)
executes that plan in isolated Git worktrees and records evidence in the same process log.
In an audit, the architect synthesizes findings and compares solutions. In
`sdd-spec`, the agent in the user's session writes the documents and maintains
the state and decision journal. Explorer gathers facts or runs assigned checks.
Each workflow chooses the documents, checks, role sequence and context policy;
its orchestrator handles user decisions, assignments and transitions. Shared
coordination preserves actual results, one writer for each output area and a
confirmed stop before write authority changes hands.

Use the relevant workflow for project work. Invoke this package directly when
you want to inspect its contracts.

| Request | Example prompt | Result |
|---|---|---|
| Understand a document format | `Use sdd-shared to explain how task checks refer to acceptance criteria.` | The applicable format and relationships, with source references. |
| Inspect role responsibilities | `Use sdd-shared to explain what the architect authors, what Explorer returns and which decisions stay with the calling workflow.` | The authorship, evidence and workflow boundaries. |
| Inspect a handoff | `Use sdd-shared to explain when another worker may continue writing an unfinished report.` | The required result, current inputs and confirmation that the previous writer stopped. |
| Inspect an interface | `Use sdd-shared to explain the document check result and its exit codes.` | The public contract and limits of a successful structural check. |

See the [resource map](SKILL.md) for the contract needed by a calling skill.

## Legacy

[sdd-apply-legacy](https://github.com/AndrMoiseev/ai-sdlc/blob/main/src/skills/sdd-apply-legacy/README.md)
can still execute a plan on the user's instruction once all questions are resolved.
Its [execution roles and evidence rules](legacy/apply.md) are frozen until removal.
Launch profiles remain available to all workflows.
