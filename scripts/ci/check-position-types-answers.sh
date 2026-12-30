#!/bin/sh
# Checks that a built position-types program writes the pinned answers.tsv and reads every FEN in it back to the same types. Usage: check-position-types-answers.sh <program> <pin-file> <work-dir>

if [ $# -ne 3 ]; then
    echo "usage: check-position-types-answers.sh <program> <pin-file> <work-dir>" >&2
    exit 2
fi
program=$1
pin=$2
work=$3
header=5

fail() {
    echo "::error::$program: $1"
    exit 1
}

"$program" -answers > "$work/answers.tsv" || fail "-answers failed"
got=$(sha256sum < "$work/answers.tsv" | cut -d ' ' -f 1)
want=$(cut -d ' ' -f 1 < "$pin")
[ "$got" = "$want" ] || fail "answers.tsv hashes to $got, but $pin pins $want"
tail -n +$((header + 1)) "$work/answers.tsv" > "$work/rows.tsv"
cut -f 1 < "$work/rows.tsv" | "$program" > "$work/replies.txt" || fail "some FENs of answers.tsv were answered with an error"
awk 'NR == 1 { next }
    /^  / { types = types sep substr($0, 3); sep = " "; next }
    { if (fen != "") print fen "\t" types; fen = $0; types = ""; sep = "" }
    END { if (fen != "") print fen "\t" types }' "$work/replies.txt" > "$work/read-back.tsv"
cmp -s "$work/rows.tsv" "$work/read-back.tsv" || fail "the FENs of answers.tsv read back to other types"
echo "$program: answers.tsv matches $pin, and its $(wc -l < "$work/rows.tsv" | tr -d ' ') FENs read back to their types."
