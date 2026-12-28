#!/bin/sh
# Runs match-nps.sh on small event streams and checks each engine's speed, the moves it counts and its refusals. Usage: match-nps_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/match-nps.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

check() {
    if [ "$2" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: got \"$2\", want \"$3\""
        failures=$((failures + 1))
    fi
}

move() {
    printf '{"event":"move","game":1,"ply":9,"side":"white","engine":"%s","move":"e2e4","time_ms":%s,"score":{"cp":12},"depth":11,"nodes":%s,"nps":1,"pv":["e2e4"]}\n' \
        "$1" "$2" "$3"
}

{
    printf '{"event":"game_started","game":1,"white":"Zeta","black":"Alpha"}\n'
    move Zeta 100 300000
    move Alpha 200 400000
    move Zeta 300 500000
    move Alpha 1000 19999
    move Zeta 49 900000
    printf '{"event":"game_finished","game":1,"result":"1-0","termination":"normal"}\n'
} > "$tmp/events.ndjson"
check "each engine's speed is its nodes over its time, engines in name order" "$(sh "$script" "$tmp/events.ndjson")" \
    "match NPS: Alpha 2.00M over 1 moves, Zeta 2.00M over 2 moves (moves of at least 20000 nodes and 50 ms)"

move Solo 50 20000 > "$tmp/edge.ndjson"
check "a move of exactly 20,000 nodes and 50 ms counts" "$(sh "$script" "$tmp/edge.ndjson")" \
    "match NPS: Solo 0.40M over 1 moves (moves of at least 20000 nodes and 50 ms)"

printf '{"event":"game_started","game":1,"white":"A","black":"B"}\n' > "$tmp/none.ndjson"
move A 10 1000 >> "$tmp/none.ndjson"
check "a stream with no move to count says so" "$(sh "$script" "$tmp/none.ndjson")" \
    "match NPS: no moves of at least 20000 nodes and 50 ms"
sh "$script" "$tmp/none.ndjson" > /dev/null
check "a stream with no move to count exits 1" "$?" 1

sh "$script" 2> "$tmp/usage"
check "no argument exits 2" "$?" 2
check "no argument prints usage" "$(cat "$tmp/usage")" "usage: match-nps.sh <events.ndjson>"
sh "$script" "$tmp/absent.ndjson" 2> /dev/null
check "a missing file exits 2" "$?" 2

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
