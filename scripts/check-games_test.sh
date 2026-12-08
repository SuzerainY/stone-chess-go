#!/bin/sh
# Runs check-games.sh on canned fastchess event streams and checks each exit status and verdict. Usage: check-games_test.sh

script="$(dirname "$0")/check-games.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
start='rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1'
krk='8/8/4k3/7R/8/8/8/7K w - - 0 1'

expect() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    sh "$script" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/out"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

started() {
    printf '{"event":"game_started","game":%d,"round":%d,"white":"%s","black":"%s","start_fen":"%s","opening":[],"wtime":10100,"btime":10100,"tc":"10+0.1"}\n' \
        "$1" "$1" "$2" "$3" "$4"
}

finished() {
    printf '{"event":"game_finished","game":%d,"result":"%s","termination":"%s","reason":"%s","plies":41,"pgn_game_id":%d}\n' \
        "$1" "$2" "$3" "$4" "$1"
}

completed() {
    printf '{"event":"tournament_finished","reason":"completed","resumable":false}\n'
}

{
    printf '{"event":"tournament_started","schema":1,"version":"alpha 1.8.3","total_games":4}\r\n'
    started 1 Stone RandomMover "$start"; finished 1 1-0 normal "White mates"
    started 2 RandomMover Stone "$start"; finished 2 0-1 normal "Black mates"
    started 3 Stone RandomMover "$start"; finished 3 1/2-1/2 normal "Draw by 3-fold repetition"
    started 4 RandomMover Stone "$start"; finished 4 1-0 normal "White mates"
    completed
} > "$tmp/mixed"

{
    started 1 Stone RandomMover "$start"; finished 1 1-0 normal "White mates"
    started 2 RandomMover Stone "$start"; finished 2 0-1 normal "Black mates"
    completed
} > "$tmp/wins"

{
    started 1 Stone RandomMover "$start"; finished 1 0-1 illegal_move "White makes an illegal move"
    started 2 RandomMover Stone "$start"; finished 2 1-0 time_forfeit "Black loses on time (110ms overrun)"
    completed
} > "$tmp/forfeits"

{
    started 1 Stone RandomMover "$start"
    printf '{"event":"game_finished","game":1,"result":"0-1","termination":"disconnect","reason":"White disconnects","plies":1}\n'
    printf '{"event":"tournament_finished","reason":"interrupted","resumable":true}\n'
} > "$tmp/crash"

{
    started 1 Stone-A Stone-B "$krk"; finished 1 1-0 normal "White mates"
    started 2 Stone-B Stone-A "$krk"; finished 2 1/2-1/2 normal "Draw by fifty moves rule"
    started 3 Stone-A Stone-B "$krk"; finished 3 1-0 normal "White mates"
    started 4 Stone-B Stone-A "$krk"; finished 4 0-1 normal "Black mates"
    completed
} > "$tmp/conversion"

{
    started 1 Stone-A Stone-B "$krk"; finished 1 1-0 adjudication "Draw by adjudication"
    completed
} > "$tmp/adjudicated"

for decision in sprt_h0 sprt_h1; do
    {
        started 1 New Base "$start"; finished 1 1-0 normal "White mates"
        started 2 Base New "$start"; finished 2 1/2-1/2 normal "Draw by 3-fold repetition"
        started 3 New Base "$start"
        printf '{"event":"tournament_finished","reason":"%s","resumable":false}\n' "$decision"
    } > "$tmp/$decision"
done

expect 2 "no arguments prints usage" "usage"
expect 2 "missing event file prints usage" "usage" "$tmp/absent" 4 clean
expect 2 "non-numeric game count prints usage" "usage" "$tmp/mixed" four clean
expect 2 "unknown rule prints usage" "usage" "$tmp/mixed" 4 elo
expect 2 "score without an engine prints usage" "usage" "$tmp/mixed" 4 score 99
expect 2 "score with a non-numeric minimum prints usage" "usage" "$tmp/mixed" 4 score Stone high
expect 2 "mates without a minimum prints usage" "usage" "$tmp/mixed" 4 mates
expect 2 "clean with extra arguments prints usage" "usage" "$tmp/mixed" 4 clean 1
expect 0 "normal games pass clean" "^PASS$" "$tmp/mixed" 4 clean
awk '{ printf "%s\r\n", $0 }' "$tmp/mixed" > "$tmp/mixed-crlf"
expect 0 "CRLF event lines are read" "Stone scored 2.5 of 4" "$tmp/mixed-crlf" 4 score Stone 62
expect 1 "fewer games than expected fail" "FAIL 4 games finished, want 5" "$tmp/mixed" 5 clean
expect 0 "Stone scores 2.5 of 4 from either colour" "Stone scored 2.5 of 4 \(62.50%\)" "$tmp/mixed" 4 score Stone 62
expect 1 "a score below the minimum fails" "FAIL Stone scored below 63%" "$tmp/mixed" 4 score Stone 63
expect 0 "every win passes 99%" "Stone scored 2 of 2 \(100.00%\)" "$tmp/wins" 2 score Stone 99
expect 0 "a draw is listed for review" "^review game 3, Stone \(White\) vs RandomMover \(Black\) from rnbqkbnr/.*: 1/2-1/2, Draw by 3-fold repetition$" "$tmp/mixed" 4 score Stone 0
expect 0 "a loss is listed for review" "^review game 4, RandomMover \(White\) vs Stone \(Black\)" "$tmp/mixed" 4 score Stone 0
expect 1 "an illegal move fails" "^FAIL crash, illegal move or time loss in game 1, .*White makes an illegal move$" "$tmp/forfeits" 2 clean
expect 1 "a time loss fails even with the score met" "^FAIL crash, illegal move or time loss in game 2, .*loses on time" "$tmp/forfeits" 2 score RandomMover 0
expect 1 "a disconnect fails" "^FAIL crash, illegal move or time loss in game 1, .*White disconnects$" "$tmp/crash" 1 clean
expect 1 "an interrupted tournament fails" "ended with reason \"interrupted\"" "$tmp/crash" 1 clean
expect 0 "a run that SPRT stopped with H1 passes clean, without the game it cut short" "^PASS$" "$tmp/sprt_h1" 2 clean
expect 0 "a run that SPRT stopped with H0 passes clean" "^PASS$" "$tmp/sprt_h0" 2 clean
expect 1 "an adjudicated game fails" "^FAIL crash, illegal move or time loss in game 1" "$tmp/adjudicated" 1 clean
expect 0 "three mates of four pass 75%" "3 of 4 games ended in checkmate \(75.00%\)" "$tmp/conversion" 4 mates 75
expect 1 "three mates of four fail 98%" "FAIL fewer than 98% of the games ended in checkmate" "$tmp/conversion" 4 mates 98
expect 0 "a game without mate is listed for review" "^review game 2, Stone-B \(White\) vs Stone-A \(Black\) from $krk: 1/2-1/2, Draw by fifty moves rule$" "$tmp/conversion" 4 mates 0

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
