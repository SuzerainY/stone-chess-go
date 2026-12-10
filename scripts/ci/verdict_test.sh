#!/bin/sh
# Runs verdict.sh on each combination of lane and job results and checks its exit status. Usage: verdict_test.sh

script="$(dirname "$0")/verdict.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

expect() {
    want="$1"
    name="$2"
    lane="$3"
    results="$4"
    printf "$results" | sh "$script" "$lane" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

expect 0 "every job passing in the full lane passes" full 'changes=success\nchecks=success\nbench=success\n'
expect 0 "skipped checks in the docs lane pass" docs 'changes=success\nchecks=skipped\nbench=success\n'
expect 0 "checks that ran in the docs lane and passed pass" docs 'changes=success\nchecks=success\nbench=success\n'
expect 1 "skipped checks in the full lane fail" full 'changes=success\nchecks=skipped\nbench=success\n'
expect 1 "failed checks in the full lane fail" full 'changes=success\nchecks=failure\nbench=success\n'
expect 1 "failed checks in the docs lane fail" docs 'changes=success\nchecks=failure\nbench=success\n'
expect 1 "a failed bench in the docs lane fails" docs 'changes=success\nchecks=skipped\nbench=failure\n'
expect 1 "a cancelled job fails" full 'changes=success\nchecks=cancelled\nbench=success\n'
expect 1 "a failed changes job fails" '' 'changes=failure\nchecks=skipped\nbench=success\n'
expect 1 "a failed changes job fails even with a lane" docs 'changes=failure\nchecks=skipped\nbench=success\n'
expect 1 "a skipped changes job fails in the docs lane" docs 'changes=skipped\nchecks=skipped\nbench=success\n'
expect 1 "results without the changes job fail" docs 'checks=skipped\nbench=success\n'
expect 1 "no results fail" full ''
expect 1 "an unknown lane fails" fast 'changes=success\nchecks=skipped\nbench=success\n'
expect 1 "no lane fails" '' 'changes=success\nchecks=success\nbench=success\n'
expect 1 "a failure on a last line without a newline fails" full 'changes=success\nchecks=success\nbench=failure'
expect 1 "a blank line fails" full 'changes=success\n\nchecks=success\n'

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
