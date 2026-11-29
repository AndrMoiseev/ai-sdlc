# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from zipfile import ZipFile

BIN = Path(__file__).resolve().parents[2] / "cli/internal/architect/assets"
METADATA = json.loads((BIN / "detekt-plugins.json").read_bytes())


def plugin_report(sources, root, java, jar, version):
    # Developer ABI fixture. The CLI loads these adapters through the project Gradle Wrapper.
    manifest = root / "sources.txt"
    manifest.write_text("\n".join(sources), encoding="utf-8")
    output = root / "measurements.json"
    sarif = root / "detekt.sarif"
    config = root / "detekt.yml"
    config.write_text("complexity:\n  active: true\n  LongParameterList:\n    active: true\n", encoding="utf-8")
    separator = "," if version.startswith("1.") else os.pathsep
    plugin = BIN / METADATA["adapters"][version.split(".")[0]]["jar"]
    command = [java, f"-Dsdd.architect.repository={root}",
               f"-Dsdd.architect.sourceManifest={manifest}", f"-Dsdd.architect.detekt.version={version}",
               "-jar", jar, "--input", separator.join(str(root / name) for name in sources),
               "--plugins", str(plugin), "--config", str(config), "--report", f"sarif:{sarif}",
               "--report", f"sdd-architect-measurements:{output}"]
    result = subprocess.run(command, cwd=root, capture_output=True, timeout=60)
    if result.returncode:
        raise ValueError((result.stderr + result.stdout).decode("utf-8", errors="replace"))
    if not json.loads(sarif.read_bytes())["runs"]:
        raise AssertionError("The project detekt run must also produce a SARIF report")
    return json.loads(output.read_bytes())


class PluginIntegrationTests(unittest.TestCase):
    def test_packaged_plugins_are_thin_and_registered_for_their_host_api(self):
        directory = BIN
        metadata = METADATA
        assert set(metadata["adapters"]) == {"1", "2"}
        for major, adapter in metadata["adapters"].items():
            with ZipFile(directory / adapter["jar"]) as archive:
                names = archive.namelist()
                assert any(name.endswith("KotlinMeasurements.class") for name in names)
                assert not any(name.startswith(("kotlin/", "org/jetbrains/", "com/intellij/", "dev/detekt/",
                                               "io/gitlab/")) for name in names)
                api = "io.gitlab.arturbosch.detekt.api" if major == "1" else "dev.detekt.api"
                for interface in ("FileProcessListener", "OutputReport"):
                    providers = archive.read(f"META-INF/services/{api}.{interface}").decode().splitlines()
                    assert providers and all(p.replace(".", "/") + ".class" in names for p in providers)

    def test_both_host_apis_complete_population_and_new_context_parameter_syntax(self):
        # Risk: only actual detekt runs detect SPI/classloader/PSI ABI failures and the original
        # context-parameter parse failure. Two hosts are necessary; rule combinations stay unit tests.
        java = os.environ.get("ARCHITECT_TEST_JAVA")
        self.assertTrue(java, "Set ARCHITECT_TEST_JAVA to JDK 17+")
        for major in ("1", "2"):
            jar = os.environ.get(f"ARCHITECT_TEST_DETEKT{major}_JAR")
            self.assertTrue(jar, f"Set ARCHITECT_TEST_DETEKT{major}_JAR")
            with self.subTest(major=major), tempfile.TemporaryDirectory(prefix="architect plugin space-") as directory:
                root = Path(directory)
                code = '''package example
import kotlin.math.abs
@Suppress("CognitiveComplexMethod")
fun zero() = 0
fun outer(x: Int): Int {
    fun inner(y: Int) = if (y > 0) y else 0
    return inner(x)
}
class A { fun value() = "λ😀" }
'''
                code += ("context(String)\nfun contextual() = 1\n" if major == "1" else
                         "context(_: String)\nfun contextual() = 1\ncontext(value: String)\nfun namedContext() = value.length\n")
                (root / "A.kt").write_bytes(code.replace("\n", "\r\n").encode("utf-8"))
                (root / "Empty.kt").write_text("// no functions\n", encoding="utf-8")
                sources = ["A.kt", "Empty.kt"]
                version = METADATA["adapters"][major]["minimum_version"]
                value = plugin_report(sources, root, java, jar, version)
                files = {row["file"]: row for row in value["files"]}
                self.assertCountEqual([row["file"] for row in value["files"]], sources)
                self.assertIs(value["complete"], True)
                self.assertEqual(value["measurement_profile"], METADATA["measurement_profile"])
                self.assertEqual(value["tool_version"], version)
                self.assertEqual(value["plugin_version"], METADATA["plugin_version"])
                self.assertTrue(value["parser_version"])
                self.assertEqual(files["Empty.kt"]["tokens"], [])
                row = files["A.kt"]
                functions = {function["signature"]: function for function in row["functions"]}
                self.assertEqual(functions["zero()"]["cognitive_complexity"], 0)
                self.assertEqual(functions["inner(Int)"]["cognitive_complexity"], 2)
                self.assertEqual(sum(function["nested"] for function in functions.values()), 1)
                self.assertIn("contextual()", functions)
                if major == "2":
                    self.assertIn("namedContext()", functions)
                self.assertTrue(any(container["kind"] == "class" for container in row["containers"]))
                self.assertFalse(any(token["text"] in {"package", "import"} for token in row["tokens"]))
                encoded = code.encode("utf-16-le")
                for token in row["tokens"]:
                    self.assertEqual(encoded[token["start"] * 2:token["end"] * 2].decode("utf-16-le"), token["text"])
                # A successful host invocation above isolates this failure to malformed input;
                # the processor must not turn parser recovery into a complete measurement report.
                (root / "Broken.kt").write_text("fun broken( {", encoding="utf-8")
                with self.assertRaisesRegex(ValueError, "invalid Kotlin syntax"):
                    plugin_report(["Broken.kt"], root, java, jar, version)


if __name__ == "__main__":
    unittest.main()
