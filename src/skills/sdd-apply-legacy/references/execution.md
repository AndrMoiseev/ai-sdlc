# Legacy · sdd-apply-legacy

This contract is frozen until removal. Do not add functionality to the skill,
its CLI commands or this contract. Keep new execution work outside legacy.
The freeze applies to the tool itself. Use it to implement authorized project plans.

Start only with a plan from `sdd-spec`, no open questions and the user's
instruction to execute that plan. Keep the plan unchanged during execution.

## Execution roles

Resolve each role through `mise exec -- sdd legacy apply resolve-agent --request FILE`.
Pass the execution directory and the role's `kind`. Save the result for
`role_register`. Follow the Herdr session rules from `mise exec -- sdd agent --instructions sessions`
to open the selected profile.

| Kind | Role | Profile |
| --- | --- | --- |
| `executor` | `sdd-apply-legacy.executor` | `sdd-executor` |
| `explorer` | `sdd-apply-legacy.explorer` | `sdd-explorer` |
| `reviewer` | `sdd-apply-legacy.reviewer` | `sdd-reviewer` |

Profiles are independent of skills. The explorer shares its profile with
`sdd-spec.explorer`. Use the assignment format from `mise exec -- sdd agent --instructions assignment`
and obtain the execution basis with `mise exec -- sdd legacy apply read-explorer-basis --request FILE`.

## Check evidence and summaries

sdd-apply-legacy owns check registration, execution and evidence storage. Use
`mise exec -- sdd legacy apply event --request FILE` for the `checks_register`
and `check_run` events. Inspect the payload for each event with
`mise exec -- sdd legacy apply help --event TYPE`.

Only deterministic checks are accepted. Explorer executes the assigned checks. Reviewers
assess the saved evidence without running checks.

The CLI runs the registered argument array directly, captures exit code, start
time and duration, and reports timeout or launch failure as `unavailable`.
It preserves stdout and stderr bytes in the execution's artifact store.
Declare structured reports in the check's `configuration` object.

```json
{"structured_reports": [{"format": "pytest-junit", "path": "reports/results.xml", "required": true}]}
```

Each entry requires a format, a path and a boolean `required` flag. The CLI
reads only the registered paths. Relative paths resolve against the command's
working directory. Absolute external paths are supported. The CLI also treats
`--junitxml` and `--junit-xml` arguments in the command as required reports,
whether the path follows a space or `=`. It captures each report or read
failure before the next check can overwrite the file. Other report formats
remain primary artifacts with unknown test counts.

Schema version 1 summaries bind work, run, assignment, check, role/launch trace,
stage, before/after basis, registry revision, configuration and actual execution
metadata to immutable artifact references. The aggregate names requested,
completed and missing checks, per-check outcomes, source_unchanged and
evidence_complete. Missing or malformed required reports make evidence incomplete
while preserving the actual exit code and command outcome. A failed command
with intact output remains failed even if an agent diagnosis claims success.

Counts use `null` and `unknown_fields` for unobservable values. Generic commands
have no known counts. Pytest JUnit supplies passed, failed (including errors),
skipped and explicitly marked xfailed counts. Xfailed cases are separate from skips.
Collected and xpassed remain null because JUnit cannot establish collection
before selection and non-strict XPASS can appear as an ordinary passing testcase.
Skips describe observed execution, without deciding coverage of required AC.

Each diagnostic excerpt contains at most 4096 characters, the stream reference,
character offset, one-based starting line and truncation flag. It is a tail of
stderr when present, otherwise stdout. Complete streams and structured reports
remain in primary objects. The generated aggregate initializes `diagnosis` to
`null` so agent interpretations stay separate from machine observations.

Use `mise exec -- sdd legacy apply read-object --request FILE` with the
execution `directory` and the saved object `reference` to inspect a summary
or raw output without running the check again. Raw envelopes carry identity
and encoding. Report envelopes also retain format and registered path.
Evidence gates verify object digests, identity, current basis and completeness.
Missing, altered or foreign raw objects cannot establish acceptance.
