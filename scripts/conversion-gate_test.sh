#!/bin/sh
# Runs conversion-gate.sh against a fake fastchess and checks its arguments, its checks of each start and its verdicts. Usage: conversion-gate_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/conversion-gate.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
FAKE_LOG="$tmp/fastchess-args"
FAKE_COUNTS="$tmp/counts"
export FAKE_LOG FAKE_COUNTS

cat > "$tmp/fastchess" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" -- >> "$FAKE_LOG"
first= second= swap=1
while [ $# -gt 0 ]; do
    case $1 in
        -rounds) rounds=$2 ;;
        -noswap) swap= ;;
        -events) events=${2#file=} ;;
        -log) log=${2#file=} ;;
        -openings) openings=${2#file=} ;;
        name=*) [ -z "$first" ] && first=${1#name=} || second=${1#name=} ;;
    esac
    shift
done
[ -n "$FAKE_SWAP" ] && swap=1
read -r fen < "$openings"
key=$(basename "$openings" .epd)
key=${key%-*}
id=${key%%-*}
played=$(cat "$FAKE_COUNTS/$key" 2> /dev/null || echo 0)
start=$fen
[ -n "$FAKE_RESET_CLOCK" ] && start=$(echo "$fen" | awk '{ $5 = 0; print }')
sent=$start
[ -n "$FAKE_RESET_LOG_CLOCK" ] && sent=$(echo "$fen" | awk '{ $5 = 0; print }')
: > "$log"
game=1
while [ "$game" -le "$rounds" ]; do
    white=$first black=$second
    [ -n "$swap" ] && [ $((game % 2)) -eq 0 ] && white=$second black=$first
    player=$white mover=1-0 loser=0-1
    [ "$player" = Opponent ] && player=$black mover=0-1 loser=1-0
    eval "wins=\${FAKE_WINS_${id}_$player:-\${FAKE_WINS_$player:-0}} losses=\${FAKE_LOSSES_$player:-0}"
    played=$((played + 1))
    result=1/2-1/2
    [ "$played" -le $((wins + losses)) ] && result=$loser
    [ "$played" -le "$wins" ] && result=$mover
    printf '{"event":"game_started","game":%d,"round":%d,"white":"%s","black":"%s","start_fen":"%s"}\n' \
        "$game" "$game" "$white" "$black" "$start"
    printf '{"event":"game_finished","game":%d,"result":"%s","termination":"%s","reason":"fake"}\n' \
        "$game" "$result" "${FAKE_TERMINATION:-normal}"
    if [ -z "$FAKE_NO_LOG" ]; then
        printf '[12:00:00.000000] <%3d> %s <--- position fen %s\r\n' "$game" "$white" "$sent" >> "$log"
        printf '[12:00:00.000100] <%3d> %s ---> bestmove a1a2\n' "$game" "$white" >> "$log"
        printf '[12:00:00.000200] <%3d> %s <--- position fen %s moves a1a2\n' "$game" "$black" "$sent" >> "$log"
    fi
    game=$((game + 1))
done > "$events"
echo "$played" > "$FAKE_COUNTS/$key"
echo '{"event":"tournament_finished","reason":"completed","resumable":false}' >> "$events"
exit "${FAKE_STATUS:-0}"
EOF

printf '#!/bin/sh\n' > "$tmp/scaled"
printf '#!/bin/sh\n' > "$tmp/unscaled"
chmod +x "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled"

g1="8/6k1/7r/5p2/5p2/3K3p/7R/8 w - - 0 70"
g5="4k3/8/8/3K4/4P3/8/8/8 w - - 60 1"
c1="8/8/8/4k3/8/4K3/4P3/8 w - - 0 1"
i1="8/8/8/8/3k4/8/2r5/4K2Q w - - 0 1"
{
    echo "G1 win-b $g1"
    echo "G5 win-w $g5"
    echo "C1 hold-b $c1"
    echo "I1 info-w $i1"
} > "$tmp/gate.txt"

gate_with() {
    echo "$1" > "$tmp/bad.txt"
    echo "$tmp/fastchess $tmp/scaled $tmp/unscaled $tmp/bad.txt $tmp/out"
}

run() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    : > "$FAKE_LOG"
    rm -rf "$tmp/out" "$FAKE_COUNTS"
    mkdir "$FAKE_COUNTS"
    sh "$script" "$@" > "$tmp/output" 2>&1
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

first_engine() {
    got=$(awk -v arm="$2" '$0 == "file=" arm { found = 1 } $0 == "--" { if (found) { print engine; exit } engine = "" }
        /^cmd=/ && engine == "" { engine = substr($0, 5) }' "$FAKE_LOG")
    if [ "$got" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: the first engine is \"$got\", want \"$3\""
        failures=$((failures + 1))
    fi
}

blocks_in_order() {
    got=$(awk -v id="$2" 'index($0, "file=") == 1 && $0 ~ ("/" id "-[A-Za-z]+-[0-9]+[.]epd$") {
        n = split($0, part, "/"); printf "%s ", part[n] }' "$FAKE_LOG")
    if [ "$got" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: the blocks ran as \"$got\", want \"$3\""
        failures=$((failures + 1))
    fi
}

same_line() {
    if [ "$(cat "$2")" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: $2 holds \"$(cat "$2")\", want \"$3\""
        failures=$((failures + 1))
    fi
}

gate="$tmp/fastchess $tmp/scaled $tmp/unscaled $tmp/gate.txt $tmp/out"

run 2 "no arguments print usage" "usage"
run 2 "a zero concurrency prints usage" "usage" $gate 0
run 2 "a non-numeric concurrency prints usage" "usage" $gate three
run 2 "a missing unscaled build prints usage" "usage" "$tmp/fastchess" "$tmp/scaled" "$tmp/absent" "$tmp/gate.txt" "$tmp/out"
run 2 "a missing gate file prints usage" "usage" "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/absent" "$tmp/out"
run 2 "a four-field FEN is refused" "not <id> <role> <six-field FEN>" $(gate_with "G1 win-w 8/8/8/8/8/8/8/K1k5 w - -")
run 2 "a FEN without a move number is refused" "not <id> <role> <six-field FEN>" \
    $(gate_with "G1 win-w 8/8/8/8/8/8/8/K1k5 w - - 0")
run 2 "a clock that is not a count is refused" "not <id> <role> <six-field FEN>" \
    $(gate_with "G1 win-w 8/8/8/8/8/8/8/K1k5 w - - x 1")
run 2 "an unknown role is refused" "not <id> <role> <six-field FEN>" $(gate_with "G1 draw-w $c1")
run 2 "an extra field is refused" "not <id> <role> <six-field FEN>" $(gate_with "G1 win-w $c1 extra")
run 2 "a blank line is refused" "not <id> <role> <six-field FEN>" $(gate_with "")
: > "$tmp/empty.txt"
run 2 "an empty gate file is refused" "is empty" "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/empty.txt" "$tmp/out"
printf 'C1 hold-b %s\r\n' "$c1" > "$tmp/crlf.txt"
run 2 "a line ending in a carriage return is refused" "not <id> <role> <six-field FEN>" \
    "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/crlf.txt" "$tmp/out"
printf 'G1 win-w %s\nG1 win-b %s\n' "$c1" "$g1" > "$tmp/twice.txt"
run 2 "an id used twice is refused" "G1 appears twice" "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/twice.txt" "$tmp/out"

export FAKE_WINS_Scaled=36 FAKE_WINS_Unscaled=40
passed "the gate passes when the scaled build wins a little less" "conversion gate: PASS" $gate
passed "a win for Black is counted for Black over all blocks" \
    "^G1 win-b: scaled won 36 of 40, unscaled won 40 of 40; pass \(at most 8 fewer\)$" $gate
passed "a win for White is counted for White over all blocks" "^G5 win-w: scaled won 36 of 40, unscaled won 40 of 40; pass" $gate
passed "the win positions are pooled" \
    "^pooled over the win positions: scaled won 72, unscaled won 80; pass \(at most 14 fewer\)$" $gate
passed "a held position with no losses passes" "^C1 hold-b: scaled lost 0 of 40, unscaled lost 0 of 40; pass$" $gate
passed "an information position is reported and not pooled" \
    "^I1 info-w: scaled won 36 of 40, unscaled won 40 of 40 \(information\)$" $gate
option "each block plays 10 rounds" -rounds 10
option "each block plays each round once" -games 1
argument "no block swaps colours" "-noswap"
argument "each block plays 10+0.1" "tc=10+0.1"
argument "each block plays its start in order" "order=sequential"
argument "each block logs what the engines are sent" "engine=true"
argument "each block logs at trace level" "level=trace"
option "the default concurrency is 3" -concurrency 3
blocks_in_order "the builds alternate in blocks of 10" G1 \
    "G1-Scaled-1.epd G1-Unscaled-1.epd G1-Scaled-2.epd G1-Unscaled-2.epd G1-Scaled-3.epd G1-Unscaled-3.epd G1-Scaled-4.epd G1-Unscaled-4.epd "
same_line "the start file holds the FEN with its clock as written" "$tmp/out/G5-Scaled-1.epd" "$g5"
first_engine "the scaled build plays White where White wins" "$tmp/out/G5-Scaled-1.epd" "$tmp/scaled"
first_engine "the defender plays White where Black wins" "$tmp/out/G1-Scaled-1.epd" "$tmp/unscaled"
first_engine "the defender is the unscaled build" "$tmp/out/G1-Unscaled-1.epd" "$tmp/unscaled"
first_engine "the attacker plays White where Black holds" "$tmp/out/C1-Scaled-1.epd" "$tmp/unscaled"
passed "the concurrency argument is passed on" "conversion gate: PASS" $gate 6
option "the concurrency reaches fastchess" -concurrency 6

FAKE_WINS_G1_Scaled=32 passed "a position 8 wins short passes" "^G1 win-b: scaled won 32 of 40, unscaled won 40 of 40; pass" $gate
FAKE_WINS_G1_Scaled=31 FAKE_WINS_G5_Scaled=40 failed "a position 9 wins short fails the gate" \
    "^G1 win-b: scaled won 31 of 40, unscaled won 40 of 40; FAIL" $gate
FAKE_WINS_G1_Scaled=31 FAKE_WINS_G5_Scaled=40 failed "a position 9 wins short fails though the pool passes" \
    "^pooled over the win positions: scaled won 71, unscaled won 80; pass" $gate
FAKE_WINS_G1_Scaled=33 FAKE_WINS_G5_Scaled=33 passed "a pool 14 wins short passes" \
    "^pooled over the win positions: scaled won 66, unscaled won 80; pass" $gate
FAKE_WINS_G1_Scaled=33 FAKE_WINS_G5_Scaled=32 failed "a pool 15 wins short fails the gate" \
    "^pooled over the win positions: scaled won 65, unscaled won 80; FAIL" $gate
printf 'C1 hold-b %s\nG5 win-w %s' "$c1" "$g5" > "$tmp/unended.txt"
passed "a last line without a newline is played" "^G5 win-w: scaled won 36 of 40" \
    "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/unended.txt" "$tmp/out"
echo "I1 info-w $i1" > "$tmp/info.txt"
FAKE_WINS_Scaled=0 passed "an information position passes whatever it scores" "^I1 info-w: scaled won 0 of 40" \
    "$tmp/fastchess" "$tmp/scaled" "$tmp/unscaled" "$tmp/info.txt" "$tmp/out"
FAKE_WINS_Scaled=0 FAKE_LOSSES_Scaled=1 failed "a held position fails when the scaled build loses one game" \
    "^C1 hold-b: scaled lost 1 of 40, unscaled lost 0 of 40; FAIL" $gate
FAKE_WINS_Unscaled=0 FAKE_LOSSES_Unscaled=1 failed "a held position fails when the unscaled build loses one game" \
    "^C1 hold-b: scaled lost 0 of 40, unscaled lost 1 of 40; FAIL" $gate

FAKE_RESET_CLOCK=1 failed "a fastchess that resets the clock to 0 fails the gate" \
    "FAIL game 1 started from 4k3/8/8/3K4/4P3/8/8/8 w - - 0 1" $gate
FAKE_RESET_LOG_CLOCK=1 failed "an engine sent the clock reset to 0 fails the gate" \
    "FAIL an engine was sent: position fen 4k3/8/8/3K4/4P3/8/8/8 w - - 0 1" $gate
FAKE_NO_LOG=1 failed "a log without the engines' input fails the gate" "holds no position command" $gate
FAKE_SWAP=1 failed "a build on the wrong side fails the gate" "FAIL game 2 had Scaled as White and Opponent as Black" $gate
FAKE_TERMINATION=time_forfeit failed "a time loss fails the gate" "FAIL G1 Scaled block 1: the games are not clean" $gate
FAKE_STATUS=1 failed "a fastchess failure fails the gate" "FAIL G1 Scaled block 1: fastchess exited with status 1" $gate

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
