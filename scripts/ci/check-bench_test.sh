#!/bin/sh
# Runs check-bench.sh through every path and checks each exit status. Usage: check-bench_test.sh

script="$(dirname "$0")/check-bench.sh"
settings="$(dirname "$0")/../sprt-settings.sh"
root="$(dirname "$0")/../.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
. "$settings"

fail() {
    echo "FAIL $1"
    failures=$((failures + 1))
}

run() {
    want="$1"
    name="$2"
    checker="$3"
    shift 3
    sh "$checker" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

expect() {
    want="$1"
    name="$2"
    shift 2
    run "$want" "$name" "$script" "$@"
}

late="$tmp/after-phase-4"
mkdir -p "$late/scripts/ci"
cp "$script" "$late/scripts/ci/check-bench.sh"
sed 's/ \$sprt_early_gainer_bounds"$/"/' "$settings" > "$late/scripts/sprt-settings.sh"
late_allowed=$(. "$late/scripts/sprt-settings.sh" && echo "$sprt_allowed_bounds")
case " $late_allowed " in
    *" $sprt_early_gainer_bounds "*) fail "the copy of the settings still allows [$sprt_early_gainer_bounds]" ;;
esac

expect_after_phase_4() {
    want="$1"
    name="$2"
    shift 2
    run "$want" "after Phase 4: $name" "$late/scripts/ci/check-bench.sh" "$@"
}

stc_gainer='STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 8+0.08'
stc_early_gainer='STC: +18.20 ± 8.90 nElo, LLR 2.97 (-2.94, 2.94) [0.00, 10.00], 2468 games, 8+0.08'
stc_nonreg='STC: -1.20 ± 3.10 nElo, LLR 2.94 (-2.94, 2.94) [-5.00, 0.00], 9120 games, 8+0.08'
ltc_gainer='LTC: +9.80 ± 5.00 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 7012 games, 40+0.4'
base='Base bench: 100'

