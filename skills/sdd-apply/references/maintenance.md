# Maintaining sdd-apply

Run the repository's `scripts/tests/sdd/check_packages.py sdd-apply` to validate
the shipped instructions, links, schemas and fixtures. The command and dependencies
are documented in the repository README. CLI execution and state transitions have
their own regression suite in `cli/tests/`.

Use the [Explorer evaluation](../evals/explorer.md) or the
[boundary-test evaluation](../evals/refactoring-tests.md) for an explicitly
authorized agent run. Keep fixtures and results outside the skill collection.
