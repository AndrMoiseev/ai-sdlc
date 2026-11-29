# /// script
# requires-python = ">=3.11"
# dependencies = ["PyYAML==6.0.3", "markdown-it-py==4.0.0"]
# ///
"""Check the authored resources of one SDD skill without launching its workflow."""
import argparse
import ast
from configparser import ConfigParser
from functools import cache
import json
from pathlib import Path
import re
import runpy
import sys
from io import BytesIO
from unittest.mock import patch
from urllib.parse import unquote, urlsplit

sys.dont_write_bytecode = True

from markdown_it import MarkdownIt
import yaml


SKILLS = Path(__file__).resolve().parents[3] / "skills"
PACKAGES = ("sdd-setup", "sdd-spec", "sdd-apply", "sdd-architect", "sdd-shared")
MARKDOWN = MarkdownIt()


def read(path):
    return path.read_text(encoding="utf-8-sig")


def frontmatter(path):
    opening, metadata, body = read(path).split("---\n", 2)
    assert not opening and body.strip(), path
    return yaml.safe_load(metadata)


@cache
def markdown(path):
    return MARKDOWN.parse(read(path))


@cache
def anchors(path):
    result = set()
    tokens = markdown(path)
    for index, token in enumerate(tokens):
        if token.type == "heading_open":
            title = tokens[index + 1].content.lower()
            slug = re.sub(r"[^\w -]", "", title).replace(" ", "-")
            result.add(slug)
    return result


def check_package(root):
    entry = root / "SKILL.md"
    meta = frontmatter(entry)
    assert meta["name"] == root.name and 0 < len(meta["description"]) <= 1024, entry
    assert list(root.rglob("SKILL.md")) == [entry], entry
    if root.name != "sdd-shared":
        implicit = root.name == "sdd-apply"
        assert meta["disable-model-invocation"] is (not implicit), entry
        policy = yaml.safe_load(read(root / "agents/openai.yaml"))["policy"]
        assert policy["allow_implicit_invocation"] is implicit, root

    for path in root.rglob("*"):
        assert path.name not in {"__pycache__", ".pytest_cache", "node_modules", ".venv"}, path
        assert path.suffix != ".pyc", path
        if path.suffix == ".json":
            json.loads(read(path))
        if path.suffix != ".md":
            continue
        for token in markdown(path):
            for child in token.children or ():
                if child.type not in {"link_open", "image"}:
                    continue
                href = child.attrs.get("href", child.attrs.get("src"))
                link = urlsplit(href)
                if link.scheme or link.netloc:
                    continue
                target = (path.parent / unquote(link.path)).resolve() if link.path else path
                # The drafting flow installs discussion-decisions.md as decisions.md beside questions.md.
                if path == root / "templates/questions.md" and link.path == "decisions.md":
                    target = path.with_name("discussion-decisions.md")
                # The status publisher writes this report next to the published Markdown.
                if path in (root / "assets/status-indicators.md", root / "assets/status.template.md") and href == "status.json":
                    continue
                if path == root / "assets/status.template.md" and href == "$audit/report.md":
                    continue
                assert target.is_relative_to(SKILLS) and target.exists(), (path, href)
                if link.fragment and target.suffix == ".md":
                    assert unquote(link.fragment) in anchors(target), (path, href)

    evaluations = root / "evals/evals.json"
    if evaluations.exists():
        cases = json.loads(read(evaluations))["evals"]
        assert len({case["id"] for case in cases}) == len(cases), evaluations
        for case in cases:
            for name in case.get("files", []):
                assert (root / name).is_file(), (evaluations, name)


