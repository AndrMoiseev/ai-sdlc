"""Package integrity: relocation, explicit invocation and bundled resources."""

from pathlib import Path
import re


ROOT = Path(__file__).resolve().parents[1]


def test_required_resources_ship_together():
    files = ["README.md", "templates/state.yaml",
             "references/explorer.md", "evals/fixtures/explorer.json",
             "references/architect.md", "../sdd-shared/agents/architect.md", "evals/architect.md"]
    files += [f"flows/{name}.md" for name in
              ("explore", "draft", "revise", "review", "user-review", "resume", "plan", "explain")]
    files += [f"templates/{name}.md" for name in
              ("proposal", "spec", "design", "tasks", "state", "review-report", "review-summary", "decisions", "discussion-decisions", "questions", "lens-index", "explanation", "preview-handoff")]
    files += [f"references/{name}.md" for name in
              ("document-format", "document-format-normative", "document-format-tasks",
               "document-format-discussion", "document-format-review", "discussion",
               "runtime-setup", "codex", "claude-code", "openspec-origin", "consistency", "premortem",
               "reviewer-documents", "reviewer-plan", "editorial-pass", "explanation",
               "entry", "resume-recovery", "checkpoint", "simplicity", "simplicity-instructions", "simplicity-origin")]
    for file in files:
        assert (ROOT / file).is_file(), file


def test_runtime_flows_do_not_invoke_openspec():
    paths = [ROOT / "SKILL.md", *sorted((ROOT / "flows").glob("*.md"))]
    for path in paths:
        text = path.read_text(encoding="utf-8")
        assert not re.search(r"(?m)^\s*(?:\$\s*)?openspec\s+\w", text), path
        assert not re.search(r"(?<![\w/-])(?:\$|/)openspec-[a-z-]+", text), path


def test_upstream_notice_preserved():
    text = (ROOT / "references/openspec-origin.md").read_text(encoding="utf-8")
    assert "Copyright (c) 2024 OpenSpec Contributors" in text
    assert "Permission is hereby granted, free of charge" in text
    assert 'THE SOFTWARE IS PROVIDED "AS IS"' in text
