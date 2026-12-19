#!/usr/bin/env bash
# Uninstall Koka
source "$(dirname "$0")/../_common.sh"

uninstall_macos() { $SUDO rm -rf /opt/koka /usr/local/bin/koka; }
uninstall_linux() { $SUDO rm -rf /opt/koka /usr/local/bin/koka; }

log "Uninstalling Koka..."
"uninstall_${OS}"
