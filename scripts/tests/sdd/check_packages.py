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
from urllib.parse import unquote, urlsplit

sys.dont_write_bytecode = True

from markdown_it import MarkdownIt
import yaml


ROOT = Path(__file__).resolve().parents[3]
SKILLS = ROOT / "src/skills"
PACKAGES = ("sdd-setup", "sdd-spec", "sdd-apply", "sdd-apply-legacy", "sdd-architect", "sdd-shared")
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
    if root.name in {"sdd-setup", "sdd-spec", "sdd-apply", "sdd-apply-legacy", "sdd-architect"}:
        assert meta["disable-model-invocation"] is True, entry
        policy = yaml.safe_load(read(root / "agents/openai.yaml"))["policy"]
        assert policy["allow_implicit_invocation"] is False, root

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
                # The status publisher links local JSON and the separate project report.
                if path in (root / "assets/status-indicators.md", root / "assets/status.template.md") and href == "status.json":
                    continue
                if path == root / "assets/status.template.md" and href == "$report":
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
    manifest = yaml.safe_load(read(ROOT / "packages/aisdlc-core/apm.yml"))
    assert manifest["dependencies"]["apm"].count({"path": "../../src/skills/sdd-spec"}) == 1
    entry = root / "SKILL.md"
    assert "`mise exec -- sdd interview --instructions`" in read(entry), entry
    assert json.loads(read(root / "evals/evals.json"))["skill_name"] == root.name
    interface = yaml.safe_load(read(root / "agents/openai.yaml"))["interface"]
    assert f"${root.name}" in interface["default_prompt"].split()
    profiles = json.loads(read(SKILLS.parent / "cli/internal/agent/defaults.json"))
    roles = {role for profile in profiles.values() for role in profile["roles"]
             if role.startswith("sdd-spec.")}
    role_names = re.compile(r"\bsdd-spec\.[a-z]+\b")
    assert roles == {f"{root.name}.{role}" for role in ("explorer", "reviewer", "judge")}
    assert set(role_names.findall(read(root / "references/roles.md"))) == roles
    for path in (entry, *root.glob("references/*.md"), root / "evals/evals.json"):
        assert set(role_names.findall(read(path))) <= roles, path


def check_setup(root):
    assets = root / "assets"
    catalog = json.loads(read(assets / "required-tools.json"))
    embedded = SKILLS.parent / "cli/internal/setup/assets/required-tools.json"
    assert catalog == json.loads(read(embedded)), embedded
    common = {"uv": "uv", "apm": "apm", "git": "conda:git", "scc": "github:boyter/scc",
              "rg": "ripgrep", "rga": "ripgrep-all"}
    for name, provider in common.items():
        assert catalog[name] == {"scope": "project", "request": f"{provider}@latest"}, name
    assert catalog["node"] == {"scope": "project", "request": "node", "pin": True}
    project = set(common) | {"node"}
    for platform, extra in {
        "darwin": ["limactl", "colima", "docker"],
        "linux": ["docker", "dockerd", "containerd", "runc"],
    }.items():
        selected = [name for name, tool in catalog.items() if platform in tool.get("os", [platform])]
        assert project <= set(selected), (platform, selected)
        assert [name for name in selected if name not in project] == extra, (platform, selected)
    assert {name for name, tool in catalog.items() if tool["scope"] == "system"} == {"dockerd", "containerd", "runc"}
    assert {name for name, tool in catalog.items() if tool["scope"] == "global"} == {"limactl", "colima", "docker"}
    assert all(tool["scope"] in {"system", "global", "project"} and
               (tool["scope"] == "system" or tool["request"]) for tool in catalog.values())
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


def local_skills(deps):
    return {Path(dep["path"]).name for dep in deps
            if isinstance(dep, dict) and dep.get("path", "").startswith("../../src/skills/")}


def check_apply(root):
    core = yaml.safe_load(read(ROOT / "packages/aisdlc-core/apm.yml"))
    for name in (root.name, "sdd-code-design"):
        assert core["dependencies"]["apm"].count({"path": f"../../src/skills/{name}"}) == 1, name
    interface = yaml.safe_load(read(root / "agents/openai.yaml"))["interface"]
    assert f"${root.name}" in interface["default_prompt"].split()
    assert read(root / "README.md").strip()
    assert not list(root.rglob("*.py")), root

    # The reviewer resolves this sibling from the installed skill directory,
    # irrespective of the working directory of the task being reviewed.
    design = "../sdd-code-design/SKILL.md"
    assert f"`{design}`" in read(root / "references/review.md")
    assert (root / design).is_file()


