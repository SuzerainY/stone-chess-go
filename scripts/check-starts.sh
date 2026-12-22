#!/bin/sh
# Checks that every game of a fastchess event stream, and every position an engine was sent, starts from a line of the starts file exactly as written. Usage: check-starts.sh <events.ndjson> <starts-file> <engine-log>

[ $# -eq 3 ] && [ -f "$1" ] && [ -f "$2" ] || {
    echo "usage: check-starts.sh <events.ndjson> <starts-file> <engine-log>" >&2
    exit 2
}

STARTS=$2 LOG=$3 awk '
function field(key,   re, value) {
    re = "\"" key "\":(\"[^\"]*\"|[^,}]*)"
    if (!match($0, re)) return ""
    value = substr($0, RSTART + length(key) + 3, RLENGTH - length(key) - 3)
    gsub(/^"|"$/, "", value)
    return value
}

function fail(message) {
    print "FAIL " message
    failed = 1
}

function sent_start(command,   rest, cut) {
    if (index(command, "position fen ") != 1) return ""
    rest = substr(command, length("position fen ") + 1)
    cut = index(rest, " moves ")
    return cut ? substr(rest, 1, cut - 1) : rest
}

BEGIN {
    while ((getline line < ENVIRON["STARTS"]) > 0) written[line] = 1
}

/"event":"game_started"/ {
    games++
    if (!(field("start_fen") in written)) fail("game " field("game") " started from " field("start_fen"))
}

END {
    while ((getline line < ENVIRON["LOG"]) > 0) {
        sub(/\r$/, "", line)
        at = index(line, "position ")
        if (at == 0) continue
        sent++
        command = substr(line, at)
        start = sent_start(command)
        if (start == "" || !(start in written)) fail("an engine was sent: " command)
    }
    if (games == 0) fail("no game started")
    if (sent == 0) fail("the log " ENVIRON["LOG"] " holds no position command")
    if (!failed) print "Every game started, and every engine was sent its start, exactly as written."
    print (failed ? "FAIL" : "PASS")
    exit failed
}
' "$1"
