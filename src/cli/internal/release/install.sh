#!/usr/bin/env bash
set -euo pipefail

die() { printf '%s\n' "$*" >&2; exit 1; }

repo=AndrMoiseev/ai-sdlc
mode=${1:-install}
project=$(pwd -P)
command -v git >/dev/null || die "Git is required to locate the project root."
root=$(git rev-parse --show-toplevel 2>/dev/null) ||
    die "Open the root of a Git working tree and run the installer again."
[[ $project == "$(cd -- "$root" && pwd -P)" ]] ||
    die "Run the installer from the root of the Git working tree: $root"
if [[ $mode != check ]]; then
    [[ -w "$project" ]] || die "You need write access to $project"
fi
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
tag_pattern='^sdd-v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[1-9][0-9]*)?$'
if [[ $mode == update ]]; then
    tag=$3
    targets=$4
    [[ $tag =~ $tag_pattern ]] || die "Invalid SDD release tag: $tag"
    case $targets in codex|claude|codex,claude|claude,codex) ;; *) die "Invalid agent targets: $targets" ;; esac
    curl -fsSLI -o /dev/null "https://github.com/$repo/releases/download/$tag/$asset"
else
    # The publisher uses X.Y.Z for stable releases and X.Y.Z-rc.N for candidates.
    # Git version sorting puts rc.10 after rc.2 and the final release after both.
    git -c versionsort.suffix=-rc. ls-remote --tags --refs --sort=-v:refname \
        "https://github.com/$repo.git" 'refs/tags/sdd-v*' > "$tmp/tags"
    stable=
    preview=
    while read -r commit ref; do
        candidate=${ref#refs/tags/}
        [[ $candidate =~ $tag_pattern ]] || continue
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

    # Compare the numeric release components. A final release follows its RCs.
    newer_tag() {
        local offered=$1 installed=$2
        [[ $offered =~ $tag_pattern ]] || return 1
        awk -v a="${offered#sdd-v}" -v b="$installed" 'BEGIN {
            na=split(a, x, /[.-]/); nb=split(b, y, /[.-]/)
            for (i=1; i<=3; i++) if (x[i]+0 != y[i]+0) exit !(x[i]+0 > y[i]+0)
            if (na != nb) exit !(na == 3)
            exit !(x[5]+0 > y[5]+0)
        }'
    }
    if [[ $mode == check ]]; then
        printf 'installed=%s\nstable=%s\npreview=%s\n' "$2" "$stable" "$preview"
        if [[ sdd-v$2 =~ $tag_pattern ]]; then
            if newer_tag "$stable" "$2"; then printf 'update=%s\n' "$stable"; fi
            if [[ $preview != "$stable" ]] && newer_tag "$preview" "$2"; then printf 'update=%s\n' "$preview"; fi
        else
            die "Cannot compare a non-release CLI version: $2"
        fi
        exit 0
    fi
    printf 'Which SDD release would you like to install?\n  1) Latest stable release (%s)\n  2) Latest release, including prereleases (%s)\n' "${stable:-unavailable}" "$preview"
    while :; do
        read -r -p 'Release channel [1]: ' answer || die "Selection interrupted."
        case ${answer:-1} in
            1) if [[ -n $stable ]]; then tag=$stable; break; fi ;;
            2) tag=$preview; break ;;
        esac
        echo 'Select an available release channel.'
    done

    if [[ -f .agents/skills/sdd-setup/SKILL.md ]]; then
        printf "Existing SDD skills in .agents/skills can be updated to %s.\n" "$tag"
    fi
    printf 'Which agents should SDD configure?\n  1) Codex\n  2) Claude Code\n  3) Both\n'
    while :; do
        read -r -p 'Agents [1-3]: ' answer || die "Selection interrupted."
        case $answer in
            1) targets=codex; break ;;
            2) targets=claude; break ;;
            3) targets=codex,claude; break ;;
        esac
    done

fi

[[ ! -L .agents && ! -L .agents/skills ]] ||
    die "SDD needs a project directory at .agents/skills, not a symlink."
if [[ $targets == *claude* && -L .claude ]]; then
    die "Cannot replace .claude/skills through a symlinked .claude directory."
fi

claude_link_ready() {
    [[ -L .claude/skills && $(readlink .claude/skills) == ../.agents/skills ]]
}

link_claude_skills() {
    [[ ! -L .claude ]] || die "Cannot change skills through a symlinked .claude directory."
    claude_link_ready && return 0
    mkdir -p .claude
    if [[ -L .claude/skills ]]; then
        echo "Warning: replacing the existing .claude/skills symlink." >&2
        rm -f -- .claude/skills
    elif [[ -d .claude/skills ]]; then
        [[ ! .claude/skills -ef .agents/skills ]] || die "Refusing to remove the shared skills directory."
        echo "Warning: removing .claude/skills and all its contents to link the shared skills." >&2
        rm -rf -- .claude/skills
    fi
    ln -s ../.agents/skills .claude/skills
}