message() {
    name="$1"
    shift
    printf 'feat: x\n\nBench: 123\n' > "$tmp/$name"
    [ $# -eq 0 ] || printf '%s\n' "$@" >> "$tmp/$name"
}

printf 'feat: x\n' > "$tmp/no-bench"
message bench
printf 'feat: x\r\n\r\nBench: 123\r\n' > "$tmp/bench-crlf"
message bench-stc "$stc_gainer" "$base"
printf 'feat: x\r\n\r\nBench: 123\r\n%s\r\n%s\r\n' "$stc_gainer" "$base" > "$tmp/bench-stc-crlf"
message stc-no-base "$stc_gainer"
message base-no-stc "$base"
message stale-base "$stc_gainer" 'Base bench: 99'
message one-stale-base "$stc_gainer" "$base" 'Base bench: 99'
message early-gainer "$stc_early_gainer" "$base"
message nonreg "$stc_nonreg" "$base"
message stc-ltc "$stc_gainer" "$ltc_gainer" "$base"
message minimal 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 8+0.08' "$base"
message no-tc 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 5240 games' "$base"
message stc-at-ltc 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 40+0.4' "$base"
message ltc-at-stc "$stc_gainer" 'LTC: +9.80 ± 5.00 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 7012 games, 8+0.08' "$base"
message longer-tc 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 18+0.08' "$base"
message named-book 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 8+0.08, UHO_Lichess_4852_v1.epd' "$base"
message h0 'STC: -3.10 ± 6.10 nElo, LLR -2.95 (-2.94, 2.94) [0.00, 5.00], 3010 games, 8+0.08' "$base"
message undecided 'STC: +2.10 ± 6.10 nElo, LLR 2.50 (-2.94, 2.94) [0.00, 5.00], 3010 games, 8+0.08' "$base"
message failed-ltc "$stc_gainer" 'LTC: +0.80 ± 5.00 nElo, LLR -2.96 (-2.94, 2.94) [0.00, 5.00], 7012 games, 40+0.4' "$base"
message wide-gainer 'STC: +30.00 ± 9.00 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 15.00], 1200 games, 8+0.08' "$base"
message wide-nonreg 'STC: -4.00 ± 3.00 nElo, LLR 2.95 (-2.94, 2.94) [-10.00, 0.00], 4000 games, 8+0.08' "$base"
message loose-alpha 'STC: +12.40 ± 6.10 nElo, LLR 2.30 (-2.25, 2.25) [0.00, 5.00], 3000 games, 8+0.08' "$base"
message other-format 'STC: LLR: 2.95 (-2.94,2.94) <0.00,5.00>, 8+0.08' "$base"
message search-ltc "$stc_gainer" "$ltc_gainer" "$base"
printf 'internal/eval/eval.go\n' > "$tmp/eval-change"
printf 'docs/roadmap.md\ninternal/search/search.go\n' > "$tmp/search-change"
printf 'nets/stone-3f9a1c0e2b7d.nnue\n' > "$tmp/net-change"
printf 'internal/searchx/x.go\ninternal/eval/search/x.go\nscripts/nets/x.sh\n' > "$tmp/lookalike-change"
printf 'internal/search/tt_test.go\ninternal/search/ttx.go\ninternal/search/x/tt.go\n' > "$tmp/early-lookalike-change"
printf 'internal/search/tt.go\r\n' > "$tmp/early-crlf-change"
message nonreg-ltc "$stc_nonreg" 'LTC: -0.90 ± 3.20 nElo, LLR 2.95 (-2.94, 2.94) [-5.00, 0.00], 8200 games, 40+0.4' "$base"
message just-below 'STC: +12.40 ± 6.10 nElo, LLR 2.93 (-2.94, 2.94) [0.00, 5.00], 3000 games, 8+0.08' "$base"
message wrapped-stc 'STC: +26.41 ± 16.58 nElo, LLR 2.98 (-2.94, 2.94) [0.00, 10.00], 1686' 'games, 8+0.08' "$base"
message wrapped-stc-ltc 'STC: +256.28 ± 46.55 nElo, LLR 2.97 (-2.94, 2.94) [0.00, 10.00], 214' 'games, 8+0.08' \
    'LTC: +318.93 ± 48.64 nElo, LLR 2.97 (-2.94, 2.94) [0.00, 10.00], 196' 'games, 40+0.4' "$base"
message wrapped-in-llr 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94,' '2.94) [0.00, 5.00], 5240 games, 8+0.08' "$base"
message wrapped-undecided 'STC: +2.10 ± 6.10 nElo, LLR 2.50 (-2.94, 2.94) [0.00, 5.00], 3010' 'games, 8+0.08' "$base"
message prose-after-blank 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 5240 games' '' 'It was played at 8+0.08.' "$base"
printf 'feat: x (#1)\n\nBody.\n\nSTC: +26.41 ± 16.58 nElo, LLR 2.98 (-2.94, 2.94) [0.00, 10.00], 1686\ngames, 8+0.08\nBase bench: 100\n\nBench: 123\n\nGenerated.\n\nCo-authored-by: A <a@example.com>\n' \
    > "$tmp/squash-wrapped"
message lopsided 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-1.00, 2.94) [0.00, 5.00], 3000 games, 8+0.08' "$base"

