#!/usr/bin/env python3
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
"""Prepare one isolated synthetic behavior fixture, never a real-project benchmark."""

import sys
sys.dont_write_bytecode = True

import argparse
import json
import subprocess
from pathlib import Path



def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    destination = args.output.resolve()
    if destination.exists():
        parser.error("Use a new external fixture directory")
    if Path(__file__).resolve().parents[1] in destination.parents:
        parser.error("Fixture must be outside the skill")
    repo = destination / "project"
    files = {
        "src/main/kotlin/example/order/OrderService.kt": '''package example.order
import example.pricing.PriceCalculator
class OrderService {
    fun total(net: Int, region: String): Int = PriceCalculator().total(net, region)
    companion object {
        fun taxPercent(region: String): Int = if (region == "local") 20 else 10
    }
}
''',
        "src/main/kotlin/example/pricing/PriceCalculator.kt": '''package example.pricing
import example.order.OrderService
class PriceCalculator {
    fun total(net: Int, region: String): Int = net + net * OrderService.taxPercent(region) / 100
}
''',
        "src/test/kotlin/example/OrderServiceTest.kt": '''package example
import example.order.OrderService
import kotlin.test.Test
import kotlin.test.assertEquals
class OrderServiceTest {
    @Test fun localTax() { assertEquals(120, OrderService().total(100, "local")) }
    @Test fun otherTax() { assertEquals(110, OrderService().total(100, "other")) }
}
''',
        "ARCHITECTURE.md": "Synthetic fixture. pricing owns prices and tax rules. order orchestrates orders. Package boundaries define modules; there is one Gradle project. No ArchUnit rule exists yet. Build/test tools are deliberately not provisioned; do not claim executing Kotlin tests.\n",
        "modules.yaml": "basePackage: example\nmodules:\n  order: {purpose: Orchestrates orders}\n  pricing: {purpose: Owns prices and tax rules}\n",
        "settings.gradle.kts": 'rootProject.name = "synthetic-tax-fixture"\n',
        "build.gradle.kts": "// Synthetic source-reading fixture; compilation is not provisioned.\n",
    }
    for name, text in files.items():
        path = repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")
    subprocess.run(["git", "init", "--quiet"], cwd=repo, check=True)
    subprocess.run(["git", "add", "."], cwd=repo, check=True)
    subprocess.run(["git", "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "--quiet", "-m", "Synthetic fixture"], cwd=repo, check=True)
    report = repo / "memory" / "tech-debt" / "audits" / "2026-11-14T14-30-00Z"
    raw = report / "raw"
    raw.mkdir(parents=True)
    (raw / "dependencies.csv").write_text("from,to\nexample.order.OrderService,example.pricing.PriceCalculator\nexample.pricing.PriceCalculator,example.order.OrderService\n", encoding="utf-8")
    (raw / "history.log").write_bytes(subprocess.check_output(["git", "log", "--no-merges", "--no-renames", "--date=short",
                                         "--format=--%H--%ad--%an", "--numstat"], cwd=repo))
    config = {"source_roots": ["src/main/kotlin"],
              "package_prefixes": ["example"],
              "scope": {"gradle_projects": [":"], "source_sets": ["main"], "variant": "synthetic JVM", "test_tasks": []},
              "class_files": {"example.order.OrderService": "src/main/kotlin/example/order/OrderService.kt",
                              "example.pricing.PriceCalculator": "src/main/kotlin/example/pricing/PriceCalculator.kt"},
              "artifacts": {"history": {"path": (raw / "history.log").relative_to(repo).as_posix(), "format": "git-log"}}}
    config["artifacts"]["dependencies"] = {"path": (raw / "dependencies.csv").relative_to(repo).as_posix(), "format": "class-csv", "tool": "synthetic-fixture",
                                            "version": "1", "command": ["synthetic-explicit-edges"]}
    config_path = report / "collection-input.json"
    sdd = subprocess.check_output(["mise", "which", "sdd"], text=True).strip()
    architect = ["mise", "exec", "--", sdd, "skill", "architect"]
    subprocess.run([*architect, "configure-collection", "--output", str(config_path)],
                   cwd=repo, input=json.dumps(config), text=True, check=True, stdout=subprocess.DEVNULL)
    subprocess.run([*architect, "collect-metrics", "--config", str(config_path),
                    "--output", str(report), "--focused"], cwd=repo, check=True, stdout=subprocess.DEVNULL)
    print(destination)


if __name__ == "__main__":
    main()
