#!/bin/sh
# Runs the tests and leaves the GGUIX_TESTS line last.
out=$(go test -count=1 -v "$@" . 2>&1); rc=$?
printf '%s\n' "$out" | grep -Ev "^GGUIX_TESTS|ld: warning|\.test$"
printf '%s\n' "$out" | grep '^GGUIX_TESTS' || echo "GGUIX_TESTS passed=0 failed=12 not_feasible=0"
exit $rc
