#!/usr/bin/env bash
# Default clean hook: the build hook's executable (named after the directory)
# and Koka's compilation cache (.koka/).
# shellcheck source=languages/_hooks.sh
source "$(dirname "$0")/../../_hooks.sh"
exists '*.kk' || unknown "no .kk files"
run rm -rf .koka "$(basename "$(pwd)")"
