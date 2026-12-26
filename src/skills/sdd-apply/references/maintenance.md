# Maintaining sdd-apply

From the repository root, run the package check with its locked dependencies
to validate the shipped instructions, links, schemas and fixtures.

```sh
mise exec -- uv run --locked --script "$PWD/scripts/tests/sdd/check_packages.py" sdd-apply
```

Use the [Explorer evaluation](../evals/explorer.md) or the
[boundary-test evaluation](../evals/refactoring-tests.md) for an explicitly
authorized agent run. Keep fixtures and results outside the skill collection.
