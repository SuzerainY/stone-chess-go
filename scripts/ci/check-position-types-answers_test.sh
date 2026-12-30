#!/bin/sh
# Runs check-position-types-answers.sh against fake programs, one per rule. Usage: check-position-types-answers_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-position-types-answers.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
fen="8/8/8/8/8/8/8/K6k w - - 0 1"

printf '# position types 2.0.0 abc\n# corpus\n# filler\n# CC0\nfen\ttypes\n%s\tmen-2-5\n' "$fen" > "$tmp/answers.tsv"
sha256sum < "$tmp/answers.tsv" | sed 's/ .*/  answers.tsv/' > "$tmp/pin"
printf '0000  answers.tsv\n' > "$tmp/wrong-pin"

fake() {
    cat > "$tmp/$1" <<FAKE
#!/bin/sh
if [ "\$1" = -answers ]; then
    cat "$tmp/answers.tsv"
    exit $2
fi
echo "position types 2.0.0 abc"
while read -r line; do
    printf '%s\n  %s\n' "\$line" "$3"
done
exit $4
FAKE
    chmod +x "$tmp/$1"
}

expect() {
    want="$1"
    name="$2"
    shift 2
    mkdir -p "$tmp/work"
    sh "$script" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

fake good 0 men-2-5 0
fake unreadable 0 men-2-5 1
fake other-types 0 men-6-7 0
fake no-answers 1 men-2-5 0

expect 2 "no arguments prints usage"
expect 0 "a program that writes the pinned answers and reads them back passes" "$tmp/good" "$tmp/pin" "$tmp/work"
expect 1 "answers that do not match the pin fail" "$tmp/good" "$tmp/wrong-pin" "$tmp/work"
expect 1 "a FEN answered with an error fails" "$tmp/unreadable" "$tmp/pin" "$tmp/work"
expect 1 "FENs that read back to other types fail" "$tmp/other-types" "$tmp/pin" "$tmp/work"
expect 1 "a program whose -answers fails fails" "$tmp/no-answers" "$tmp/pin" "$tmp/work"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
