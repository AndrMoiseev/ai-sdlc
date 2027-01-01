# Explorer assignments and capability evidence

Explorer is an SDD role for bounded research or checks. A host's built-in agent
named `explorer` does not establish its tools, permissions or launch capability.
Use the calling workflow's configured launch route for selection and actual
launch evidence. For each worker use Herdr profile selection (`mise exec -- sdd agent --instructions sessions`).
Give every worker its role instructions (`mise exec -- sdd agent --instructions explorer`).

## Before dependent work

Validate the saved assignment, then establish the host capabilities below within
the current permissions. Probe the actual runtime and allowed artifact directory;
a writable path in a different shell does not prove CLI or child-process access.
Record each observation as `{available: true|false|null, trace, reason}`. `trace`
identifies the actual tool/catalog evidence or probe result; record a concrete
reason for unavailable or unknown capabilities.

| Capability | Required evidence |
|---|---|
| `launch` | Host can start the selected profile with the required context and instructions |
| `read` | Assigned sources can be read with the worker's tools and permissions |
| `write_artifacts` | Allowed outputs can be created, written, read and listed by the relevant runtime |
| `run_command` | Checks only: exact commands and required child processes can run under the current permissions |

Keep temporary requests outside the project and skill collections. Pass the
absolute path of the JSON object with `assignment` and `capabilities` (the
observations keyed by capability) to
`mise exec -- sdd agent validate-explorer-assignment --request FILE`.
The command checks the evidence and returns `ready`, `required` and `unavailable`.
Exit 0 means ready, 1 reports unavailable capabilities, and 2 reports invalid
input or a read error. The caller checks the evidence against the actual
host and stops dependent work when `ready` is false. Preserve the limitation;
do not simulate the role or switch profiles to bypass a denied operation.

After launch, retain the actual host launch identity/trace and arguments alongside
the resolver selection. Requested model/effort and effective observations remain
distinct; unobserved values are null. A preflight observation is not proof that
the later launch succeeded. A failed launch stops the assignment.

## Assignment

Save these fields before dispatch; the calling workflow owns persistence:

| Field | Meaning |
|---|---|
| `id` | Stable assignment identity mapped to the calling workflow's saved request and result |
| `kind` | `research` or `checks` |
| `scope` | Object with exactly `project`, `work`, `task`; each value is a nonempty string identity or null before it exists. Nested objects and arrays are invalid. |
| `basis` | Nonempty object identifying the actual source/documents/configuration basis |
| `read_scope` | Nonempty list of allowed source paths, object references or search bounds |
| `outputs` | Nonempty list of allowed artifact destinations; grants no source-edit authority |
| `limits` | Explicit time/output limits, including the whole-suite deadline where applicable |
| `question` | Research only: the bounded question |
| `check_ids` | Checks only: exact, unique registered check IDs |
| `stage`, `registry_revision` | Checks only: stage and nonnegative registry revision |

The consumer validates its concrete basis, registered commands, limits and allowed
destinations. The shared shape does not establish freshness, authorize a check or
create an execution state machine. Include the requested result form and ordinary
selection/launch evidence in the enclosing packet. Project research before a work
or task exists uses null scope values; it does not create a fictitious TASK.

The calling workflow defines artifact storage, continuation records and recovery.
Keep request, launch and result identities distinguishable in that storage.
Missing answers remain unfinished; deleted artifacts are unavailable evidence.

## Result

Return assignment ID, scope, kind, basis, status, selection/actual launch evidence,
capability limitations and artifact references. Research adds the answer, cited
sources, inspected scope, gaps, assumptions and questions. Checks adds the machine
summary/raw-artifact references and factual observations. Keep full logs outside the
message so the assigned assessor can inspect primary evidence. Explorer executes
the orchestrator's exact assignment and reports its result;
it does not choose or narrow checks, decide acceptance, repairs or the next stage.
Unknown counts remain null. Neither result type substitutes for a verification
result, approval or acceptance.

Changed inputs require new check evidence. The calling workflow defines context
isolation, reuse and replacement under the coordination contract (`mise exec -- sdd agent --instructions coordination`).
New assignments, profiles and contexts do not reset repair/retry budgets or a
whole-suite deadline and do not grant new permissions.
