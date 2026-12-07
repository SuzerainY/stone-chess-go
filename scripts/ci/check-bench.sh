#!/bin/sh
# Checks the Bench line against the code (CONTRIBUTING.md section 4). Usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]

msg_file="$1"
head_nodes="$2"
base_nodes="$3"

if [ ! -f "$msg_file" ] || [ -z "$head_nodes" ]; then
    echo "usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]" >&2
    exit 2
fi

claimed=$(tr -d '\r' < "$msg_file" | sed -n -E 's/^Bench: *([0-9]+) *$/\1/p' | tail -n 1)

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
elif [ "$base_nodes" = 0 ]; then
    echo "Bench changed: 0 -> $head_nodes. The base branch has no search to test against, so no STC result is required; the description must carry the first search's evidence (docs/roadmap.md, Phase 2)."
elif tr -d '\r' < "$msg_file" | grep -Eq '^STC: '; then
    echo "Bench changed: $base_nodes -> $head_nodes, with an STC result recorded."
else
    echo "::error::The bench count changed ($base_nodes -> $head_nodes), so this change needs an SPRT result. Add the 'STC:' line (and 'LTC:' if required) from CONTRIBUTING.md section 4."
    exit 1
fi
