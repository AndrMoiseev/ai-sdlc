# Review a structural change

Start with the requested diff or earlier observation. Identify which responsibility
was meant to move, the affected modules and who consumes that responsibility.
Read the current declarations, contracts and representative uses beyond the diff.
Check whether the old dependency disappeared, changed direction or moved elsewhere.

Compare measurements only where populations, mappings, projections and history
windows support the comparison. A short post-change history may leave co-change
unresolved. Explain what the evidence supports or contradicts, what remains
uncertain and any remaining boundary idea in the [report](decision-output.md).
Do not expand into general code review or modify an existing report.
