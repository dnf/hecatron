# Smoke test for koka: compile and run a small program in a scratch directory,
# and run a test program the way the default test hook does.
# shellcheck shell=bash
set -euo pipefail
cat > hello.kk <<'EOF'
pub fun add(a : int, b : int) : int
  a + b

fun main()
  println(add(40, 2).show)
EOF
_out="$(koka -e hello.kk)"
[ "${_out}" = "42" ] || { echo "expected 42, got: ${_out}" >&2; exit 1; }
echo "${_out}"
koka -o hello hello.kk
_out="$(./hello)"
[ "${_out}" = "42" ] || { echo "expected 42 from the build, got: ${_out}" >&2; exit 1; }
