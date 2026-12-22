#!/bin/sh
# Plays the fifty-move scaling conversion gate (docs/roadmap.md, Phase 5) and checks that every game started as written. Usage: conversion-gate.sh <fastchess> <scaled-stone> <unscaled-stone> <gate-file> <out-dir> [concurrency]

set -f

default_concurrency=3
blocks=4
block_games=10
games=$((blocks * block_games))
pooled_allowance=14
position_allowance=8
tc=10+0.1
scripts=$(dirname "$0")

usage() {
    echo "usage: conversion-gate.sh <fastchess> <scaled-stone> <unscaled-stone> <gate-file> <out-dir> [concurrency]" >&2
    echo "gate-file lines: <id> win-w|win-b|hold-w|hold-b|info-w|info-b <six-field FEN>" >&2
    exit 2
}

refuse() {
    echo "$1" >&2
    exit 2
}

absolute() {
    dir=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd) && echo "$dir/$(basename -- "$1")"
}

is_count() {
    case $1 in
        '' | *[!0-9]*) return 1 ;;
        *) return 0 ;;
    esac
}

valid_line() {
    case $1 in
        '' | *[!A-Za-z0-9]*) return 1 ;;
    esac
    case $2 in
        win-w | win-b | hold-w | hold-b | info-w | info-b) ;;
        *) return 1 ;;
    esac
    [ -n "$8" ] && [ -z "$9" ] && is_count "$7" && is_count "$8"
}

check_gate_file() {
    [ -s "$gate" ] || refuse "the gate file $gate is empty"
    seen=" "
    while read -r line || [ -n "$line" ]; do
        valid_line $line || refuse "a gate line is not <id> <role> <six-field FEN>: $line"
        id=${line%% *}
        case $seen in
            *" $id "*) refuse "the gate id $id appears twice" ;;
        esac
        seen="$seen$id "
    done < "$gate"
}