mise=$(command -v mise || true)
if [[ -z $mise && -x "$HOME/.local/bin/mise" ]]; then mise="$HOME/.local/bin/mise"; fi
export MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false
project_request() {
    local source
    source=$("$mise" tool "$1" --config-source) || return 1
    if [[ $source == "~/"* ]]; then source="$HOME/${source:2}"; fi
    [[ $source == "$project/"* && $("$mise" tool "$1" --requested) == latest ]]
}

project_bin() {
    local path version output
    project_request "$1" || return 1
    path=$("$mise" which "$1") || return 1
    [[ $path == /* && -x $path && $("$mise" which --plugin "$1") == "$1" ]] || return 1
    version=$("$mise" which --version "$1") || return 1
    output=$("$mise" exec -- "$path" --version) || return 1
    [[ -n $version && $output == *"$version"* ]] && printf '%s\n' "$path"
}

if [[ $mode == install ]]; then
    missing=()
    if [[ -n $mise ]]; then
        "$mise" --version >/dev/null
        project_bin uv >/dev/null 2>&1 || missing+=(uv@latest)
    else
        missing=(uv@latest)
    fi
    printf '\nProject: %s\nRelease: %s\nAgents: %s\nProject tools to configure or install: %s\n' \
        "$project" "$tag" "$targets" "${missing[*]:-none}"
    echo "Project skills: .agents/skills"
    echo "SDD replaces bundled skills and conflicting paths, and removes retired bundled skills."
    if [[ $targets == *claude* ]]; then
        echo "Claude Code: .claude/skills -> ../.agents/skills"
        if [[ -d .claude/skills && ! -L .claude/skills ]]; then
            echo "Warning: the existing .claude/skills directory and ALL its contents will be deleted." >&2
        fi
    fi
    if [[ $targets == *codex* ]]; then
        echo "Project hooks: .codex/hooks.json will run 'mise exec -- sdd hook codex' for SDD process metrics."
    fi
    if [[ -z $mise ]]; then echo "Install mise for your user account."; fi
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
    for request in "${missing[@]:-}"; do
        [[ -n $request ]] || continue
        tool=${request%@latest}
        if project_request "$tool"; then
            "$mise" install "$tool"
        else
            "$mise" use --path "$project" --fuzzy "$request"
        fi
    done
    project_bin uv >/dev/null || die "Could not run project uv through mise."
fi
version=${tag#sdd-v}
options=version_prefix=sdd-v
if [[ $version == *-rc.* ]]; then options+=,prerelease=true; fi
"$mise" use --path "$project" --pin "github:$repo[$options]@$version"
actual=$("$mise" which --version sdd)
[[ $actual == "$version" ]] || die "Expected SDD CLI $version, found $actual."
reported=$("$mise" exec -- sdd version)
[[ $reported == "$version" ]] || die "Expected the selected CLI to report $version, found $reported."
"$mise" exec -- sdd release install-skills
# Verify the shared installation before removing any existing Claude directory.
"$mise" exec -- sdd preflight --target codex >/dev/null
if [[ $targets == *claude* ]]; then
    link_claude_skills
    "$mise" exec -- sdd preflight --target claude >/dev/null
fi
# Use the newly selected CLI's definitions. An update must not re-enable
# hooks a project has removed, even when Codex still receives the skills.
if [[ $mode == install && $targets == *codex* ]]; then
    "$mise" exec -- sdd hook install codex ||
        die "SDD $version is installed. Check 'mise exec -- sdd hook status codex' and retry 'mise exec -- sdd hook install codex'."
    echo "In Codex, open /hooks and review the project's 'mise exec -- sdd hook codex' commands."
elif [[ $mode == update && -f .codex/hooks.json ]]; then
    "$mise" exec -- sdd hook install codex --if-present ||
        die "SDD $version is installed. Check 'mise exec -- sdd hook status codex' before retrying the update."
    echo "Review any new or changed project hooks in Codex with /hooks."
fi
echo "SDD $version is installed. Open the project in a new agent session."
# sdd-setup resumes its Herdr steps with the newly loaded CLI and skills.
if [[ $mode == install && ${SDD_SKIP_HERDR:-} != 1 ]]; then
    herdr_home=${HERDR_APP_HOME:-${XDG_CONFIG_HOME:-$HOME/.config}/herdr-app}
    if { command -v herdr-app >/dev/null || [[ -d $herdr_home ]]; } &&
        "$mise" exec -- sdd herdr --help >/dev/null 2>&1; then
        printf 'Optional Herdr mods for all your projects: %s/mods\n' "$herdr_home"
        read -r -p 'Install or update the bundled SDD mods? [y/N] ' answer || answer=n
        case $answer in
            [yY]|[yY][eE][sS])
                "$mise" exec -- sdd herdr install ||
                    die "SDD $version is installed. Check the mods with 'mise exec -- sdd herdr status' before retrying 'mise exec -- sdd herdr install'." ;;
        esac
    fi
fi
if [[ $targets == *codex* ]]; then echo 'In Codex, run $sdd-setup.'; fi
if [[ $targets == *claude* ]]; then echo 'In Claude Code, run /sdd-setup.'; fi
