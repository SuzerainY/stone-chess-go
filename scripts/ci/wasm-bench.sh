#!/bin/sh
# Checks that a js/wasm build benches the same node count as the native build (AGENTS.md, WebAssembly). Usage: wasm-bench.sh <native-stone> <stone.wasm> [<wasm-runner> [<runner-arg>...]]

if [ $# -lt 2 ]; then
    echo "usage: wasm-bench.sh <native-stone> <stone.wasm> [<wasm-runner> [<runner-arg>...]]" >&2
    exit 2
fi
native=$1
wasm=$2
shift 2
if [ $# -eq 0 ]; then
    set -- node "$(go env GOROOT)/lib/wasm/wasm_exec_node.js"
fi
tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT

fail() {
    echo "::error::$1"
    exit 1
}

nodes_in() {
    awk '/ nodes / { n = $1 } END { print n }' "$1"
}

"$native" bench > "$tmp/native" 2>&1 || fail "the native bench failed: $(tail -n 1 "$tmp/native")"
"$@" "$wasm" bench > "$tmp/wasm" 2>&1 || fail "the wasm bench failed: $(tail -n 1 "$tmp/wasm")"
native_nodes=$(nodes_in "$tmp/native")
wasm_nodes=$(nodes_in "$tmp/wasm")
[ -n "$native_nodes" ] || fail "the native bench printed no node count"
[ -n "$wasm_nodes" ] || fail "the wasm bench printed no node count"
[ "$wasm_nodes" = "$native_nodes" ] || fail "the wasm bench counts $wasm_nodes nodes, the native bench $native_nodes"
echo "The wasm bench counts $wasm_nodes nodes, the same as the native bench."
