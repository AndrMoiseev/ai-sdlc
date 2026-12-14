# Read dependencies and co-change

Check the outcome and population in `collection.json` before reading
`metrics/<metric>/<granularity>.jsonl`. Address a row by its relative `path`
and full `key`. Missing, invalid, incomplete, measured zero and not applicable
are distinct. `source-files/file` and `class-files/class` are lookup tables
for file ownership and JVM class mapping. They supply context for the two
measurement families.

## Dependencies

Read `dependencies` from consumer to supplier. At class level use distinct
direct pairs. Package and module edges aggregate class pairs crossing the
corresponding boundary. The module graph projects owners at each `depth`
and keeps shallower leaves. Include depth in module graph keys.
Use `cyclic-components` and `cyclic-edges` to locate mutual reachability,
and `dependency-layers` for graph structure. Graph sizes, incoming and outgoing
neighbours, weights, reachability, visibility and propagation cost describe
the chosen graph. They cannot establish a design defect by themselves.

`cohesion/module` is the internal weight divided by internal plus boundary
weight for inter-package links touching a declared subtree. With no such links
the share is inapplicable. `external-affinity/package` gives the distribution
of external weight by owner. Low declared coverage, a diffuse distribution,
two substantial neighbours or a leading neighbour suggest different ownership
questions. Verify the responsibility before proposing a move.

## Co-change

`changes/commit` records dates and changed paths. Exclude a commit exceeding
`measurements.history.maximum_changeset_size` across the whole repository
before computing any frequency. Count each live file and each projected module
at most once per retained commit. When no inventory is available use observed
paths and qualify the population.

`coupling/file-pair` and `coupling/module-pair` retain the shared commit count,
mean frequency and degree (integer percentage of shared count over mean
frequency). Use the three policy thresholds together. Count pairs inside a
single package as well as across boundaries. Module pairs are computed
independently at each depth. `implicit-coupling/file-pair` records live pairs
without a mapped direct edge in either direction. Incomplete mapping limits
this claim. Commit IDs identify events, without pinning the audit to a checkout.

## Retrieve evidence

Use `read-evidence --collection "<audit-dir>/collection.json"` with a new
`--output` inside the same audit and one selector. Register the query before
assignment. For `--group` supply the group ID. For `--files` or `--dependencies`
supply project-relative source paths to see inventory and related pair rows or
direct class edges. For `--co-change` supply exactly two file paths to inspect
shared events and eligibility under the commit size filter. Check representative
changes for a common reason. Read the [groups](candidate-groups.md) with these
observations in mind.