def check_spec(root):
    templates = root / "templates"
    schemas = json.loads(read(SKILLS / "sdd-shared/api.json"))["document_schemas"]
    expected = {"proposal", "spec", "design", "tasks", "review-report", "review-summary",
                "decisions", "questions", "state", "lens-index", "discussion-decisions",
                "explanation", "preview-handoff", "research",
                "refactoring-proposal", "refactoring-design", "refactoring-tasks"}
    assert expected <= {path.stem for path in templates.glob("*.md")}
    records = {}
    for path in templates.glob("*.md"):
        if path.stem == "lens-index":
            assert frontmatter(path) == {"schema_version": 1, "lenses": []}
        elif read(path).startswith("---\n"):
            meta = frontmatter(path)
            versions = schemas[meta.get("work_kind", "change")][meta["document_type"]]
            assert meta["schema_version"] in versions, path
        records[path.stem] = [yaml.safe_load(t.content) for t in markdown(path)
                              if t.type == "fence" and t.info == "yaml"]
    requirement, acceptance = records["spec"]
    assert acceptance["requirement"] == requirement["id"]
    task, = records["tasks"]
    assert task["covers"] == task["verification"][0]["criteria"] == [acceptance["id"]]
    state = yaml.safe_load(read(templates / "state.yaml"))
    assert state["schema_version"] in schemas["change"]["state"]
    assert state["phase"] and state["approval_refs"] == []
    tasks = [record for record in records["refactoring-tasks"] if record.get("sdd_record") == "task"]
    criteria = {r["id"] for r in records["refactoring-design"] if r["sdd_record"] == "criterion"}
    for task in tasks:
        assert set(task["contributes_to"] + task["preserves"]) <= criteria, task["id"]
    task_ids = {task["id"] for task in tasks}
    assert tasks and all(set(task["depends_on"]) <= task_ids for task in tasks)
    assert tasks and all(task["verification"] for task in tasks)
    fixture = json.loads(read(root / "evals/fixtures/explorer.json"))
    assert [case["exit_code"] for case in fixture["check_cases"]] == [0, 1, 2, None]
    assert all(cid in read(root / "evals/manual.md") for cid in fixture["criteria"])


def check_setup(root):
    assets = root / "assets"
    updater = runpy.run_path(str(assets / "update_sdd.py"))
    release_version = updater["release_version"]
    release = {"tag_name": "sdd-v1.2.3", "draft": False, "prerelease": False,
               "assets": [{"name": "sdd-windows-arm64.zip", "state": "uploaded"}]}
    assert release_version(release, "Windows", "ARM64") == "1.2.3"
    for override in ({"draft": True}, {"prerelease": True}, {"tag_name": "sdd-v1.2.3-rc.1"}, {"assets": []}):
        try:
            release_version(release | override, "Windows", "ARM64")
        except ValueError:
            continue
        raise AssertionError(f"Accepted unusable SDD release: {override}")
    # Exercise the task without updating an installation or contacting GitHub.
    with (patch.dict(updater["main"].__globals__, {"urlopen": lambda *a, **kw: BytesIO(json.dumps(release).encode())}),
          patch("platform.system", return_value="Windows"), patch("platform.machine", return_value="ARM64"),
          patch.object(sys, "argv", ["update_sdd.py", "packages/aisdlc-core", "--target", "codex"]),
          patch("subprocess.run") as run, patch("subprocess.check_output", return_value="1.2.3\n") as which):
        updater["main"]()
        assert [call.args[0] for call in run.call_args_list] == [
            ["apm", "install", "--trust-bin", "--force", "AndrMoiseev/ai-sdlc/packages/aisdlc-core#sdd-v1.2.3",
             "--target", "codex"],
            ["apm", "prune"],
            ["mise", "use", "--pin", "github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]@1.2.3"],
        ]
        which.assert_called_once_with(["mise", "which", "--version", "sdd"], shell=False, text=True)
    common = yaml.safe_load(read(assets / "detekt.yml"))
    for major, unused in [(1, "UnusedImports"), (2, "UnusedImport")]:
        style = common["style"] | yaml.safe_load(read(assets / f"detekt-{major}.yml"))["style"]
        for rule in (unused, "ModifierOrder", "NewLineAtEndOfFile", "ExpressionBodySyntax",
                     "BracesOnIfStatements", "BracesOnWhenStatements", "MandatoryBracesLoops",
                     "NoTabs", "TrailingWhitespace", "OptionalUnit", "MaxLineLength"):
            assert style[rule]["active"] is False, rule
        assert style["WildcardImport"]["active"] is True
    assert common["empty-blocks"]["EmptyClassBlock"]["active"] is False
    profile = ConfigParser(interpolation=None)
    profile.read_string(read(assets / "ktlint-1.8.0.editorconfig"))
    kotlin = profile["*.{kt,kts}"]
    assert kotlin["ktlint_code_style"] == "ktlint_official"
    assert kotlin["indent_size"] == "4" and kotlin["max_line_length"] == "140"
    assert kotlin["ktlint_standard"] == kotlin["ktlint_experimental"] == "disabled"
    assert kotlin["ktlint_standard_no-unit-return"] == "disabled"
    for rule in ("indent", "op-spacing", "expression-operand-wrapping", "function-expression-body",
                 "if-else-bracing", "multiline-if-else", "multiline-loop", "no-empty-class-body",
                 "no-single-line-block-comment", "no-unused-imports", "string-template",
                 "unnecessary-parentheses-before-trailing-lambda", "when-entry-bracing", "max-line-length"):
        assert kotlin[f"ktlint_standard_{rule}"] == "enabled", rule


