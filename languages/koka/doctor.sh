#!/usr/bin/env bash
# Check for the C compiler Koka compiles through (see install.sh).
source "$(dirname "$0")/../_common.sh"

has cc || problem "no C compiler (cc) for koka to build with"
doctor_done
