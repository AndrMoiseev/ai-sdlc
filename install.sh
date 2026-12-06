#!/usr/bin/env bash
set -euo pipefail

die() { printf '%s\n' "$*" >&2; exit 1; }

repo=AndrMoiseev/ai-sdlc
project=$(pwd -P)
command -v git >/dev/null || die "Git is required to locate the project root."
root=$(git rev-parse --show-toplevel 2>/dev/null) ||
    die "Open the root of a Git working tree and run the installer again."
[[ $project == "$(cd -- "$root" && pwd -P)" ]] ||
    die "Run the installer from the root of the Git working tree: $root"
[[ -w "$project" ]] || die "You need write access to $project"
[[ -z ${SUDO_USER:-} ]] || die "Run the installer as your own user without sudo."
case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) die "SDD supports Linux and macOS." ;;
esac
case $(uname -m) in
    x86_64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) die "No SDD build is available for $(uname -m)." ;;
esac
command -v curl >/dev/null || die "curl is required for installation."

tmp=$(mktemp -d "${TMPDIR:-/tmp}/sdd-install.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
asset=sdd-$os-$arch.tar.gz
# The publisher uses X.Y.Z for stable releases and X.Y.Z-rc.N for candidates.
# Git version sorting puts rc.10 after rc.2 and the final release after both.
git -c versionsort.suffix=-rc. ls-remote --tags --refs --sort=-v:refname \
    "https://github.com/$repo.git" 'refs/tags/sdd-v*' > "$tmp/tags"
stable=
preview=
while read -r commit ref; do
    candidate=${ref#refs/tags/}
    [[ $candidate =~ ^sdd-v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[1-9][0-9]*)?$ ]] || continue
    if [[ -n $preview && $candidate == *-rc.* ]]; then continue; fi
    # Tags can exist before publication, or lack a build for this platform.
    status=$(curl -sSLI -o /dev/null -w '%{http_code}' \
        "https://github.com/$repo/releases/download/$candidate/$asset")
    case $status in
        200) ;;
        404) continue ;;
        *) die "Could not check $asset for $candidate (HTTP $status)." ;;
    esac
    if [[ -z $preview ]]; then preview=$candidate; fi
    if [[ $candidate != *-rc.* ]]; then stable=$candidate; break; fi
done < "$tmp/tags"
[[ -n $preview ]] || die "No published SDD release contains $asset."

printf 'Which SDD release would you like to install?\n  1) Latest stable release (%s)\n  2) Latest release, including prereleases (%s)\n' "${stable:-unavailable}" "$preview"
while :; do
    read -r -p 'Release channel [1]: ' answer || die "Selection interrupted."
    case ${answer:-1} in
        1) if [[ -n $stable ]]; then tag=$stable; break; fi ;;
        2) tag=$preview; break ;;
    esac
    echo 'Select an available release channel.'
done

printf 'Which agents should receive the SDD skills?\n  1) Codex\n  2) Claude Code\n  3) Both\n'
while :; do
    read -r -p 'Agents [1-3]: ' answer || die "Selection interrupted."
    case $answer in
        1) targets=codex; break ;;
        2) targets=claude; break ;;
        3) targets=codex,claude; break ;;
    esac
done

mise=$(command -v mise || true)
if [[ -z $mise && -x "$HOME/.local/bin/mise" ]]; then mise="$HOME/.local/bin/mise"; fi
global_bin() {
    local path
    path=$("$mise" -C "$tmp" which "$1") && "$path" --version >/dev/null && printf '%s\n' "$path"
}

missing=()
if [[ -n $mise ]]; then
    "$mise" --version >/dev/null
    for tool in uv apm; do
        global_bin "$tool" >/dev/null 2>&1 || missing+=("$tool")
    done
else
    missing=(mise uv apm)
fi
printf '\nProject: %s\nRelease: %s\nAgents: %s\nTools to install for your user account: %s\n' \
    "$project" "$tag" "$targets" "${missing[*]:-none}"
read -r -p 'Continue? [y/N] ' answer || die "Installation interrupted."
case $answer in [yY]|[yY][eE][sS]) ;; *) echo 'Installation canceled.'; exit 0 ;; esac

if [[ -z $mise ]]; then
    mise="$HOME/.local/bin/mise"
    curl -fsSL https://mise.run -o "$tmp/install-mise"
    MISE_INSTALL_PATH="$mise" sh "$tmp/install-mise"
fi
mise_dir=$(dirname "$mise")
case ":$PATH:" in
    *":$mise_dir:"*) ;;
    *)
        shell_name=${SHELL:-}
        shell_name=${shell_name##*/}
        case ${shell_name:-$os} in
            zsh|darwin) profile='${ZDOTDIR:-$HOME}/.zshrc' ;;
            bash|linux) profile='$HOME/.bashrc' ;;
            *) profile= ;;
        esac
        echo "Add $mise_dir to PATH so your agent can find mise."
        if [[ -n $profile ]]; then
            echo "Run these commands in the terminal you use to start your agent:"
            printf '  echo %s >> "%s"\n' "'export PATH=\"\$HOME/.local/bin:\$PATH\"'" "$profile"
            printf '  export PATH="$HOME/.local/bin:$PATH"\n'
        fi ;;
esac
export PATH="$(dirname "$mise"):$PATH"
for tool in uv apm; do
    if ! global_bin "$tool" >/dev/null 2>&1; then
        "$mise" -C "$tmp" use --global "$tool@latest"
    fi
    global_bin "$tool" >/dev/null
done
apm=$(global_bin apm)
version=${tag#sdd-v}
options=version_prefix=sdd-v
if [[ $version == *-rc.* ]]; then options+=,prerelease=true; fi
"$mise" use --path "$project" --pin "github:$repo[$options]@$version"
if [[ ! -e apm.yml && ! -e apm.yaml ]]; then
    "$apm" init -y --target "$targets"
fi
"$apm" install "$repo/packages/aisdlc-core#$tag" --target "$targets" --trust-bin

actual=$("$mise" which --version sdd)
[[ $actual == "$version" ]] || die "Expected SDD CLI $version, found $actual."
"$mise" exec -- sdd --help >/dev/null
[[ -s apm.lock.yaml ]] || die "APM did not write $project/apm.lock.yaml."
awk -v tag="$tag" '
    function matched() {return repo && core && pinned}
    /^- repo_url:/ {
        if (matched()) found=1
        repo=(tolower($3) == "andrmoiseev/ai-sdlc")
        core=pinned=0
    }
    /^  virtual_path:/ {core=($2 == "packages/aisdlc-core")}
    /^  resolved_ref:/ {pinned=($2 == tag)}
    END {exit !(found || matched())}
' apm.lock.yaml || die "APM did not record packages/aisdlc-core at $tag in $project/apm.lock.yaml."
for target in ${targets//,/ }; do
    case $target in
        codex) dir=.agents ;;
        claude) dir=.claude ;;
    esac
    [[ -s "$dir/skills/sdd-setup/SKILL.md" ]] || die "Missing file: $project/$dir/skills/sdd-setup/SKILL.md."
done
echo "SDD $version is installed. Open the project in a new agent session."
if [[ $targets == *codex* ]]; then echo 'In Codex, run $sdd-setup.'; fi
if [[ $targets == *claude* ]]; then echo 'In Claude Code, run /sdd-setup.'; fi
