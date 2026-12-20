#!/usr/bin/env bash
# Default build hook: compile the directory's program (main.kk, else the one
# file holding a main function) into an executable named after the directory.
# shellcheck source=languages/_hooks.sh
source "$(dirname "$0")/../../_hooks.sh"
exists '*.kk' || unknown "no .kk files"
if [ -f main.kk ]; then
    _source="main.kk"
else
    # Koka compiles the file it is given, so the build names the one with a
    # main function.
    _source=""
    for _file in ./*.kk; do
        if grep -qE '^(pub[[:space:]]+)?fun[[:space:]]+main[[:space:]]*\(' "${_file}"; then
            _source="${_file#./}"
            break
        fi
    done
    [ -n "${_source}" ] || unknown "no main.kk and no .kk file with a main function"
fi
run koka -o "$(basename "$(pwd)")" "${_source}"