[ $# -eq 5 ] || [ $# -eq 6 ] || usage
fastchess=$1
scaled=$2
unscaled=$3
gate=$4
out=$5
concurrency=${6:-$default_concurrency}

[ "$concurrency" != 0 ] && is_count "$concurrency" || usage
[ -x "$fastchess" ] && [ -x "$scaled" ] && [ -x "$unscaled" ] && [ -f "$gate" ] || usage
mkdir -p "$out" || exit 2
fastchess=$(absolute "$fastchess") && scaled=$(absolute "$scaled") && unscaled=$(absolute "$unscaled") &&
    gate=$(absolute "$gate") && out=$(CDPATH= cd -- "$out" && pwd) || exit 2
check_gate_file

play_block() {
    name=$1
    cmd=$2
    number=$3
    block="$out/$id-$name-$number"
    if [ "$side" = w ]; then
        white=$name black=Opponent
        set -- -engine cmd="$cmd" name="$name" -engine cmd="$unscaled" name=Opponent
    else
        white=Opponent black=$name
        set -- -engine cmd="$unscaled" name=Opponent -engine cmd="$cmd" name="$name"
    fi
    echo "$fen" > "$block.epd"
    "$fastchess" "$@" -each proto=uci tc="$tc" -openings file="$block.epd" format=epd order=sequential \
        -games 1 -rounds "$block_games" -noswap -concurrency "$concurrency" \
        -pgnout file="$block.pgn" append=false -events file="$block.ndjson" -config outname="$block-config.json" \
        -log file="$block.log" level=trace engine=true append=false < /dev/null > "$block.txt" 2>&1
    played=$?
    [ "$played" -eq 0 ] || echo "FAIL $id $name block $number: fastchess exited with status $played; see $block.txt"
    sh "$scripts/check-games.sh" "$block.ndjson" "$block_games" clean > "$block-check.txt"
    clean=$?
    [ "$clean" -eq 0 ] || echo "FAIL $id $name block $number: the games are not clean; see $block-check.txt"
    sh "$scripts/check-starts.sh" "$block.ndjson" "$block.epd" "$block.log" > "$block-starts.txt"
    started=$?
    grep '^FAIL ' "$block-starts.txt"
    WHITE=$white BLACK=$black tally_block "$block.ndjson" >> "$out/$id-$name-tally.txt"
    tallied=$?
    [ "$played" -eq 0 ] && [ "$clean" -eq 0 ] && [ "$started" -eq 0 ] && [ "$tallied" -eq 0 ]
}

tally_block() {
    awk '
    function field(key,   re, value) {
        re = "\"" key "\":(\"[^\"]*\"|[^,}]*)"
        if (!match($0, re)) return ""
        value = substr($0, RSTART + length(key) + 3, RLENGTH - length(key) - 3)
        gsub(/^"|"$/, "", value)
        return value
    }
    /"event":"game_started"/ && (field("white") != ENVIRON["WHITE"] || field("black") != ENVIRON["BLACK"]) {
        print "FAIL game " field("game") " had " field("white") " as White and " field("black") " as Black"
        failed = 1
    }
    /"event":"game_finished"/ && field("result") == "1-0" { white++ }
    /"event":"game_finished"/ && field("result") == "0-1" { black++ }
    END {
        print white + 0, black + 0
        exit failed
    }
    ' "$1"
}

play_position() {
    : > "$out/$id-Scaled-tally.txt"
    : > "$out/$id-Unscaled-tally.txt"
    ok=0
    b=1
    while [ "$b" -le "$blocks" ]; do
        play_block Scaled "$scaled" "$b" || ok=1
        play_block Unscaled "$unscaled" "$b" || ok=1
        b=$((b + 1))
    done
    grep -h '^FAIL ' "$out/$id-Scaled-tally.txt" "$out/$id-Unscaled-tally.txt"
    return "$ok"
}

count() {
    awk -v column="$2" '!/^FAIL / { sum += $column } END { print sum + 0 }' "$out/$id-$1-tally.txt"
}

won() {
    if [ "$side" = w ]; then count "$1" 1; else count "$1" 2; fi
}

lost() {
    if [ "$side" = w ]; then count "$1" 2; else count "$1" 1; fi
}

judge() {
    case $role in
        win-*)
            s=$(won Scaled)
            u=$(won Unscaled)
            scaled_total=$((scaled_total + s))
            unscaled_total=$((unscaled_total + u))
            verdict=pass
            [ "$s" -ge $((u - position_allowance)) ] || verdict=FAIL
            echo "$id $role: scaled won $s of $games, unscaled won $u of $games; $verdict" \
                "(at most $position_allowance fewer)"
            [ "$verdict" = pass ] ;;
        hold-*)
            verdict=pass
            [ "$(lost Scaled)" -eq 0 ] && [ "$(lost Unscaled)" -eq 0 ] || verdict=FAIL
            echo "$id $role: scaled lost $(lost Scaled) of $games, unscaled lost $(lost Unscaled) of $games; $verdict"
            [ "$verdict" = pass ] ;;
        info-*)
            echo "$id $role: scaled won $(won Scaled) of $games, unscaled won $(won Unscaled) of $games (information)" ;;
    esac
}

judge_pooled() {
    verdict=pass
    [ "$scaled_total" -ge $((unscaled_total - pooled_allowance)) ] || verdict=FAIL
    echo "pooled over the win positions: scaled won $scaled_total, unscaled won $unscaled_total; $verdict" \
        "(at most $pooled_allowance fewer)"
    [ "$verdict" = pass ]
}

status=0
scaled_total=0
unscaled_total=0
while read -r id role f1 f2 f3 f4 f5 f6 || [ -n "$id" ]; do
    fen="$f1 $f2 $f3 $f4 $f5 $f6"
    side=${role#*-}
    echo "== $id $role: $fen"
    if play_position; then
        judge || status=1
    else
        echo "FAIL $id: a block did not play cleanly as written"
        status=1
    fi
done < "$gate"
judge_pooled || status=1
[ "$status" -eq 0 ] && echo "conversion gate: PASS" || echo "conversion gate: FAIL"
exit "$status"
