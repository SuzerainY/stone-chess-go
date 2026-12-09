#!/bin/sh
# Checks a fastchess event stream against an evidence rule (docs/roadmap.md, Phase 2). Usage: check-games.sh <events.ndjson> <games> clean | score <engine> <min-percent> | mates <min-percent>

usage() {
    echo "usage: check-games.sh <events.ndjson> <games> clean | score <engine> <min-percent> | mates <min-percent>" >&2
    exit 2
}

is_count() {
    case $1 in
        '' | *[!0-9]*) return 1 ;;
        *) return 0 ;;
    esac
}

[ $# -ge 3 ] && [ -f "$1" ] && is_count "$2" || usage
events=$1
games=$2
rule=$3
engine=
min=0
case $rule in
    clean) [ $# -eq 3 ] || usage ;;
    score) [ $# -eq 5 ] && is_count "$5" || usage; engine=$4; min=$5 ;;
    mates) [ $# -eq 4 ] && is_count "$4" || usage; min=$4 ;;
    *) usage ;;
esac

awk -v games="$games" -v rule="$rule" -v engine="$engine" -v min="$min" '
function field(key,   re, value) {
    re = "\"" key "\":(\"[^\"]*\"|[^,}]*)"
    if (!match($0, re)) return ""
    value = substr($0, RSTART + length(key) + 3, RLENGTH - length(key) - 3)
    gsub(/^"|"$/, "", value)
    return value
}

function describe(g) {
    return sprintf("game %d, %s (White) vs %s (Black) from %s: %s, %s", g, white[g], black[g], fen[g], result[g], reason[g])
}

function points(g) {
    if (result[g] == "1/2-1/2") return 0.5
    if ((result[g] == "1-0" && white[g] == engine) || (result[g] == "0-1" && black[g] == engine)) return 1
    return 0
}

function judge(g) {
    if (field("termination") != "normal") abnormal[++abnormals] = g
    if (rule == "score") {
        score += points(g)
        if (points(g) < 1) review[++reviews] = g
    }
    if (rule == "mates") {
        if (reason[g] ~ / mates$/) mates++
        else review[++reviews] = g
    }
}

/"event":"game_started"/ {
    g = field("game")
    white[g] = field("white"); black[g] = field("black"); fen[g] = field("start_fen")
}

/"event":"game_finished"/ {
    g = field("game")
    result[g] = field("result"); reason[g] = field("reason")
    finished++
    judge(g)
}

/"event":"tournament_finished"/ { ending = field("reason") }

function fail(message) {
    print "FAIL " message
    failed = 1
}

function check_rule(   need) {
    need = min * games / 100
    if (rule == "score") {
        printf "%s scored %s of %d (%.2f%%); the rule is at least %d%%.\n", engine, score, games, 100 * score / games, min
        if (score < need) fail(engine " scored below " min "%")
    }
    if (rule == "mates") {
        printf "%d of %d games ended in checkmate (%.2f%%); the rule is at least %d%%.\n", mates, games, 100 * mates / games, min
        if (mates < need) fail("fewer than " min "% of the games ended in checkmate")
    }
}

END {
    if (finished != games) fail(sprintf("%d games finished, want %d", finished, games))
    if (ending !~ /^(completed|sprt_h0|sprt_h1)$/) fail(sprintf("the tournament ended with reason \"%s\", want \"completed\" or an SPRT decision", ending))
    for (i = 1; i <= abnormals; i++) fail("crash, illegal move or time loss in " describe(abnormal[i]))
    if (abnormals == 0) print "No game ended in a crash, illegal move or time loss."
    check_rule()
    for (i = 1; i <= reviews; i++) print "review " describe(review[i])
    print (failed ? "FAIL" : "PASS")
    exit failed
}
' "$events"
