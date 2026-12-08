#!/bin/sh
# Plays an SPRT of HEAD against a base commit with fastchess and prints the trailer (CONTRIBUTING.md section 4). Usage: sprt.sh stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]

set -f

default_concurrency=7
max_rounds=50000
gainer_bounds="elo0=0 elo1=10"
nonreg_bounds="elo0=-5 elo1=0"
checks="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-games.sh"

usage() {
    echo "usage: sprt.sh stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]" >&2
    exit 2
}

refuse() {
    echo "sprt: $1" >&2
    exit 2
}

absolute() {
    dir=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd) && echo "$dir/$(basename -- "$1")"
}

[ $# -eq 6 ] || [ $# -eq 7 ] || usage
length=$1
kind=$2
fastchess=$3
book=$4
base=$5
out=$6
concurrency=${7:-$default_concurrency}

case $length in
    stc) tc=8+0.08 label=STC ;;
    ltc) tc=40+0.4 label=LTC ;;
    *) usage ;;
esac
case $kind in
    gainer) bounds=$gainer_bounds ;;
    nonreg) bounds=$nonreg_bounds ;;
    *) usage ;;
esac
case $concurrency in
    '' | 0 | *[!0-9]*) usage ;;
esac
[ -x "$fastchess" ] && [ -f "$book" ] || usage

git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
[ -z "$(git status --porcelain --untracked-files=no)" ] || refuse "HEAD has uncommitted changes; commit them, because HEAD is what gets tested"
new_commit=$(git rev-parse --verify HEAD) || refuse "HEAD names no commit"
base_commit=$(git rev-parse --verify --quiet "$base^{commit}") || refuse "$base names no commit"
mkdir -p "$out" || exit 2
fastchess=$(absolute "$fastchess") && book=$(absolute "$book") && out=$(CDPATH= cd -- "$out" && pwd) || exit 2
exe=$(go env GOEXE) || refuse "go is not on PATH"

build() {
    tree="$out/src-$1"
    git worktree remove --force "$tree" > /dev/null 2>&1
    git worktree add --detach "$tree" "$2" > /dev/null 2>&1 || return 1
    (cd "$tree" && GOAMD64=v3 go build -trimpath -o "$out/stone-$1$exe" ./cmd/stone)
    built=$?
    git worktree remove --force "$tree"
    [ "$built" -eq 0 ] && echo "$1 $(git rev-parse --short=12 "$2") bench $("$out/stone-$1$exe" bench | awk '/ nodes / { print $1 }')"
}

git worktree prune
{ build new "$new_commit" && build base "$base_commit"; } > "$out/builds.txt" || refuse "the build failed"
cat "$out/builds.txt"
seed=$(date +%s)
echo "$label $kind: tc $tc, $bounds, alpha=0.05 beta=0.05 model=normalized, pentanomial, seed $seed, concurrency $concurrency"

trap ':' INT
{
    "$fastchess" -engine cmd="$out/stone-new$exe" name=New -engine cmd="$out/stone-base$exe" name=Base \
        -each proto=uci tc="$tc" -openings file="$book" format=pgn order=random -srand "$seed" \
        -games 2 -rounds "$max_rounds" -sprt $bounds alpha=0.05 beta=0.05 model=normalized -report penta=true \
        -concurrency "$concurrency" -pgnout file="$out/sprt.pgn" append=false -events file="$out/sprt.ndjson" \
        -config outname="$out/sprt-config.json" -log file="$out/sprt.log" level=warn append=false
    echo $? > "$out/fastchess-status"
} 2>&1 | tee "$out/sprt.txt"
trap - INT

played=$(cat "$out/fastchess-status")
finished=$(grep -c '"event":"game_finished"' "$out/sprt.ndjson" 2> /dev/null)
sh "$checks" "$out/sprt.ndjson" "${finished:-0}" clean | tee "$out/sprt-check.txt"
checked=$(tail -n 1 "$out/sprt-check.txt")

trailer=$(tr -d '\r' < "$out/sprt.txt" | awk -v label="$label" -v tc="$tc" '
    /^Elo: / { elo = $6; error = $8 }
    /^Games: / { games = $2; sub(/,$/, "", games) }
    /^LLR: / { llr = $2 " " $4 " " $5 " " $6 " " $7 }
    END {
        if (llr == "") exit 1
        if (elo !~ /^-/) elo = "+" elo
        printf "%s: %s ± %s nElo, LLR %s, %s games, %s\n", label, elo, error, llr, games, tc
    }
')
[ -n "$trailer" ] && echo "$trailer"

verdict=FAIL
grep -q 'completed - H1 was accepted' "$out/sprt.txt" && verdict=PASS
grep -q 'completed - H0 was accepted' "$out/sprt.txt" && echo "FAIL H0 was accepted"
grep -q 'completed - H[01] was accepted' "$out/sprt.txt" || echo "FAIL the SPRT reached no decision"
[ "$played" = 0 ] || { echo "FAIL fastchess exited with status $played; see $out/sprt.txt"; verdict=FAIL; }
[ "$checked" = PASS ] || verdict=FAIL
echo "sprt $label $kind: $verdict"
[ "$verdict" = PASS ]
