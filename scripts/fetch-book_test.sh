#!/bin/sh
# Runs fetch-book.sh against a fake curl and checks that it refuses anything but the pinned book. Usage: fetch-book_test.sh

script="$(dirname "$0")/fetch-book.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
FAKE_LOG="$tmp/curl-args"
export FAKE_LOG

mkdir "$tmp/bin"
cat > "$tmp/bin/curl" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" > "$FAKE_LOG"
while [ $# -gt 0 ]; do
    [ "$1" = -o ] && out=$2
    shift
done
[ -z "$FAKE_CURL_STATUS" ] || exit "$FAKE_CURL_STATUS"
printf 'not the book\n' > "$out"
EOF
chmod +x "$tmp/bin/curl"

expect() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    rm -rf "$tmp/book"
    PATH="$tmp/bin:$PATH" sh "$script" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/out"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

nothing_written() {
    if [ -e "$tmp/book" ]; then
        echo "FAIL $1: $tmp/book was created"
        failures=$((failures + 1))
    else
        echo "ok   $1"
    fi
}

expect 2 "no arguments print usage" "usage"
expect 2 "two directories print usage" "usage" "$tmp/book" "$tmp/other"

expect 1 "a download with the wrong hash is refused" "SHA-256 is [0-9a-f]{64}, want 7e1e9dd1.*refusing" "$tmp/book"
nothing_written "a refused download writes nothing"

if grep -Fxq "https://raw.githubusercontent.com/official-stockfish/books/37751b08db745aa02babfa74056dd1168b9da803/8moves_v3.pgn.zip" "$FAKE_LOG"; then
    echo "ok   the download is pinned to commit 37751b0"
else
    echo "FAIL the download is not pinned to commit 37751b0"
    sed 's/^/     /' "$FAKE_LOG"
    failures=$((failures + 1))
fi

FAKE_CURL_STATUS=22 expect 1 "a failed download stops" "download failed" "$tmp/book"
nothing_written "a failed download writes nothing"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
