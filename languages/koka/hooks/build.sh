#!/usr/bin/env bash
# Default build hook: compile the program with koka -o, named after the
# directory.
source "$(dirname "$0")/../../_hooks.sh"
exists '*.kk' || unknown "no .kk files"
run koka -o "${HECATRON_COMPONENT:-.}"
