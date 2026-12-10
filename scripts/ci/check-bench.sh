#!/bin/sh
# Checks the Bench line against the code, and the SPRT evidence when the count changed (CONTRIBUTING.md section 4). Usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]

msg_file="$1"
head_nodes="$2"
base_nodes="$3"
failures=0

if [ ! -f "$msg_file" ] || [ -z "$head_nodes" ]; then
    echo "usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]" >&2
    exit 2
fi

message() {
    tr -d '\r' < "$msg_file"
}

refuse() {
    echo "::error::$1"
    failures=$((failures + 1))
}

trailer_values() {
    message | sed -n -E "s/^$1: *([0-9]+) *\$/\\1/p"
}

claimed=$(trailer_values Bench | tail -n 1)

if [ -z "$claimed" ]; then
    echo "::error::The message has no 'Bench: <nodes>' line. Add this line at the end of the PR description: Bench: $head_nodes"
    exit 1
fi

if [ "$claimed" != "$head_nodes" ]; then
    echo "::error::The message says 'Bench: $claimed' but the code gives $head_nodes nodes. Change the line to: Bench: $head_nodes"
    exit 1
fi

if [ -z "$base_nodes" ] || [ "$base_nodes" = "$head_nodes" ]; then
    echo "Bench $head_nodes matches the message${base_nodes:+ and is unchanged from the base branch}."
    exit 0
fi

if [ "$base_nodes" = 0 ]; then
    echo "Bench changed: 0 -> $head_nodes. The base branch has no search to test against, so no STC result is required; the description must carry the first search's evidence (docs/roadmap.md, Phase 2)."
    exit 0
fi

message | grep -Eq '^STC: ' ||
    refuse "The bench count changed ($base_nodes -> $head_nodes), so this change needs an SPRT result. Add the 'STC:' line (and 'LTC:' if required) from CONTRIBUTING.md section 4."

tested=$(trailer_values 'Base bench')
[ -n "$tested" ] ||
    refuse "The bench count changed, so the message needs the 'Base bench:' line that sprt.sh prints with its result. It records the base the SPRT was played against."
for nodes in $tested; do
    [ "$nodes" = "$base_nodes" ] ||
        refuse "An SPRT was played against a base with bench $nodes, but the base branch now benches $base_nodes: main has changed since. Rebase, rerun the SPRT and replace its lines (CONTRIBUTING.md section 5)."
done

if [ "$failures" -ne 0 ]; then
    exit 1
fi
echo "Bench changed: $base_nodes -> $head_nodes, with an STC result against the current base."
