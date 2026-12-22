#!/bin/sh
# Runs evidence.sh against a fake fastchess and checks its arguments, outputs and verdicts. Usage: evidence_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/evidence.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
dir=.
FAKE_LOG="$tmp/fastchess-args"
export FAKE_LOG

cat > "$tmp/fastchess" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" -- >> "$FAKE_LOG"
rounds=0
games=2
while [ $# -gt 0 ]; do
    case $1 in
        -rounds) rounds=$2 ;;
        -games) games=$2 ;;
        -events) events=${2#file=} ;;
        -log) log=${2#file=} ;;
        format=epd) epd=$openings ;;
        file=*) openings=${1#file=} ;;
        name=*) [ -z "$white" ] && white=${1#name=} || black=${1#name=} ;;
    esac
    shift
done
: > "$log"
game=1
while [ "$game" -le $((rounds * games)) ]; do
    start="8/8/8/8/8/8/8/8 w - - 0 1"
    [ -n "$epd" ] && start=$(awk -v n="$game" 'NR == n' "$epd")
    [ -n "$FAKE_RESET_CLOCK" ] && start=$(echo "$start" | awk '{ $5 = 0; print }')
    printf '[12:00:00.000000] <%3d> %s <--- position fen %s\n' "$game" "$white" "$start" >> "$log"
    printf '{"event":"game_started","game":%d,"white":"%s","black":"%s","start_fen":"%s"}\n' \
        "$game" "$white" "$black" "$start"
    printf '{"event":"game_finished","game":%d,"result":"%s","termination":"%s","reason":"%s"}\n' \
        "$game" "$FAKE_RESULT" "${FAKE_TERMINATION:-normal}" "$FAKE_REASON"
    game=$((game + 1))
done > "$events"
echo '{"event":"tournament_finished","reason":"completed","resumable":false}' >> "$events"
exit "${FAKE_STATUS:-0}"
EOF

cat > "$tmp/endgamestarts" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" >> "$FAKE_LOG"
i=0
while [ "$i" -lt "$4" ]; do
    echo "start-$2-$i w - - 0 1"
    i=$((i + 1))
done
EOF

printf '#!/bin/sh\n' > "$tmp/stone"
printf '#!/bin/sh\n' > "$tmp/randommover"
printf '[Event "book"]\n' > "$tmp/book.pgn"
chmod +x "$tmp/fastchess" "$tmp/endgamestarts" "$tmp/stone" "$tmp/randommover"

run() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    : > "$FAKE_LOG"
    rm -rf "$tmp/out"
    (cd "$dir" && sh "$script" "$@") > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/output"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

passed() {
    run 0 "$@"
}

failed() {
    run 1 "$@"
}

argument() {
    if grep -Fxq -- "$2" "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no argument \"$2\""
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

option() {
    if awk -v flag="$2" -v value="$3" 'previous == flag && $0 == value { found = 1 } { previous = $0 } END { exit !found }' "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no \"$2 $3\" in the arguments"
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

no_argument() {
    if grep -q -- "$2" "$FAKE_LOG"; then
        echo "FAIL $1: an argument matches \"$2\""
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    else
        echo "ok   $1"
    fi
}

lines() {
    if [ "$(grep -c . "$2")" -eq "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: $2 has $(grep -c . "$2") lines, want $3"
        failures=$((failures + 1))
    fi
}

clocks() {
    if awk -v clock="$3" '$5 != clock { bad = 1 } END { exit bad }' "$2"; then
        echo "ok   $1"
    else
        echo "FAIL $1: a line of $2 has another clock"
        failures=$((failures + 1))
    fi
}

suite() {
    case $1 in
        first-search | elo) echo "$1 $tmp/fastchess $tmp/stone $tmp/randommover $tmp/out" ;;
        stress | stress-1mb) echo "$1 $tmp/fastchess $tmp/stone $tmp/book.pgn $tmp/out" ;;
        conversion | conversion-60) echo "$1 $tmp/fastchess $tmp/stone $tmp/endgamestarts $tmp/out" ;;
    esac
}

run 2 "no arguments print usage" "usage"
run 2 "an unknown suite prints usage" "usage" $(suite elo)
run 2 "a zero concurrency prints usage" "usage" $(suite stress) 0
run 2 "a non-numeric concurrency prints usage" "usage" $(suite stress) four
run 2 "a missing fastchess prints usage" "usage" stress "$tmp/absent" "$tmp/stone" "$tmp/book.pgn" "$tmp/out"
run 2 "a missing book prints usage" "usage" stress "$tmp/fastchess" "$tmp/stone" "$tmp/absent.pgn" "$tmp/out"

export FAKE_RESULT=1-0 FAKE_REASON="White mates"
passed "first search passes when Stone wins every game" "evidence first-search: PASS" $(suite first-search)
argument "first search plays 10+0.1" "tc=10+0.1"
option "first search plays 100 rounds" -rounds 100
argument "first search plays 3+0" "tc=3+0"
option "first search plays 50 rounds at 3+0" -rounds 50
argument "the random mover is the opponent" "cmd=$tmp/randommover"
option "the default concurrency is 7" -concurrency 7
argument "every game is saved" "file=$tmp/out/first-search-10+0.1.pgn"
lines "both first-search event streams are written" "$tmp/out/first-search-3+0.ndjson" 201

dir=$tmp
passed "relative paths are accepted" "evidence first-search: PASS" first-search fastchess stone randommover out
argument "a relative engine path is made absolute" "cmd=$tmp/stone"
argument "a relative opponent path is made absolute" "cmd=$tmp/randommover"
argument "a relative output directory is made absolute" "file=$tmp/out/first-search-3+0.pgn"
dir=.

export FAKE_RESULT=1/2-1/2 FAKE_REASON="Draw by 3-fold repetition"
failed "first search fails when Stone draws every game" "FAIL Stone scored below 99%" $(suite first-search)
failed "draws are listed for review" "^review game 200, Stone \(White\) vs RandomMover" $(suite first-search)

passed "stress passes when every game ends normally" "evidence stress: PASS" $(suite stress) 3
argument "stress uses the book" "file=$tmp/book.pgn"
argument "stress picks book lines at random" "order=random"
option "stress seeds the book order" -srand 20261207
argument "stress plays each line with both colours" "-repeat"
argument "stress plays 10+0" "tc=10+0"
option "stress plays 250 rounds" -rounds 250
option "the concurrency argument is passed on" -concurrency 3
no_argument "stress plays at the default Hash" "^option\.Hash="
lines "stress plays 500 games" "$tmp/out/stress.ndjson" 1001

passed "stress at 1 MB passes when every game ends normally" "evidence stress-1mb: PASS" $(suite stress-1mb)
argument "stress at 1 MB sets the Hash to 1 MB" "option.Hash=1"
option "stress at 1 MB plays 75 rounds" -rounds 75
argument "stress at 1 MB plays each line with both colours" "-repeat"
argument "stress at 1 MB plays 10+0" "tc=10+0"
option "stress at 1 MB seeds the book order" -srand 20261207
option "stress at 1 MB runs at the default concurrency" -concurrency 7
lines "stress at 1 MB plays 150 games" "$tmp/out/stress-1mb.ndjson" 301
FAKE_TERMINATION=time_forfeit failed "stress at 1 MB fails on a time loss" "^FAIL crash, illegal move or time loss" \
    $(suite stress-1mb)

FAKE_TERMINATION=time_forfeit failed "stress fails on a time loss" "^FAIL crash, illegal move or time loss" $(suite stress)
FAKE_STATUS=1 failed "stress fails when fastchess fails" "^FAIL fastchess exited with status 1" $(suite stress)

export FAKE_RESULT=1-0 FAKE_REASON="White mates"
passed "conversion passes when every game ends in mate" "evidence conversion: PASS" $(suite conversion)
option "conversion generates KRK starts" -ending krk
option "conversion generates KQK starts" -ending kqk
argument "conversion plays the starts in order" "order=sequential"
option "conversion plays each start once" -games 1
option "conversion plays 100 rounds" -rounds 100
option "conversion seeds the starts" -seed 1
option "conversion generates 50 starts per ending" -n 50
argument "conversion plays 10+0.1" "tc=10+0.1"
lines "conversion writes 50 KRK and 50 KQK starts" "$tmp/out/conversion-starts.epd" 100
lines "conversion plays 100 games" "$tmp/out/conversion.ndjson" 201
argument "conversion logs what the engines are sent" "engine=true"
passed "conversion checks every start as written" "Every game started, and every engine was sent its start" \
    $(suite conversion)
clocks "conversion keeps every start's clock at 0" "$tmp/out/conversion-starts.epd" 0

passed "conversion at clock 60 passes when every game ends in mate" "evidence conversion-60: PASS" \
    $(suite conversion-60)
lines "conversion at clock 60 writes 100 starts" "$tmp/out/conversion-60-starts.epd" 100
clocks "conversion at clock 60 sets every start's clock to 60" "$tmp/out/conversion-60-starts.epd" 60
argument "conversion at clock 60 logs what the engines are sent" "engine=true"
argument "conversion at clock 60 plays 10+0.1" "tc=10+0.1"
FAKE_RESET_CLOCK=1 failed "conversion at clock 60 fails when a start loses its clock" \
    "FAIL game 1 started from start-krk-0 w - - 0 1" $(suite conversion-60)

export FAKE_RESULT=1/2-1/2 FAKE_REASON="Draw by fifty moves rule"
failed "conversion fails when the games are drawn" "FAIL fewer than 98% of the games ended in checkmate" $(suite conversion)

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
