"""Inspect the distributed detekt JARs and their ServiceLoader declarations."""
import json
from pathlib import Path
from zipfile import ZipFile


def test_packaged_plugins_are_thin_and_registered_for_their_host_api():
    directory = Path(__file__).resolve().parents[1] / "bin"
    metadata = json.loads((directory / "plugins.json").read_bytes())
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
