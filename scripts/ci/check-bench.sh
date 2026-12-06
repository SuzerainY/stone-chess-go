#!/bin/sh
# Checks the "Bench:" line of a commit message against the code's bench count
# (CONTRIBUTING.md, sections 3.5 and 4).
#
# Usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]
#   message-file  the commit message, or a PR's title and description
#   head-nodes    node count from `stone bench` on the code being checked
#   base-nodes    node count on the base branch; if given and different,
#                 the message must also carry an "STC:" result line

msg_file="$1"
head_nodes="$2"
base_nodes="$3"

if [ ! -f "$msg_file" ] || [ -z "$head_nodes" ]; then
    echo "usage: check-bench.sh <message-file> <head-nodes> [<base-nodes>]" >&2
    exit 2
fi

# GitHub adds its own lines after the description when squash-merging, so
# search the whole message rather than only the final block of lines.
claimed=$(tr -d '\r' < "$msg_file" | sed -n -E 's/^Bench: *([0-9]+) *$/\1/p' | tail -n 1)

if [ -z "$claimed" ]; then
    echo "::error::The message has no 'Bench: <nodes>' line. Add this line at the end of the PR description: Bench: $head_nodes"
    exit 1
fi

if [ "$claimed" != "$head_nodes" ]; then
    echo "::error::The message says 'Bench: $claimed' but the code gives $head_nodes nodes. Change the line to: Bench: $head_nodes"
    exit 1
fi

if [ -n "$base_nodes" ] && [ "$base_nodes" != "$head_nodes" ]; then
    if ! tr -d '\r' < "$msg_file" | grep -Eq '^STC: '; then
        echo "::error::The bench count changed ($base_nodes -> $head_nodes), so this change needs an SPRT result. Add the 'STC:' line (and 'LTC:' if required) from CONTRIBUTING.md section 4."
        exit 1
    fi
    echo "Bench changed: $base_nodes -> $head_nodes, with an STC result recorded."
else
    echo "Bench $head_nodes matches the message${base_nodes:+ and is unchanged from the base branch}."
fi
