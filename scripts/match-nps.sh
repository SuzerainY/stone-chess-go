#!/bin/sh
# Prints each engine's search speed in a fastchess event stream: its nodes over its thinking time, on moves of at least 20,000 nodes and 50 ms (CONTRIBUTING.md section 4). Usage: match-nps.sh <events.ndjson>

[ $# -eq 1 ] && [ -f "$1" ] || {
    echo "usage: match-nps.sh <events.ndjson>" >&2
    exit 2
}

awk -v min_nodes=20000 -v min_ms=50 '
function field(key,   re, value) {
    re = "\"" key "\":(\"[^\"]*\"|[^,}]*)"
    if (!match($0, re)) return ""
    value = substr($0, RSTART + length(key) + 3, RLENGTH - length(key) - 3)
    gsub(/^"|"$/, "", value)
    return value
}

/"event":"move"/ {
    n = field("nodes") + 0
    ms = field("time_ms") + 0
    if (n < min_nodes || ms < min_ms) next
    e = field("engine")
    if (!(e in moves)) names[++engines] = e
    nodes[e] += n
    time[e] += ms
    moves[e]++
}

function sort_names(   i, j, name) {
    for (i = 2; i <= engines; i++) {
        name = names[i]
        for (j = i - 1; j >= 1 && names[j] > name; j--) names[j + 1] = names[j]
        names[j + 1] = name
    }
}

END {
    rule = sprintf("moves of at least %d nodes and %d ms", min_nodes, min_ms)
    if (!engines) {
        print "match NPS: no " rule
        exit 1
    }
    sort_names()
    line = "match NPS:"
    for (i = 1; i <= engines; i++) {
        e = names[i]
        line = line sprintf("%s %s %.2fM over %d moves", (i > 1 ? "," : ""), e, nodes[e] / time[e] / 1000, moves[e])
    }
    print line " (" rule ")"
}' "$1"
