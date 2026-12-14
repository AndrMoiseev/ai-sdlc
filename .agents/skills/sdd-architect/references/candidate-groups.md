# Select areas for investigation

Read `selections/` from the completed collection. Retain the JSONL path and key
of each group and its evidence in the analysis result.

- `signals.jsonl` links direct package and module dependencies, cycles and
  supported file or module pairs to their underlying [measurements](measurements.md).
- `candidate-groups.jsonl` groups signals by the affected ownership and packages.
  `boundary` covers different module owners, `internal` the participating packages
  within an owner, `uncovered` packages outside the declaration, and `unknown`
  unresolved mappings. Consult `context` for cohesion and external affinity.
  Read the actual pair or cycle to locate participants within a broad scope.
- `investigation-queue.jsonl` controls how much to inspect. Each family
  (`dependency_structure` and `change_patterns`) contributes at most its
  strongest usable or limited signal. Related observations cannot multiply
  their contribution. Within the [budget](analysis-policy.md) the CLI takes one
  group of each available kind before spending remaining places on other groups.
  Deferred groups remain visible in the file.

The CLI gives both families equal weight. It sorts by descending total,
breaking ties by the canonical group key, then applies the kind coverage
rule above. The final `position` is authoritative. Only `selected: true`
groups may be examined. Do not reorder, substitute or add groups, search
unrelated code or promote deferred groups to replace unproductive ones.

## Examine in order

Read `investigation.candidate_group_limit` and `investigation.idea_limit`
from the saved [policy](analysis-policy.md). The orchestrator calls
`check-audit-state` before starting and after each examined group.

1. Follow only `investigation.next_group`. Inspect its signals and the
   minimum context needed for [boundary analysis](diagnosis.md). Resolve
   uncertainty within this group or record it. Do not preload later groups.
2. Identify each supported idea by responsibility and proposed change of
   ownership. Reuse its short stable ID for repeats and supporting observations.
   Variants of the same change count once. Keep independent ideas only while
   places remain. Stop immediately when the distinct idea limit is reached,
   even within a group.
3. The architect returns the group ID, idea IDs and primary observations.
   The orchestrator verifies them, appends one [state entry](continuation.md#save-continuation-state)
   and checks again. A group with insufficient evidence or no structural
   finding consumes its place with `ideas: []`. An interrupted group stays
   pending until its result is known.
4. With `stop_reason: idea_limit` or `queue_exhausted` end analysis and
   prepare the report. Do not inspect remaining groups, fill a quota or
   rank ideas. An empty selection is a valid outcome.

The queue determines investigation order only. Points cannot establish the
importance of a problem or the merit of an idea.
