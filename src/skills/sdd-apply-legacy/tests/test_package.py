from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


def test_review_lenses_and_explorer_handoff():
    flow = (ROOT / "flows/execute-parallel.md").read_text(encoding="utf-8")
    reviewer = (ROOT / "agents/reviewer.md").read_text(encoding="utf-8")
    verification = (ROOT / "references/verification-lens.md").read_text(encoding="utf-8")
    code = (ROOT / "references/code-lens.md").read_text(encoding="utf-8")
    assert "verification-lens.md" in reviewer and "code-lens.md" in reviewer
    assert "machine summary and raw evidence references" in verification
    assert "Execute no checks" in code
    assert "verification_result" in flow and "lens_id: code" in flow
    assert "`criterion_id`" in verification and "`check_request`" in verification
    assert "read-object" in verification
    coordination = (ROOT / "references/role-coordination.md").read_text(encoding="utf-8")
    assert "sdd agent --instructions explorer" in coordination
