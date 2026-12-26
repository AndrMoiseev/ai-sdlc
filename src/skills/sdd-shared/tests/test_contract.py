"""Public schemas shipped with the shared document format."""
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def test_refactoring_records_and_execution_kinds():
    schema = json.loads((ROOT / "schemas/refactoring.schema.json").read_bytes())
    assert schema["$schema"] == "https://json-schema.org/draft/2020-12/schema"
    definitions = schema["$defs"]
    metadata = definitions["metadata"]["properties"]
    assert metadata["schema_version"] == {"const": 1}
    assert metadata["work_kind"] == {"const": "refactoring"}
    for name in ("criterion", "decision", "task", "acceptance", "verification"):
        definition = definitions[name]
        assert {"sdd_record", "id"} <= set(definition["required"])
        assert set(definition["required"]) <= definition["properties"].keys()
        assert definition["additionalProperties"] is False
    task = definitions["task"]
    assert task["properties"].keys() - set(task["required"]) == {"preservation_reason", "test_changes"}
    for name in ("taskCheck", "verification"):
        check = definitions[name]
        assert set(check["properties"]["execution_kind"]["enum"]) == {"manual", "behavioral", "deterministic"}
        assert {"$ref": "#/$defs/executionKind"} in check["allOf"]
    assert definitions["executionKind"]["then"] == {"required": ["execution_kind"]}