def check_apply(root):
    assert json.loads(read(root / "schemas/event.schema.json"))["type"] == "object"
    fixture = json.loads(read(root / "evals/explorer-fixtures.json"))
    assert fixture["behavioral_result"] == fixture["control"]["behavioral_result"] == "not_run"
    assert (root / "evals" / fixture["procedure"]).is_file()
    common = fixture["common"]
    check = common["check"]
    assert check["criteria"] == [common["criterion"]["id"]]
    cases = {case["id"]: case for case in json.loads(read(root / "evals/evals.json"))["evals"]}
    assert {c["name"] for c in fixture["cases"]} == {"ordinary-success", "verbose-failure", "mandatory-skip"}
    for case in fixture["cases"]:
        assert case["prompt"] == cases[case["eval_id"]]["prompt"]
        assert cases[case["eval_id"]]["files"] == []
        sources = common["sources"] | case["sources"]
        assert check["location"] in sources and check["location"] in check["run"]["command"]
        for name, source in sources.items():
            ast.parse(source, filename=name)


def check_shared(root):
    # Authoring uses uv directly. The other SDD workflows verify their shared CLI.
    runtime = root / "references/runtime-setup.md"
    for entry in SKILLS.glob("sdd-*/SKILL.md"):
        if entry.parent.name == "sdd-skill-conductor":
            assert "](references/runtime-setup.md#check-uv)" in read(entry), entry
            assert "check-uv" in anchors(entry.parent / "references/runtime-setup.md")
            assert "../sdd-shared/references/runtime-setup.md" not in read(entry), entry
            continue
        relative = "references" if entry.parent == root else "../sdd-shared/references"
        assert f"]({relative}/runtime-setup.md#базовые-проверки)" in read(entry), entry
    assert "базовые-проверки" in anchors(runtime)
    packages = SKILLS.parent / "packages"
    for bundle in ("aisdlc-core", "aisdlc-skills"):
        deps = yaml.safe_load(read(packages / bundle / "apm.yml"))["dependencies"]["apm"]
        assert {"path": "../../skills/sdd-shared"} in deps and {"path": "../../skills/sdd-setup"} in deps, bundle
    schema = json.loads(read(root / "schemas/settings.schema.json"))["properties"]
    example = json.loads(read(root / "templates/settings.example.json"))
    assert example["schema_version"] == schema["schema_version"]["const"]
    roles = schema["subagents"]["properties"]["roles"]["propertyNames"]["enum"]
    assert set(example["subagents"]["roles"]) == set(roles)


def check_resources(name):
    root = SKILLS / name
    check_package(root)
    checks = {"sdd-setup": check_setup, "sdd-spec": check_spec, "sdd-apply": check_apply,
              "sdd-shared": check_shared}
    if name in checks:
        checks[name](root)
    suites = {"sdd-spec": "test_package_contract.py", "sdd-apply": "test_package.py",
              "sdd-shared": "test_contract.py", "sdd-architect": "test_detekt_plugin.py"}
    if name in suites:
        for label, test in runpy.run_path(str(root / "tests" / suites[name])).items():
            if label.startswith("test_"):
                test()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("skill", choices=PACKAGES)
    name = parser.parse_args().skill
    check_resources(name)
    print(f"{name}: package resources OK")
