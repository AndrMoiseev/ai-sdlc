# Runtime setup

## Installation

Use the project CLI and aisdlc-core from the same release. Follow the
[preflight in the skill entry point](../SKILL.md) before execution.
Keep execution directories when updating. Execution state uses schema version 3;
older state requires an explicit, backed-up conversion before execution resumes.

## Preflight and recovery

Check `mise exec -- sdd legacy apply help --operation read-explorer-basis`, Git, the actual host's fresh-context tools, writable project storage and local Git identity before admitting tasks. Read the coordination and session instructions from the project CLI. Missing dependencies or host capabilities produce a concrete blocker.

Submit each operation as a JSON request:

```text
mise exec -- sdd legacy apply <command> --request "<absolute-request.json>"
```

Pass absolute request paths and keep temporary inputs outside the project and skill collections. Keep worktrees outside
skill collections and retained reports in the execution directory. Unit tests do
not replace actual host or browser runs.

Before delegation, verify access to Herdr and the named role profile under [role selection](subagents.md). Verify the task worktree and record the terminal address for recovery.

## Transient execution files

Before initializing or resuming execution, ensure the original project root's
`.gitignore` excludes execution directories:

```gitignore
/sdd/changes/*/execution/
```

Create `.gitignore` if absent; preserve existing entries and avoid duplicate rules.
Verify the actual execution path with `git check-ignore` before generating
state or reports; account for any negation rules that override the exclusion.
Keep execution files locally for recovery, dashboards and evidence, and keep them
out of commits because they are transient and can grow beyond Git hosting limits.
Report any execution files already tracked by Git: adding an ignore rule does not
remove them from the index or existing history.
