#!/usr/bin/env bash
# Uninstall Koka: hecatron's downloads, and where older installers put it.
source "$(dirname "$0")/../_common.sh"

log "Uninstalling Koka..."
toolchain_uninstall koka
if [ "${OS}" = "linux" ]; then
    $SUDO rm -rf /opt/koka /usr/local/bin/koka
fi
