#!/bin/sh
# Runs verdict.sh on each combination of lane, event and job results and checks its exit status. Usage: verdict_test.sh

script="$(dirname "$0")/verdict.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

expect() {
    want="$1"
    name="$2"
    lane="$3"
    event="$4"
    results="$5"
    printf "$results" | sh "$script" "$lane" "$event" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

expect 0 "every job passing in the full lane passes" full push 'changes=success\nchecks=success\nbench=success\n'
expect 0 "skipped checks in the docs lane pass" docs push 'changes=success\nchecks=skipped\nbench=success\n'
expect 0 "checks that ran in the docs lane and passed pass" docs push 'changes=success\nchecks=success\nbench=success\n'
expect 1 "skipped checks in the full lane fail" full push 'changes=success\nchecks=skipped\nbench=success\n'
expect 1 "failed checks in the full lane fail" full push 'changes=success\nchecks=failure\nbench=success\n'
expect 1 "failed checks in the docs lane fail" docs push 'changes=success\nchecks=failure\nbench=success\n'
expect 1 "a failed bench in the docs lane fails" docs push 'changes=success\nchecks=skipped\nbench=failure\n'
expect 1 "a cancelled job fails" full push 'changes=success\nchecks=cancelled\nbench=success\n'
expect 1 "a failed changes job fails" '' push 'changes=failure\nchecks=skipped\nbench=success\n'
expect 1 "a failed changes job fails even with a lane" docs push 'changes=failure\nchecks=skipped\nbench=success\n'
expect 1 "a skipped changes job fails in the docs lane" docs push 'changes=skipped\nchecks=skipped\nbench=success\n'
expect 1 "results without the changes job fail" docs push 'checks=skipped\nbench=success\n'
expect 1 "no results fail" full push ''
expect 1 "an unknown lane fails" fast push 'changes=success\nchecks=skipped\nbench=success\n'
expect 1 "no lane fails" '' push 'changes=success\nchecks=success\nbench=success\n'
expect 1 "a failure on a last line without a newline fails" full push 'changes=success\nchecks=success\nbench=failure'
expect 1 "a blank line fails" full push 'changes=success\n\nchecks=success\n'

expect 0 "a pull request that skips only the full race run passes" full pull_request 'changes=success\nchecks=success\nrace-pr=success\nrace=skipped\n'
expect 0 "a push that skips only the pull request's race run passes" full push 'changes=success\nchecks=success\nrace-pr=skipped\nrace=success\n'
expect 0 "a nightly run that skips only the pull request's race run passes" full schedule 'changes=success\nrace-pr=skipped\nrace=success\n'
expect 0 "a manual run that skips only the pull request's race run passes" full workflow_dispatch 'changes=success\nrace-pr=skipped\nrace=success\n'
expect 1 "a pull request that skips its own race run fails" full pull_request 'changes=success\nrace-pr=skipped\nrace=skipped\n'
expect 1 "a push that skips the full race run fails" full push 'changes=success\nrace-pr=skipped\nrace=skipped\n'
expect 1 "a pull request whose full race run fails fails" full pull_request 'changes=success\nrace-pr=success\nrace=failure\n'
expect 1 "a pull request that skips another job fails" full pull_request 'changes=success\nchecks=skipped\nrace=skipped\n'
expect 1 "an unknown event fails" full release 'changes=success\nrace-pr=skipped\nrace=success\n'
expect 1 "no event fails" full '' 'changes=success\nrace-pr=skipped\nrace=success\n'
expect 0 "a docs-lane pull request with every job skipped passes" docs pull_request 'changes=success\nlint=skipped\nrace-pr=skipped\nrace=skipped\n'

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
