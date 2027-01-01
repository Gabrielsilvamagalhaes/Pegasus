#!/bin/sh
# Runs every integration test, eight at a time, each in a process of its own:
#
#   test/integration/run-parallel.sh      # or with another number: run-parallel.sh 4
#
# The tests mostly wait for a shell or for sudo, so one after the other they leave
# the machine idle. Each one starts its own container, and its own process gives it
# its own environment, so t.Setenv stays allowed, which t.Parallel would forbid.
# The list comes from the test binary: a new test needs no change here.
set -eu

parallel=${1:-8}
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

go test -c -tags=integration -o "$work/integration.test" .
"$work/integration.test" -test.list '^Test' >"$work/tests"
total=$(wc -l <"$work/tests")
if [ "$total" -eq 0 ]; then
  echo "found 0 integration tests: expected at least 1" >&2
  exit 1
fi

# The log of a test is shown whole and only if it fails, so that logs never mix.
status=0
xargs -P "$parallel" -I{} sh -c '
  if "$1/integration.test" -test.v -test.timeout 10m -test.run "^$2\$" >"$1/$2.log" 2>&1; then
    grep "^--- " "$1/$2.log"
  else
    echo "$2" >>"$1/failed"
    cat "$1/$2.log"
  fi' sh "$work" {} <"$work/tests" || status=$?

passed=$(cat "$work"/Test*.log | grep -c '^--- PASS' || true)
skipped=$(cat "$work"/Test*.log | grep -c '^--- SKIP' || true)
echo "$passed of $total integration tests passed, $skipped skipped"
if [ -s "$work/failed" ]; then
  echo "failed:" && sort "$work/failed"
  exit 1
fi
# A test without a result, or an error of xargs, is no success either.
[ "$status" -eq 0 ] && [ $((passed + skipped)) -eq "$total" ]
