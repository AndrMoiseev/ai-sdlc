# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
"""Update project-scoped SDD packages and their mise-managed CLI to one release."""

import argparse
import json
import platform
import re
import subprocess
import sys
from urllib.request import Request, urlopen

sys.dont_write_bytecode = True

REPOSITORY = "AndrMoiseev/ai-sdlc"


def release_version(release, system, machine):
    tag = release["tag_name"]
    if release["draft"] or release["prerelease"] or not re.fullmatch(r"sdd-v\d+\.\d+\.\d+", tag):
        raise ValueError(f"Expected a published stable SDD release, got {tag!r}")
    targets = {"Windows": ("windows", "zip"), "Darwin": ("darwin", "tar.gz")}
    arches = {"amd64": "amd64", "x86_64": "amd64", "arm64": "arm64", "aarch64": "arm64"}
    arch = arches.get(machine.lower())
    if system not in targets or arch is None:
        raise ValueError(f"No SDD release target for {system} {machine}")
    os_name, extension = targets[system]
    archive = f"sdd-{os_name}-{arch}.{extension}"
    if archive not in {asset["name"] for asset in release["assets"] if asset["state"] == "uploaded"}:
        raise ValueError(f"Missing {archive} in {tag}")
    return tag.removeprefix("sdd-v")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packages", nargs="+", help="Existing package paths inside the ai-sdlc repository")
    parser.add_argument("--target", help="Existing comma-separated APM deployment targets")
    args = parser.parse_args()
    request = Request(f"https://api.github.com/repos/{REPOSITORY}/releases/latest",
                      headers={"Accept": "application/vnd.github+json", "User-Agent": "sdd-setup"})
    with urlopen(request, timeout=30) as response:
        version = release_version(json.load(response), platform.system(), platform.machine())
    tag = f"sdd-v{version}"
    print(f"Updating skills and CLI to {tag}", flush=True)
    packages = [f"{REPOSITORY}/{path}#{tag}" for path in args.packages]
    targets = ["--target", args.target] if args.target else []
    subprocess.run(["apm", "install", "--trust-bin", "--force", *packages, *targets], shell=False, check=True)
    subprocess.run(["apm", "prune"], shell=False, check=True)
    tool = f"github:{REPOSITORY}[version_prefix=sdd-v]@{version}"
    subprocess.run(["mise", "use", "--pin", tool], shell=False, check=True)
    active = subprocess.check_output(["mise", "which", "--version", "sdd"], shell=False, text=True).strip()
    if active != version:
        raise ValueError(f"mise selected {active!r}, expected {version!r}")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
