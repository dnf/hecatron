#!/usr/bin/env bash
# Check that koka, the toolchain config.json pins, works: the C compiler it
# compiles through is the C language's own doctor to check.
source "$(dirname "$0")/../_common.sh"

if has koka && ! koka --version >/dev/null 2>&1; then
    problem "koka doesn't run (hecatron doctor --fix koka reinstalls it)"
fi
doctor_done