expect 2 "no arguments prints usage"
expect 2 "missing message file prints usage" "$tmp/absent" 123
expect 1 "message without a Bench line fails" "$tmp/no-bench" 123
expect 1 "Bench line that differs from the code fails" "$tmp/bench" 124
expect 0 "Bench line matching the code passes without a base" "$tmp/bench" 123
expect 0 "Bench line with CRLF endings passes" "$tmp/bench-crlf" 123
expect 0 "unchanged bench passes without STC" "$tmp/bench" 123 123
expect 0 "unchanged bench passes with a failed STC line" "$tmp/h0" 123 123
expect 1 "changed bench without STC fails" "$tmp/bench" 123 100 "$tmp/eval-change"
expect 0 "changed bench with STC passes" "$tmp/bench-stc" 123 100 "$tmp/eval-change"
expect 0 "changed bench with STC and Base bench lines with CRLF endings passes" "$tmp/bench-stc-crlf" 123 100 "$tmp/eval-change"
expect 1 "changed bench without a Base bench line fails" "$tmp/stc-no-base" 123 100 "$tmp/eval-change"
expect 1 "changed bench with a Base bench line but no STC fails" "$tmp/base-no-stc" 123 100 "$tmp/eval-change"
expect 1 "an SPRT against a base whose bench differs from the base branch fails" "$tmp/stale-base" 123 100 "$tmp/eval-change"
expect 1 "one stale Base bench line among current ones fails" "$tmp/one-stale-base" 123 100 "$tmp/eval-change"
expect 0 "changed bench from a zero base passes without STC" "$tmp/bench" 123 0
expect 0 "a gainer passed at [0, 10] passes while the early bounds are allowed" "$tmp/early-gainer" 123 100 "$tmp/eval-change"
expect 0 "a non-regression SPRT whose LLR equals the upper bound passes" "$tmp/nonreg" 123 100 "$tmp/eval-change"
expect 0 "passing STC and LTC lines pass" "$tmp/stc-ltc" 123 100 "$tmp/eval-change"
expect 0 "a result with only the LLR part and the time control passes" "$tmp/minimal" 123 100 "$tmp/eval-change"
expect 1 "an STC line without a time control fails" "$tmp/no-tc" 123 100 "$tmp/eval-change"
expect 1 "an STC line played at the LTC time control fails" "$tmp/stc-at-ltc" 123 100 "$tmp/eval-change"
expect 1 "an LTC line played at the STC time control fails" "$tmp/ltc-at-stc" 123 100 "$tmp/eval-change"
expect 1 "a time control that only ends in 8+0.08 fails" "$tmp/longer-tc" 123 100 "$tmp/eval-change"
expect 0 "a time control followed by a book name passes" "$tmp/named-book" 123 100 "$tmp/eval-change"
expect 1 "an SPRT that accepted H0 fails" "$tmp/h0" 123 100 "$tmp/eval-change"
expect 1 "an SPRT stopped below the upper bound fails" "$tmp/undecided" 123 100 "$tmp/eval-change"
expect 1 "an LLR one hundredth below the upper bound fails" "$tmp/just-below" 123 100 "$tmp/eval-change"
expect 1 "a failed LTC line fails beside a passing STC line" "$tmp/failed-ltc" 123 100 "$tmp/eval-change"
expect 1 "gainer bounds wider than allowed fail" "$tmp/wide-gainer" 123 100 "$tmp/eval-change"
expect 1 "non-regression bounds wider than allowed fail" "$tmp/wide-nonreg" 123 100 "$tmp/eval-change"
expect 1 "LLR bounds other than 2.94 fail" "$tmp/loose-alpha" 123 100 "$tmp/eval-change"
expect 0 "an STC line wrapped onto a second line passes" "$tmp/wrapped-stc" 123 100 "$tmp/eval-change"
expect 0 "wrapped STC and LTC lines pass for a search change" "$tmp/wrapped-stc-ltc" 123 100 "$tmp/search-change"
expect 0 "an STC line wrapped inside its LLR bounds passes" "$tmp/wrapped-in-llr" 123 100 "$tmp/eval-change"
expect 1 "a wrapped STC line stopped below the upper bound fails" "$tmp/wrapped-undecided" 123 100 "$tmp/eval-change"
expect 1 "prose after a blank line is not joined to an STC line" "$tmp/prose-after-blank" 123 100 "$tmp/eval-change"
expect 0 "a squash commit whose STC line wrapped at 72 columns passes" "$tmp/squash-wrapped" 123 100 "$tmp/eval-change"
expect 1 "a lower LLR bound other than -2.94 fails" "$tmp/lopsided" 123 100 "$tmp/eval-change"
expect 1 "an STC line without an LLR result fails" "$tmp/other-format" 123 100 "$tmp/eval-change"
expect 0 "a gainer to internal/search/ needs no LTC while [0, 10] is allowed" "$tmp/bench-stc" 123 100 "$tmp/search-change"
expect 0 "a non-regression change to internal/search/ needs no LTC while [0, 10] is allowed" \
    "$tmp/nonreg" 123 100 "$tmp/search-change"
