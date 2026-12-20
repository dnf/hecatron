#!/usr/bin/env bash
# Install Koka: the release config.json pins, for this machine (linux
# x64/arm64, macOS x64/arm64), unpacked whole into hecatron's toolchains
# directory with its koka linked into hecatron's bin directory (no root).
# Koka compiles and links every program through the system C compiler, which
# C's installer provides.
source "$(dirname "$0")/../_common.sh"

# The release asset's platform name.
_koka_platform() {
    case "${OS}-$(uname -m)" in
        linux-x86_64) echo "linux-x64" ;;
        linux-aarch64) echo "linux-arm64" ;;
        macos-x86_64) echo "macos-x64" ;;
        macos-arm64) echo "macos-arm64" ;;
        *) echo "No Koka release for $(uname -sm)" >&2; exit 1 ;;
    esac
}

# The download for VERSION: koka-vVERSION-PLATFORM.tar.gz, else the one asset
# the release lists for the platform (Koka's releases have not always named
# their assets the same way).
_koka_download() {
    local _version="$1" _platform="$2" _url _assets
    _url="https://github.com/koka-lang/koka/releases/download/v${_version}/koka-v${_version}-${_platform}.tar.gz"
    if curl -fsSLI -o /dev/null "${_url}"; then
        echo "${_url}"
        return 0
    fi
    _assets="$(curl -fsSL \
        "https://api.github.com/repos/koka-lang/koka/releases/tags/v${_version}" 2>/dev/null || true)"
    [ -n "${_assets}" ] || return 1
    python3 -c '
import json, sys
platform = sys.argv[1]
assets = [entry.get("browser_download_url", "") for entry in json.load(sys.stdin).get("assets", [])]
match = [url for url in assets if url.endswith("-%s.tar.gz" % platform)]
print(match[0] if match else "")
' "${_platform}" <<<"${_assets}"
}

# The koka command in an unpacked release: at the archive's top or in the
# one directory it unpacks into, as bin/koka or as koka (a release's layout
# isn't fixed). As a path relative to ROOT.
_koka_command() {
    local _root="$1" _relative
    for _relative in bin/koka koka; do
        [ -x "${_root}/${_relative}" ] && echo "${_relative}" && return 0
    done
    for _relative in "${_root}"/*/bin/koka "${_root}"/*/koka; do
        [ -x "${_relative}" ] && echo "${_relative#"${_root}"/}" && return 0
    done
    return 1
}

_install_version() {
    local _version="$1" _platform _home _url _work _relative
    _platform="$(_koka_platform)"
    _home="$(toolchain_home koka "${_version}")"
    # A version installed already is left alone, and its koka isn't run: an
    # interrupted install's may not work.
    if [ -n "$(_koka_command "${_home}")" ]; then
        log "Koka ${_version} is already installed"
        return 0
    fi
    _url="$(_koka_download "${_version}" "${_platform}")"
    if [ -z "${_url}" ]; then
        echo "No Koka ${_version} release asset for ${_platform}" >&2
        return 1
    fi
    log "Installing Koka ${_version} for ${_platform}..."
    # Unpacked apart from the download, so what moves into place is only the
    # release.
    _work="$(mktemp -d)"
    mkdir -p "${_work}/home"
    curl -fsSL -o "${_work}/download.tar.gz" "${_url}"
    tar -C "${_work}/home" -xzf "${_work}/download.tar.gz"
    if ! _relative="$(_koka_command "${_work}/home")"; then
        rm -rf "${_work}"
        echo "error: the Koka download has no koka command (${_url})" >&2
        return 1
    fi
    rm -rf "${_home}"
    mkdir -p "$(dirname "${_home}")"
    mv "${_work}/home" "${_home}"
    rm -rf "${_work}"
    # Koka finds its standard library beside the command, so the link is to
    # the command where the release put it.
    toolchain_link "$(dirname "${_home}/${_relative}")" koka
}

# A C compiler and libc's headers, which every koka program compiles and
# links against.
deps() {
    [ "${OS}" = "linux" ] || return 0
    { has cc && [ -f /usr/include/stdint.h ]; } || apt_install build-essential
}

log "Installing Koka..."
_install_version "$(default_version koka)"
deps
