# Maintaining sdd-apply-legacy

Do not add functionality to this skill, its roles, the `sdd legacy apply`
commands or the [legacy contract](../../sdd-shared/legacy/apply.md).
Develop the replacement separately so these components can be removed together.

From the repository root, run the package check with its locked dependencies
to validate the shipped instructions, links, schemas and fixtures.

```sh
mise exec -- uv run --python "<python>" --locked --script "$PWD/scripts/tests/sdd/check_packages.py" sdd-apply-legacy
```

Use the [Explorer evaluation](../evals/explorer.md) or the
[boundary-test evaluation](../evals/refactoring-tests.md) for an explicitly
authorized agent run. Keep fixtures and results outside the skill collection.
