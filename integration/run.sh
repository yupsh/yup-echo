#!/bin/sh
# Integration checks for yup-echo, run inside a Debian (GNU coreutils) container.
#
# The shell builtin `echo` differs from coreutils, so the reference is the
# coreutils binary at /bin/echo, never the sh builtin.
#
# parity CASE  — yup-echo must produce byte-identical output to GNU /bin/echo.
# assert WANT  — yup-echo must produce WANT exactly (used where yup-echo
#                diverges from GNU by design; see cmd-echo COMPATIBILITY.md).
set -o errexit -o nounset

ref=/bin/echo
fails=0

parity() {
  ours=$(yup-echo "$@" 2>/dev/null || true)
  gnu=$("$ref" "$@" 2>/dev/null || true)
  if [ "$ours" = "$gnu" ]; then
    printf 'ok    parity  echo %s\n' "$*"
  else
    printf 'FAIL  parity  echo %s\n        gnu:  %s\n        ours: %s\n' "$*" "$gnu" "$ours"
    fails=$((fails + 1))
  fi
}

assert() {
  want=$1
  shift
  got=$(yup-echo "$@" 2>/dev/null || true)
  if [ "$got" = "$want" ]; then
    printf 'ok    assert  echo %s\n' "$*"
  else
    printf 'FAIL  assert  echo %s\n        want: %s\n        got:  %s\n' "$*" "$want" "$got"
    fails=$((fails + 1))
  fi
}

# Plain operands: joined by single spaces, trailing newline.
parity hello
parity hello world
parity

# A backslash is a character like each other.
parity 'a\tb'

# Documented divergence: yup-echo has no flags, so each argument is text.
assert '-n hello' -n hello
assert '-e a\tb' -e 'a\tb'

if [ "$fails" -ne 0 ]; then
  printf '\n%s check(s) failed\n' "$fails"
  exit 1
fi
printf '\nall checks passed\n'
