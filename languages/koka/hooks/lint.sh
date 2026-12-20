#!/usr/bin/env bash
# Default lint hook: Koka has no linter of its own (the compiler reports
# errors and warnings).
source "$(dirname "$0")/../../_hooks.sh"
skip "Koka has no linter"
