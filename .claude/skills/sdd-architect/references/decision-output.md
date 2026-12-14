# Short architecture report

Write `<audit-dir>/report-draft.md` in the user's language. Give the scope,
history window and significant gaps briefly. Indicate how much was examined
and whether the idea limit stopped analysis early. Never imply coverage of
unexamined areas. Keep one unnumbered paragraph per distinct supported idea
in discovery order. Name the responsibility, a concrete observation, a broad
structural direction and its reason. No final scoring or ranking.

The project report must make sense to a reader with only the checkout.
State what was measured in the text, including any useful counts. Never
refer to personal files or private work products in links, prose, code,
images, titles or footnotes. Omit home and machine paths, raw inputs,
measurement files, queue keys, logs, drafts, status and assignment records.
Keep detailed references in the private result. Use module names and
project-relative source names in prose. Optional Markdown links may point
to headings or Git-tracked project files relative to the **published** report,
for example `[modules](../../../../modules.yaml)`. Avoid HTML, external
destinations, symlinks and local-only files. If Git is unavailable, use only
headings and module names. The orchestrator checks that
every target is shared before [publication](runtime.md#report-storage).

For example, a report could include these independent observations.

> **Orders and pricing.** The modules depend on each other. Both decide which
> tax rule applies, and changes to exemptions repeatedly touch both. Consider
> keeping that decision in pricing so orders can use a single calculation.
>
> **Returns inside sales.** The return policy and refund rules change together
> and have few links to order placement. They may form a returns submodule.
> The recorded window covers only one release, so this pattern needs confirmation.

Use actual project evidence. A single source can support a tentative observation.
State gaps that affect interpretation, including unavailable history, unknown
ownership or unexamined areas. If nothing warrants a structural idea, say so
and describe the limits of that conclusion. Do not force an example of each type.

Do not include investigation order or points, severity, impact scores, readiness
labels, rejected-candidate lists, task cards, implementation steps, interface
signatures, acceptance checks or a backlog. Keep the project indicators separate.
