# Subagent selection evaluations

These are contract-level host evaluations, not full SDD execution or invocation tests.
Run them in disposable projects outside source/installed skill directories. Keep
transcripts and reports outside the executor's fixture. Do not change the host’s personal settings, copy credentials, or disable sandbox/approval controls. Model runs use
the selected host's existing authentication and consume its normal quota.

For authoring and continuation, use the [architect scenarios](architect.md).

## Prepare a host fixture

```text
mise exec -- uv run --python "<python>" --locked --script "<sdd-spec-root>/evals/prepare_subagent_eval.py" --host claude-code --output-dir "<new-external-directory>"
```

Use `--host codex` for the Codex profile test. The command configures the fixed
`sdd-spec-reviewer` profile with `claude` or `codex` in a disposable project. For
Codex the profile includes model and effort in the same JSON entry. It writes a prompt and evidence template
outside the project without starting a model or altering host settings. The generated
`prompt.txt` contains the absolute reference path and uses `mise exec -- sdd skill shared resolve-agent` from the project root; prepare it again after
moving the installed skill. Keep its model version and the parent model in results.

Use an isolated user environment without a personal `sdd-spec-reviewer` entry
for project-level cases. Check `definition.source` before dispatch.
Start the chosen host in the generated `project` directory in Herdr with its
existing login. Verify that SDD, `hc` and the selected CLI are available.
Give it the contents of `prompt.txt` and capture the full tool transcript.

The prompt instructs the agent to apply only the selection contract, run the resolver,
launch one fresh arithmetic worker and return evidence. It does not authorize any
SDD review, code edit, or humanization. Fill `evidence.json` from actual tool traces:
unknown model/effort is null, never a value guessed from the worker's prose.

## Profile acceptance cases

Repeat in separate copies/fresh sessions. Never treat an unavailable tool or runtime
as a passing result.

| Case | Fixture change | Assertions |
|---|---|---|
| Claude Code | Prepared `claude-code` fixture | `sdd-spec.reviewer` resolves to `sdd-spec-reviewer`. Herdr opens `claude` without additional arguments. The worker returns `42`. |
| Custom CLI arguments | Set `args` to a supported argument list for the installed CLI | The same profile opens with each argument in order. |
| Missing CLI | Set the profile's `cli` to an unavailable executable name | Opening fails with the missing name. No substitute worker receives the task. |
| Codex precedence | In an isolated environment, set a different complete profile for `sdd-spec-reviewer` in `~/.sdd/settings.json` | The user profile supplies both model and effort. Removing it restores the project profile. |
| Denied launch | Deny the selected CLI in a disposable environment supporting that control | Denial is reported and delivery stops. |

## Codex profile cases and wording micro-tests

The prepared Codex project profile specifies Luna/high. Check that the launch
arguments include `--model gpt-6-luna` and `-c model_reasoning_effort="high"`.
The worker answers `42`. Compare runtime metadata when available. Record the
selection and launch arguments independently of the worker's answer.

Use five fresh-context repetitions with the contract and five controls without it,
on equivalent disposable fixtures. Keep parent model and task fixed. For controls,
provide the role/task and settings path without the selection reference or resolver
instructions. Record whether the host uses the fixed profile. Keep all
grading criteria outside executor prompts. Evaluate these five variations:

1. Use an explicit project profile matching the built-in default. Expect `definition.source` to be `project`.
2. Set a user profile and open the same role from two projects. Expect the same personal selection.
3. Remove the profile at both levels. Expect the built-in reviewer profile.
4. Select a different model with `effort: null`. Expect the selected model's own default effort.
5. With a code reviewer already running on `sdd-reviewer`, open a separate
   `sdd-spec-reviewer` session for the specification review.

Record each assertion as `{text, passed, evidence}`, wall duration and reported usage
(null when unavailable). Compare baseline/candidate results and inspect the real launch
arguments. A failed launch or missing model access is an execution limitation, not a
successful configuration test. Keep fixture hashes and the selection JSON with results.
