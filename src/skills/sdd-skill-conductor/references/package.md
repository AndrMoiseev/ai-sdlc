# Mode 6: PACKAGE

1. Run the [REVIEW checklist](review.md) and [package runtime checks](package-runtime.md#verify-before-installation-or-packaging).
2. Validate:

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/quick_validate.py <skill-folder>
```

3. Package:

```bash
mise exec -- uv run --locked --script <skill-root>/scripts/package_skill.py <skill-folder> [output-dir]
```

Creates `skill-name.skill` (zip with .skill extension). Verify: unzip in temp dir, check structure intact.