expect 0 "a bench change to internal/search/ with LTC passes" "$tmp/search-ltc" 123 100 "$tmp/search-change"
for path in $sprt_early_ltc_paths; do
    case "$path" in
        */) changed="${path}x" ;;
        *) changed="$path" ;;
    esac
    slug=$(echo "$changed" | tr '/.' '--')
    printf 'docs/roadmap.md\n%s\n' "$changed" > "$tmp/early-$slug"
    expect 1 "a bench change to $changed without LTC fails while [0, 10] is allowed" "$tmp/bench-stc" 123 100 "$tmp/early-$slug"
    expect 0 "a bench change to $changed with LTC passes" "$tmp/search-ltc" 123 100 "$tmp/early-$slug"
    expect 1 "a non-regression change to $changed without LTC fails" "$tmp/nonreg" 123 100 "$tmp/early-$slug"
    expect 0 "a non-regression change to $changed with LTC passes" "$tmp/nonreg-ltc" 123 100 "$tmp/early-$slug"
done
expect 1 "a changed-files list with CRLF endings still requires LTC for tt.go" "$tmp/bench-stc" 123 100 "$tmp/early-crlf-change"
expect 0 "paths that only resemble the LTC files need no LTC while [0, 10] is allowed" \
    "$tmp/bench-stc" 123 100 "$tmp/early-lookalike-change"
expect 0 "paths that only resemble search/ or nets/ need no LTC" "$tmp/bench-stc" 123 100 "$tmp/lookalike-change"
expect_after_phase_4 1 "a gainer to internal/search/ without LTC fails" "$tmp/bench-stc" 123 100 "$tmp/search-change"
expect_after_phase_4 1 "a non-regression change to internal/search/ without LTC fails" \
    "$tmp/nonreg" 123 100 "$tmp/search-change"
expect_after_phase_4 0 "a bench change to internal/search/ with LTC passes" "$tmp/search-ltc" 123 100 "$tmp/search-change"
expect_after_phase_4 1 "a bench change to nets/ without LTC fails" "$tmp/bench-stc" 123 100 "$tmp/net-change"
expect_after_phase_4 0 "paths that only resemble search/ or nets/ need no LTC" \
    "$tmp/bench-stc" 123 100 "$tmp/lookalike-change"
expect_after_phase_4 1 "a gainer passed at [0, 10] fails" "$tmp/early-gainer" 123 100 "$tmp/eval-change"
for path in $sprt_early_ltc_paths; do
    case "$path" in
        */) ;;
        *) [ -f "$root/$path" ] || fail "$path, an early LTC path, does not exist" ;;
    esac
    covered=0
    for full in $sprt_ltc_paths; do
        case "$path" in
            "$full"*) covered=1 ;;
        esac
    done
    [ "$covered" -eq 1 ] || fail "$path, an early LTC path, is outside the LTC paths after Phase 4"
done
expect 1 "a bench change with no changed-files list fails" "$tmp/bench-stc" 123 100
expect 1 "a bench change with a missing changed-files list fails" "$tmp/bench-stc" 123 100 "$tmp/absent"
expect 0 "an unchanged bench needs no LTC for a search change" "$tmp/bench" 123 123 "$tmp/search-change"
expect 0 "a bench change from a zero base needs no LTC for a search change" "$tmp/bench" 123 0 "$tmp/search-change"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
