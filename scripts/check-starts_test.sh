#!/bin/sh
# Runs check-starts.sh on small event streams and engine logs and checks its verdicts. Usage: check-starts_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-starts.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

clock60="4k3/8/8/3K4/4P3/8/8/8 w - - 60 1"
lucena="1K1k4/1P6/8/8/8/8/r7/2R5 w - - 70 1"
printf '%s\n%s\n' "$clock60" "$lucena" > "$tmp/starts"

events() {
    for start in "$@"; do
        printf '{"event":"game_started","game":1,"white":"A","black":"B","start_fen":"%s","opening":[]}\n' "$start"
    done > "$tmp/events"
}

log() {
    printf '%s\n' "$@" > "$tmp/log"
}

check() {
    want="$1"
    name="$2"
    pattern="$3"
    sh "$script" "$tmp/events" "$tmp/starts" "$tmp/log" > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/output"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

events "$clock60" "$lucena"
log "[10:00:00.000001] <  1> A <--- position fen $clock60" \
    "[10:00:00.000002] <  1> A ---> bestmove d5e6" \
    "[10:00:00.000003] <  1> B <--- position fen $clock60 moves d5e6" \
    "[10:00:00.000004] <  2> A <--- position fen $lucena moves c1c4 a2a3"
check 0 "starts and commands as written pass" "^PASS$"
check 0 "a pass says what it checked" "^Every game started, and every engine was sent its start, exactly as written[.]$"

printf '[10:00:00.000001] <  1> A <--- position fen %s\r\n' "$clock60" > "$tmp/log"
check 0 "a log line ending in a carriage return is read" "^PASS$"

events "4k3/8/8/3K4/4P3/8/8/8 w - - 0 1"
log "[10:00:00.000001] <  1> A <--- position fen $clock60"
check 1 "a game started with the clock reset fails" "^FAIL game 1 started from 4k3/8/8/3K4/4P3/8/8/8 w - - 0 1$"

events "$clock60"
log "[10:00:00.000001] <  1> A <--- position fen 4k3/8/8/3K4/4P3/8/8/8 w - - 0 1 moves d5e6"
check 1 "an engine sent the clock reset fails" "^FAIL an engine was sent: position fen 4k3/8/8/3K4/4P3/8/8/8 w - - 0 1 moves d5e6$"

log "[10:00:00.000001] <  1> A <--- position startpos moves e2e4"
check 1 "an engine sent the start position fails" "^FAIL an engine was sent: position startpos moves e2e4$"

log "[10:00:00.000001] <  1> A <--- position fen $clock60 extra"
check 1 "an engine sent text after the start fails" "^FAIL an engine was sent: position fen"

log "[10:00:00.000001] <  1> A <--- uci"
check 1 "a log without a position command fails" "holds no position command"

: > "$tmp/events"
log "[10:00:00.000001] <  1> A <--- position fen $clock60"
check 1 "an event stream without a game fails" "^FAIL no game started$"

sh "$script" "$tmp/events" "$tmp/starts" > /dev/null 2>&1
if [ $? -eq 2 ]; then
    echo "ok   a missing log argument prints usage"
else
    echo "FAIL a missing log argument prints usage"
    failures=$((failures + 1))
fi

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
