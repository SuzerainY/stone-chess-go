#!/bin/sh
# Plays the Phase 2 evidence matches with fastchess and checks their rules. Usage: evidence.sh first-search|stress|stress-1mb|conversion|conversion-60 <fastchess> <stone> <randommover|book.pgn|endgamestarts> <out-dir> [concurrency]

set -f

default_concurrency=7
book_seed=20261207
starts_seed=1
starts_per_ending=50
checks="$(dirname "$0")/check-games.sh"
starts_check="$(dirname "$0")/check-starts.sh"
log_options=level=warn

usage() {
    echo "usage: evidence.sh first-search|stress|stress-1mb|conversion|conversion-60 <fastchess> <stone> <randommover|book.pgn|endgamestarts> <out-dir> [concurrency]" >&2
    exit 2
}

absolute() {
    dir=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd) && echo "$dir/$(basename -- "$1")"
}

[ $# -eq 5 ] || [ $# -eq 6 ] || usage
suite=$1
fastchess=$2
stone=$3
input=$4
out=$5
concurrency=${6:-$default_concurrency}

case $concurrency in
    '' | 0 | *[!0-9]*) usage ;;
esac
[ -x "$fastchess" ] && [ -x "$stone" ] && [ -f "$input" ] || usage
mkdir -p "$out" || exit 2
fastchess=$(absolute "$fastchess") && stone=$(absolute "$stone") && input=$(absolute "$input") &&
    out=$(CDPATH= cd -- "$out" && pwd) || exit 2

play() {
    name=$1
    games=$2
    rule=$3
    shift 3
    echo "== $name: $games games"
    "$fastchess" "$@" -concurrency "$concurrency" \
        -pgnout file="$out/$name.pgn" append=false -events file="$out/$name.ndjson" \
        -config outname="$out/$name-config.json" -log file="$out/$name.log" $log_options append=false \
        > "$out/$name.txt" 2>&1
    played=$?
    sh "$checks" "$out/$name.ndjson" "$games" $rule | tee "$out/$name-check.txt"
    checked=$(tail -n 1 "$out/$name-check.txt")
    [ "$played" -eq 0 ] || echo "FAIL fastchess exited with status $played; see $out/$name.txt"
    [ "$played" -eq 0 ] && [ "$checked" = PASS ]
}

first_search() {
    play first-search-10+0.1 200 "score Stone 99" \
        -engine cmd="$stone" name=Stone -engine cmd="$input" name=RandomMover \
        -each proto=uci tc=10+0.1 -rounds 100 -repeat
    fast=$?
    play first-search-3+0 100 "score Stone 0" \
        -engine cmd="$stone" name=Stone -engine cmd="$input" name=RandomMover \
        -each proto=uci tc=3+0 -rounds 50 -repeat
    blitz=$?
    [ "$fast" -eq 0 ] && [ "$blitz" -eq 0 ]
}

stress_match() {
    play "$1" $(($2 * 2)) clean \
        -engine cmd="$stone" name=Stone-A -engine cmd="$stone" name=Stone-B \
        -each proto=uci tc=10+0 $3 -openings file="$input" format=pgn order=random -srand "$book_seed" \
        -rounds "$2" -repeat
}

stress() {
    stress_match stress 250
}

stress_1mb() {
    stress_match stress-1mb 75 option.Hash=1
}

conversion() {
    name=$1
    starts="$out/$name-starts.epd"
    generated=$("$input" -ending krk -n "$starts_per_ending" -seed "$starts_seed" &&
        "$input" -ending kqk -n "$starts_per_ending" -seed "$starts_seed") || return 1
    echo "$generated" | CLOCK=$2 awk '{ $5 = ENVIRON["CLOCK"]; print }' > "$starts"
    log_options="level=trace engine=true"
    play "$name" $((2 * starts_per_ending)) "mates 98" \
        -engine cmd="$stone" name=Stone-A -engine cmd="$stone" name=Stone-B \
        -each proto=uci tc=10+0.1 -openings file="$starts" format=epd order=sequential \
        -rounds $((2 * starts_per_ending)) -games 1
    mated=$?
    sh "$starts_check" "$out/$name.ndjson" "$starts" "$out/$name.log" | tee "$out/$name-starts.txt"
    [ "$mated" -eq 0 ] && [ "$(tail -n 1 "$out/$name-starts.txt")" = PASS ]
}

case $suite in
    first-search) first_search ;;
    stress) stress ;;
    stress-1mb) stress_1mb ;;
    conversion) conversion conversion 0 ;;
    conversion-60) conversion conversion-60 60 ;;
    *) usage ;;
esac
status=$?
[ "$status" -eq 0 ] && echo "evidence $suite: PASS" || echo "evidence $suite: FAIL"
exit "$status"
