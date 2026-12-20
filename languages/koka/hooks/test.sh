#!/usr/bin/env bash
# Default test hook: run each test program (test*.kk and *_test.kk, and the
# .kk files in test/ or tests/) with koka -e, failing when any fails, as a
# program does on an uncaught exception or a failed assert.
# shellcheck source=languages/_hooks.sh
source "$(dirname "$0")/../../_hooks.sh"
find_files -name '*.kk' \( -path './test/*' -o -path './tests/*' -o -name 'test*.kk' -o -name '*_test.kk' \)
[ "${#found_files[@]}" -gt 0 ] || unknown "no test programs (test*.kk, *_test.kk)"
_failed=0
for _file in "${found_files[@]}"; do
    run koka -e "${_file}" || _failed=1
done
exit "${_failed}"
