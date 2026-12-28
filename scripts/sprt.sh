#!/bin/sh
# Plays an SPRT of HEAD against a base commit with fastchess and prints the trailer (CONTRIBUTING.md section 4). Usage: sprt.sh [--release] stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]

set -f

default_concurrency=7
uncapped_rounds=50000
scripts="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
checks="$scripts/check-games.sh"
. "$scripts/worktree-build.sh"
. "$scripts/machine.sh"
. "$scripts/sprt-settings.sh"

usage() {
    echo "usage: sprt.sh [--release] stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]" >&2
    exit 2
}

refuse() {
    echo "sprt: $1" >&2
    exit 2
}

builds=fresh
gainer_bounds=$sprt_gainer_bounds
nonreg_bounds=$sprt_nonreg_bounds
if [ "${1-}" = --release ]; then
    builds=shipped
    gainer_bounds=$sprt_release_gainer_bounds
    nonreg_bounds=$sprt_release_nonreg_bounds
    shift
fi
[ $# -eq 6 ] || [ $# -eq 7 ] || usage
length=$1
kind=$2
fastchess=$3
book=$4
base=$5
out=$6
concurrency=${7:-$default_concurrency}

case $length in
    stc) tc=$sprt_stc_tc hash=$sprt_stc_hash label=STC max_games=$sprt_stc_max_games ;;
    ltc) tc=$sprt_ltc_tc hash=$sprt_ltc_hash label=LTC max_games=$sprt_ltc_max_games ;;
    *) usage ;;
esac
case $kind in
    gainer) elo_bounds=$gainer_bounds ;;
    nonreg) elo_bounds=$nonreg_bounds ;;
    *) usage ;;
esac
case $concurrency in
    '' | 0 | *[!0-9]*) usage ;;
esac
[ -x "$fastchess" ] && [ -f "$book" ] || usage
bounds="elo0=${elo_bounds%,*} elo1=${elo_bounds#*,}"
errors="alpha=$sprt_alpha beta=$sprt_beta"
if [ "$builds" = shipped ]; then
    max_games=
    rounds=$uncapped_rounds
    cap="no game cap"
else
    [ "$length$kind" != ltcgainer ] ||
        refuse "a change's LTC SPRT is the guard, a non-regression test: run ltc nonreg (CONTRIBUTING.md section 4)"
    rounds=$((max_games / 2))
    cap="at most $max_games games"
fi

git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
[ -z "$(git status --porcelain --untracked-files=no)" ] || refuse "HEAD has uncommitted changes; commit them, because HEAD is what gets tested"
new_commit=$(git rev-parse --verify HEAD) || refuse "HEAD names no commit"
base_commit=$(git rev-parse --verify --quiet "$base^{commit}") || refuse "$base names no commit"
mkdir -p "$out" || exit 2
fastchess=$(absolute "$fastchess") && book=$(absolute "$book") && out=$(absolute_dir "$out") || exit 2
exe=$(go env GOEXE) || refuse "go is not on PATH"

fresh_profile() {
    echo "$out/stone-$1.pgo"
}

fresh_build() {
    echo "fresh PGO profile stone-$1.pgo, $wb_profile_length at $idle_busy_cores busy cores"
}

shipped_profile() {
    :
}

shipped_pgo() {
    setting=$(go version -m "$1" | awk '$1 == "build" && index($2, "-pgo=") == 1 { print substr($2, 6) }')
    case $setting in
        '') echo off ;;
        *) echo "$setting@$(git rev-parse --short=7 --verify --quiet "$2:cmd/stone/default.pgo")" ;;
    esac
}

shipped_build() {
    echo "as shipped, PGO $(shipped_pgo "$out/stone-$1$exe" "$2")"
}

build() {
    build_ref "$2" ./cmd/stone "$out/stone-$1$exe" "$out/src-$1" "$("${builds}_profile" "$1")" &&
        echo "$1 $(git rev-parse --short=12 "$2") bench $(bench_nodes "$out/stone-$1$exe")" \
            "sha256 $(sha256_of "$out/stone-$1$exe"), $("${builds}_build" "$1" "$2")"
}

{ build new "$new_commit" && build base "$base_commit"; } > "$out/builds.txt" || refuse "the build failed"
cat "$out/builds.txt"
seed=$(date +%s)
echo "$label $kind: tc $tc, hash $hash MB, $bounds, $errors model=normalized, pentanomial, seed $seed, concurrency $concurrency, $cap"
bot_at_start=$(bot_state)
echo "lichess-bot at the start: $bot_at_start"
place_games "$concurrency" "$bot_at_start" || refuse "$placement"
echo "placement: $placement"

trap ':' INT
{
    "$fastchess" -engine cmd="$out/stone-new$exe" name=New -engine cmd="$out/stone-base$exe" name=Base \
        -each proto=uci tc="$tc" option.Hash="$hash" -openings file="$book" format=pgn order=random -srand "$seed" \
        -games 2 -rounds "$rounds" -sprt $bounds $errors model=normalized -report penta=true \
        -concurrency "$concurrency" $placement_flag -pgnout file="$out/sprt.pgn" append=false -events file="$out/sprt.ndjson" \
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
base_nodes=$(awk '$1 == "base" { print $4 }' "$out/builds.txt")
[ -n "$trailer" ] && echo "$trailer" && echo "Base bench: $base_nodes"
echo "lichess-bot at the end: $(bot_state)"
sh "$scripts/match-nps.sh" "$out/sprt.ndjson"

result() {
    tr -d '\r' < "$out/sprt.txt" | awk -v key="$1:" '$1 == key { value = $2; sub(/,$/, "", value) } END { print value }'
}

games=$(result Games)
llr=$(result LLR)

passes_at_cap() {
    case " $sprt_passes_at_cap " in
        *" $label:$kind "*) return 0 ;;
    esac
    return 1
}

undecided() {
    if [ -z "$max_games" ] || [ "$games" != "$max_games" ]; then
        echo "FAIL the SPRT reached no decision"
    elif passes_at_cap && awk -v llr="$llr" 'BEGIN { exit !(llr > 0) }'; then
        echo "PASS at the cap of $max_games games, with LLR $llr above 0"
        verdict=PASS
    else
        echo "FAIL not passed by the cap of $max_games games, so rejected"
    fi
}

verdict=FAIL
grep -q 'completed - H1 was accepted' "$out/sprt.txt" && verdict=PASS
grep -q 'completed - H0 was accepted' "$out/sprt.txt" && echo "FAIL H0 was accepted"
grep -q 'completed - H[01] was accepted' "$out/sprt.txt" || undecided
[ "$played" = 0 ] || { echo "FAIL fastchess exited with status $played; see $out/sprt.txt"; verdict=FAIL; }
[ "$checked" = PASS ] || verdict=FAIL
echo "sprt $label $kind: $verdict"
[ "$verdict" = PASS ]
