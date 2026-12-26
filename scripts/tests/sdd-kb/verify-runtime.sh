#!/usr/bin/env bash
# Exercise uv's cache and lock handling from real consumer directories.
set -euo pipefail

source_dir=$(cd "$(dirname "$0")/../../../src/skills/sdd-kb" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/sdd-kb-runtime.XXXXXXXX")
printf 'Runtime workspace: %s\n' "$work"
python=$(uv python find --system --no-managed-python '>=3.10')
installed="$work/installed/.agents/skills/sdd-kb"
mkdir -p "$work/bare" "$work/conflict" "$(dirname "$installed")"
cp -R "$source_dir" "$installed"
cat > "$work/conflict/pyproject.toml" <<'TOML'
[project]
name = "conflicting-consumer"
version = "0.0.0"
requires-python = ">=3.10"
dependencies = ["sdd-kb-nonexistent-dependency==0.0.0"]
TOML
source_script="$source_dir/scripts/gitmark.py"
installed_script="$installed/scripts/gitmark.py"
cp "$source_script.lock" "$work/original.lock"
cp "$work/conflict/pyproject.toml" "$work/original.toml"

run_version() {
    local directory=$1 script=$2
    shift 2
    (cd "$directory" && uv run --python "$python" --cache-dir "$work/cache" "$@" --locked --script "$script" version)
}

if run_version "$work/bare" "$source_script" --offline; then
    echo 'Unexpected success with an empty offline cache' >&2
    exit 1
fi
run_version "$work/bare" "$source_script"
run_version "$work/bare" "$source_script" --offline
run_version "$work/bare" "$installed_script" --offline
run_version "$work/conflict" "$installed_script" --offline

sed 's/PyYAML==6.0.3/PyYAML==6.0.2/' "$source_script" > "$installed_script"
if run_version "$work/bare" "$installed_script" > "$work/stale-lock.log" 2>&1; then
    echo 'Unexpected success with a stale lockfile' >&2
    exit 1
fi
grep -E 'lockfile.*needs to be updated' "$work/stale-lock.log"
cmp "$work/original.lock" "$source_script.lock"
cmp "$work/original.lock" "$installed_script.lock"
cmp "$work/original.toml" "$work/conflict/pyproject.toml"
[[ -z $(find "$work/bare" -mindepth 1 -print -quit) ]]
[[ -z $(find "$work/conflict" -mindepth 1 ! -name pyproject.toml -print -quit) ]]
[[ -z $(find "$source_dir" "$installed" \( -name __pycache__ -o -name .venv -o -name .gitmark \
    -o -name .pytest_cache -o -name '*.pyc' -o -name '*.db' -o -name '*.html' \) -print -quit) ]]
echo 'sdd-kb runtime checks passed'
