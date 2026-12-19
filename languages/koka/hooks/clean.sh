#!/usr/bin/env bash
# Default clean hook: the build directory (.koka/) and built executables.
source "$(dirname "$0")/../../_hooks.sh"
run rm -rf .koka "${HECATRON_COMPONENT:-.}"
