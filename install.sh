#!/usr/bin/env bash
set -euo pipefail

# A checkout contains the installer alongside the CLI that embeds it.
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
if [[ -f "$source_dir/src/cli/internal/release/install.sh" ]]; then
    exec bash "$source_dir/src/cli/internal/release/install.sh"
fi

installer=$(mktemp)
trap 'rm -f -- "$installer"' EXIT
curl -fsSL https://raw.githubusercontent.com/AndrMoiseev/ai-sdlc/main/src/cli/internal/release/install.sh -o "$installer"
bash "$installer"