def check_apply_legacy(root):
    assert json.loads(read(root / "evals/evals.json"))["skill_name"] == root.name
    interface = yaml.safe_load(read(root / "agents/openai.yaml"))["interface"]
    assert f"${root.name}" in interface["default_prompt"].split()
    assert json.loads(read(root / "schemas/event.schema.json"))["type"] == "object"
    runner = runpy.run_path(str(root / "evals/run_refactoring_tests.py"))
    # The frozen control predates the new skill. Check its own inventory
    # independently of the current core manifest checked by check_shared.
    assert set(runner["PACKAGES"]) == {
        "sdd-shared", "sdd-setup", "sdd-architect", "sdd-spec", "sdd-apply-legacy", "sdd-code-design",
    }

    fixture = json.loads(read(root / "evals/explorer-fixtures.json"))
    assert fixture["behavioral_result"] == fixture["control"]["behavioral_result"] == "not_run"
    assert (root / "evals" / fixture["procedure"]).is_file()
    common = fixture["common"]
    check = common["check"]
    assert check["source"] == "spec.md"
    assert re.fullmatch(r"AC-[a-z][a-z0-9]*(?:-[a-z0-9]+)*-[1-9][0-9]*", common["criterion"]["id"])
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
    # Skill authoring and CLI releases can start without an installed SDD CLI.
    runtime = root / "references/runtime-setup.md"
    for entry in SKILLS.glob("sdd-*/SKILL.md"):
        name = entry.parent.name
        if name == "sdd-skill-conductor":
            assert "](references/runtime-setup.md#check-uv)" in read(entry), entry
            assert "check-uv" in anchors(entry.parent / "references/runtime-setup.md")
        if name in {"sdd-skill-conductor", "sdd-cli-release"}:
            assert "../sdd-shared/references/runtime-setup.md" not in read(entry), entry
            continue
        relative = "references" if entry.parent == root else "../sdd-shared/references"
        assert f"]({relative}/runtime-setup.md#базовые-проверки)" in read(entry), entry
    assert "базовые-проверки" in anchors(runtime)
    preflight = read(runtime).split("## Базовые проверки\n", 1)[1].split("\n## ", 1)[0]
    snippets = set(re.findall(r"`([^`\n]+)`", preflight))
    commands = {s for s in snippets if s.startswith(("mise ", "uv ", "sdd ", "apm ", "git "))}
    assert commands == {"mise ls --current --json", "mise exec -- sdd version"}, commands
    assert {"apm.lock.yaml", "packages/aisdlc-core", "resolved_ref", "sdd-v<версия>", "SKILL.md"} <= snippets
    assert snippets.isdisjoint({"resolved_commit", "deployed_file_hashes"})
    packages = ROOT / "packages"
    for bundle in ("aisdlc-core", "aisdlc-skills"):
        deps = yaml.safe_load(read(packages / bundle / "apm.yml"))["dependencies"]["apm"]
        assert {"path": "../../src/skills/sdd-shared"} in deps and {"path": "../../src/skills/sdd-setup"} in deps, bundle
        if bundle == "aisdlc-core":
            skills = local_skills(deps)
            assert skills == {*PACKAGES, "sdd-code-design"}, skills
            assert skills <= snippets, skills - snippets
    schema = json.loads(read(root / "schemas/settings.schema.json"))["properties"]
    example = json.loads(read(root / "templates/settings.example.json"))
    assert example["schema_version"] == schema["schema_version"]["const"]
    subagents = schema["subagents"]
    assert subagents["additionalProperties"] is False and set(subagents["properties"]) == {"profiles"}
    profiles = subagents["properties"]["profiles"]["propertyNames"]["enum"]
    presets = json.loads(read(SKILLS.parent / "cli/internal/agent/defaults.json"))
    assert set(profiles) == set(presets)
    assert set(example["subagents"]) == {"profiles"}
    assert set(example["subagents"]["profiles"]) <= set(profiles)

    legacy_roles = {(role, name) for name, preset in presets.items()
                    for role in preset["roles"] if role.startswith("sdd-apply-legacy.")}
    documented = set(re.findall(r"`(sdd-apply-legacy\.[\w-]+)`\s*\|\s*`([\w-]+)`",
                                read(root / "legacy/apply.md")))
    assert legacy_roles and documented == legacy_roles, documented ^ legacy_roles


def check_architect(root):
    # A published status and its guide must match what the skill tells agents to read.
    assets = SKILLS.parent / "cli/internal/architect/assets"
    for name in ("analysis-policy.json", "analysis-policy.schema.json", "audit-state.schema.json",
                 "status.template.md", "status-indicators.md"):
        assert read(root / "assets" / name) == read(assets / name), name


def check_resources(name):
    root = SKILLS / name
    check_package(root)
    checks = {"sdd-setup": check_setup, "sdd-spec": check_spec, "sdd-apply": check_apply, "sdd-apply-legacy": check_apply_legacy,
              "sdd-shared": check_shared, "sdd-architect": check_architect}
    if name in checks:
        checks[name](root)
    suites = {"sdd-apply-legacy": "test_package.py",
              "sdd-shared": "test_contract.py"}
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
