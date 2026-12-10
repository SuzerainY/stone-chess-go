#!/bin/sh
# Runs check-bench.sh through every path and checks each exit status. Usage: check-bench_test.sh

script="$(dirname "$0")/check-bench.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

expect() {
    want="$1"
    name="$2"
    shift 2
    sh "$script" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

printf 'feat: x\n' > "$tmp/no-bench"
printf 'feat: x\n\nBench: 123\n' > "$tmp/bench"
printf 'feat: x\r\n\r\nBench: 123\r\n' > "$tmp/bench-crlf"
printf 'feat: x\n\nBench: 123\nSTC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>\nBase bench: 100\n' > "$tmp/bench-stc"
printf 'feat: x\r\n\r\nBench: 123\r\nSTC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>\r\nBase bench: 100\r\n' > "$tmp/bench-stc-crlf"
printf 'feat: x\n\nBench: 123\nSTC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>\n' > "$tmp/stc-no-base"
printf 'feat: x\n\nBench: 123\nBase bench: 100\n' > "$tmp/base-no-stc"
printf 'feat: x\n\nBench: 123\nSTC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>\nBase bench: 99\n' > "$tmp/stale-base"
printf 'feat: x\n\nBench: 123\nSTC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>\nBase bench: 100\nBase bench: 99\n' > "$tmp/one-stale-base"

expect 2 "no arguments prints usage"
expect 2 "missing message file prints usage" "$tmp/absent" 123
expect 1 "message without a Bench line fails" "$tmp/no-bench" 123
expect 1 "Bench line that differs from the code fails" "$tmp/bench" 124
expect 0 "Bench line matching the code passes without a base" "$tmp/bench" 123
expect 0 "Bench line with CRLF endings passes" "$tmp/bench-crlf" 123
expect 0 "unchanged bench passes without STC" "$tmp/bench" 123 123
expect 1 "changed bench without STC fails" "$tmp/bench" 123 100
expect 0 "changed bench with STC passes" "$tmp/bench-stc" 123 100
expect 0 "changed bench with STC and Base bench lines with CRLF endings passes" "$tmp/bench-stc-crlf" 123 100
expect 1 "changed bench without a Base bench line fails" "$tmp/stc-no-base" 123 100
expect 1 "changed bench with a Base bench line but no STC fails" "$tmp/base-no-stc" 123 100
expect 1 "an SPRT against a base whose bench differs from the base branch fails" "$tmp/stale-base" 123 100
expect 1 "one stale Base bench line among current ones fails" "$tmp/one-stale-base" 123 100
expect 0 "changed bench from a zero base passes without STC" "$tmp/bench" 123 0

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
