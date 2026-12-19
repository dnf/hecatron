#!/usr/bin/env bash
# Install Koka: the v3.2.9 release from GitHub, for this machine's OS
# and architecture (linux x64/arm64, macos arm64/x64). Koka compiles through
# the system C compiler, which the C installer provides.
source "$(dirname "$0")/../_common.sh"

KOKA_VERSION="v3.2.9"

_koka_arch() {
    case "${OS}-$(uname -m)" in
        linux-x86_64) echo "linux-x64" ;;
        linux-aarch64) echo "linux-arm64" ;;
        macos-arm64) echo "macos-arm64" ;;
        macos-x86_64) echo "macos-x64" ;;
        *) echo "No Koka release for $(uname -sm)" >&2; exit 1 ;;
    esac
}

_koka_root="/opt/koka"

install_macos() {
    _arch="$(_koka_arch)"
    _url="https://github.com/koka-lang/koka/releases/download/${KOKA_VERSION}/koka-${KOKA_VERSION}-${_arch}.tar.gz"
    has koka && return
    log "Installing Koka ${KOKA_VERSION} for ${_arch}..."
    ${SUDO} rm -rf "${_koka_root}"
    ${SUDO} mkdir -p "${_koka_root}"
    curl -fsSL "${_url}" | ${SUDO} tar -C "${_koka_root}" --strip-components=1 -xz
    ${SUDO} ln -sfn "${_koka_root}/bin/koka" /usr/local/bin/koka
}

install_linux() {
    _arch="$(_koka_arch)"
    _url="https://github.com/koka-lang/koka/releases/download/${KOKA_VERSION}/koka-${KOKA_VERSION}-${_arch}.tar.gz"
    has cc || apt_install build-essential
    has koka && return
    log "Installing Koka ${KOKA_VERSION} for ${_arch}..."
    ${SUDO} rm -rf "${_koka_root}"
    ${SUDO} mkdir -p "${_koka_root}"
    curl -fsSL "${_url}" | ${SUDO} tar -C "${_koka_root}" --strip-components=1 -xz
    ${SUDO} ln -sfn "${_koka_root}/bin/koka" /usr/local/bin/koka
}

deps() { :; }

log "Installing Koka..."
"install_${OS}"
deps
