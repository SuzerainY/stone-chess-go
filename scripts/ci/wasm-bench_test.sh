#!/bin/sh
# Runs wasm-bench.sh against fake engines and a fake wasm runner, one case per rule. Usage: wasm-bench_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/wasm-bench.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

printf '#!/bin/sh\n[ "$1" = bench ] || exit 3\ncat "$0.out"\nexit "$(cat "$0.status")"\n' > "$tmp/native"
printf '#!/bin/sh\n[ "$2" = bench ] || exit 3\ncat "$1"\nexit "$(cat "$1.status")"\n' > "$tmp/runner"
chmod +x "$tmp/native" "$tmp/runner"

engines() {
    printf '%b' "$1" > "$tmp/native.out"
    printf '%s\n' "$2" > "$tmp/native.status"
    printf '%b' "$3" > "$tmp/stone.wasm"
    printf '%s\n' "$4" > "$tmp/stone.wasm.status"
}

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

check() {
    expect "$1" "$2" "$tmp/native" "$tmp/stone.wasm" sh "$tmp/runner"
}

bench='info string bench\n2840232 nodes 3255292 nps\n'

engines "$bench" 0 "$bench" 0
check 0 "equal node counts pass"

engines "$bench" 0 '2840233 nodes 1041000 nps\n' 0
check 1 "a different wasm count fails"

engines "$bench" 0 'info string bench\n' 0
check 1 "a wasm bench without a node count fails"

engines 'info string bench\n' 0 "$bench" 0
check 1 "a native bench without a node count fails"

engines "$bench" 1 "$bench" 0
check 1 "a failing native bench fails"

engines "$bench" 0 "$bench" 1
check 1 "a failing wasm bench fails"

engines '2840232 nodes 3255292 nps\n100 nodes 1 nps\n' 0 '2840232 nodes 1041000 nps\n100 nodes 1 nps\n' 0
check 0 "the last count of each bench is compared"

expect 2 "one argument is a usage error" "$tmp/native"

[ "$failures" -eq 0 ] || exit 1
