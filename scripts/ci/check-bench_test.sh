#!/bin/sh
# Runs check-bench.sh through every path and checks each exit status. Usage: check-bench_test.sh

script="$(dirname "$0")/check-bench.sh"
root="$(dirname "$0")/../.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
. "$(dirname "$0")/../sprt-settings.sh"
stc_cap=$sprt_stc_max_games
ltc_cap=$sprt_ltc_max_games

fail() {
    echo "FAIL $1"
    failures=$((failures + 1))
}

expect() {
    want="$1"
    name="$2"
    shift 2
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

stc_gainer='STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 5240 games, 8+0.08'
stc_nonreg='STC: -1.20 ± 3.10 nElo, LLR 2.94 (-2.94, 2.94) [-10.00, 0.00], 6120 games, 8+0.08'
ltc_guard='LTC: +2.10 ± 9.00 nElo, LLR 2.95 (-2.94, 2.94) [-10.00, 0.00], 2210 games, 40+0.4'
exemption='LTC-exempt: standard late move reductions'
base='Base bench: 100'

message() {
    name="$1"
    shift
    printf 'feat: x\n\nBench: 123\n' > "$tmp/$name"
    [ $# -eq 0 ] || printf '%s\n' "$@" >> "$tmp/$name"
}

stc_line() {
    echo "STC: +4.10 ± 7.60 nElo, LLR $1 (-2.94, 2.94) [$2], $3 games, 8+0.08"
}

ltc_line() {
    echo "LTC: +1.10 ± 12.40 nElo, LLR $1 (-2.94, 2.94) [$2], $3 games, 40+0.4"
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
message release-gainer 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 8+0.08' "$base"
message release-nonreg 'STC: -1.20 ± 3.10 nElo, LLR 2.94 (-2.94, 2.94) [-5.00, 0.00], 6120 games, 8+0.08' "$base"
message nonreg "$stc_nonreg" "$base"
message stc-ltc "$stc_gainer" "$ltc_guard" "$base"
message minimal 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 5240 games, 8+0.08' "$base"
message no-games 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 8+0.08' "$base"
message no-tc 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 5240 games' "$base"
message stc-at-ltc 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 2240 games, 40+0.4' "$base"
message ltc-at-stc "$stc_gainer" 'LTC: +2.10 ± 9.00 nElo, LLR 2.95 (-2.94, 2.94) [-10.00, 0.00], 2210 games, 8+0.08' "$base"
message longer-tc 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 5240 games, 18+0.08' "$base"
message named-book 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 5240 games, 8+0.08, UHO_Lichess_4852_v1.epd' "$base"
message h0 'STC: -3.10 ± 6.10 nElo, LLR -2.95 (-2.94, 2.94) [0.00, 10.00], 3010 games, 8+0.08' "$base"
message undecided 'STC: +2.10 ± 6.10 nElo, LLR 2.50 (-2.94, 2.94) [0.00, 10.00], 3010 games, 8+0.08' "$base"
message failed-ltc "$stc_gainer" 'LTC: -6.80 ± 9.00 nElo, LLR -2.96 (-2.94, 2.94) [-10.00, 0.00], 2210 games, 40+0.4' "$base"
message wide-gainer 'STC: +30.00 ± 9.00 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 15.00], 1200 games, 8+0.08' "$base"
message wide-nonreg 'STC: -4.00 ± 3.00 nElo, LLR 2.95 (-2.94, 2.94) [-15.00, 0.00], 4000 games, 8+0.08' "$base"
message ltc-gainer "$stc_gainer" 'LTC: +19.80 ± 9.00 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 1512 games, 40+0.4' "$base"
message loose-alpha 'STC: +12.40 ± 6.10 nElo, LLR 2.30 (-2.25, 2.25) [0.00, 10.00], 3000 games, 8+0.08' "$base"
message other-format 'STC: LLR: 2.95 (-2.94,2.94) <0.00,10.00>, 8+0.08' "$base"
message just-below 'STC: +12.40 ± 6.10 nElo, LLR 2.93 (-2.94, 2.94) [0.00, 10.00], 3000 games, 8+0.08' "$base"
message wrapped-stc 'STC: +26.41 ± 16.58 nElo, LLR 2.98 (-2.94, 2.94) [0.00, 10.00], 1686' 'games, 8+0.08' "$base"
message wrapped-stc-ltc 'STC: +256.28 ± 46.55 nElo, LLR 2.97 (-2.94, 2.94) [0.00, 10.00], 214' 'games, 8+0.08' \
    'LTC: +318.93 ± 48.64 nElo, LLR 2.97 (-2.94, 2.94) [-10.00, 0.00], 196' 'games, 40+0.4' "$base"
message wrapped-in-llr 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94,' '2.94) [0.00, 10.00], 5240 games, 8+0.08' "$base"
message wrapped-undecided 'STC: +2.10 ± 6.10 nElo, LLR 2.50 (-2.94, 2.94) [0.00, 10.00], 3010' 'games, 8+0.08' "$base"
message prose-after-blank 'STC: LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 5240 games' '' 'It was played at 8+0.08.' "$base"
printf 'feat: x (#1)\n\nBody.\n\nSTC: +26.41 ± 16.58 nElo, LLR 2.98 (-2.94, 2.94) [0.00, 10.00], 1686\ngames, 8+0.08\nBase bench: 100\n\nBench: 123\n\nGenerated.\n\nCo-authored-by: A <a@example.com>\n' \
    > "$tmp/squash-wrapped"
message lopsided 'STC: +12.40 ± 6.10 nElo, LLR 2.95 (-1.00, 2.94) [0.00, 10.00], 3000 games, 8+0.08' "$base"

message gainer-at-cap "$(stc_line 0.85 '0.00, 10.00' "$stc_cap")" "$base"
message gainer-at-cap-zero "$(stc_line 0.00 '0.00, 10.00' "$stc_cap")" "$base"
message gainer-at-cap-negative "$(stc_line -0.40 '0.00, 10.00' "$stc_cap")" "$base"
message gainer-below-cap "$(stc_line 0.85 '0.00, 10.00' $((stc_cap - 2)))" "$base"
message gainer-above-cap "$(stc_line 2.95 '0.00, 10.00' $((stc_cap + 2)))" "$base"
message gainer-passed-at-cap "$(stc_line 2.95 '0.00, 10.00' "$stc_cap")" "$base"
message nonreg-at-cap "$(stc_line 1.50 '-10.00, 0.00' "$stc_cap")" "$base"
message wrapped-at-cap "STC: +4.10 ± 7.60 nElo, LLR 0.85 (-2.94, 2.94) [0.00, 10.00], $stc_cap" 'games, 8+0.08' "$base"
message guard-at-cap "$stc_gainer" "$(ltc_line 1.20 '-10.00, 0.00' "$ltc_cap")" "$base"
message guard-at-cap-zero "$stc_gainer" "$(ltc_line 0.00 '-10.00, 0.00' "$ltc_cap")" "$base"
message guard-at-cap-negative "$stc_gainer" "$(ltc_line -0.40 '-10.00, 0.00' "$ltc_cap")" "$base"
message guard-below-cap "$stc_gainer" "$(ltc_line 1.20 '-10.00, 0.00' $((ltc_cap - 2)))" "$base"
message wrapped-guard-at-cap "$stc_gainer" "LTC: +1.10 ± 12.40 nElo, LLR 1.20 (-2.94, 2.94) [-10.00, 0.00], $ltc_cap" \
    'games, 40+0.4' "$base"
message guard-passed-at-cap "$stc_gainer" "$(ltc_line 2.95 '-10.00, 0.00' "$ltc_cap")" "$base"
message guard-above-cap "$stc_gainer" "$(ltc_line 2.95 '-10.00, 0.00' $((ltc_cap + 2)))" "$base"
message ltc-gainer-at-cap "$stc_gainer" "$(ltc_line 0.85 '0.00, 10.00' "$ltc_cap")" "$base"

same_base='Base bench: 123'
unchanged='Play unchanged: moves the root search into its own function'
message guard-record "$ltc_guard" 'Base bench: 99'
message play-unchanged "$unchanged"
printf 'refactor: x\r\n\r\nBench: 123\r\n%s\r\n' "$unchanged" > "$tmp/play-unchanged-crlf"
message play-unchanged-empty 'Play unchanged: '
message play-unchanged-word 'Play unchanged: refactor'
message play-unchanged-placeholder 'Play unchanged: <reason>'
message play-unchanged-h0 "$unchanged" 'STC: -3.10 ± 6.10 nElo, LLR -2.95 (-2.94, 2.94) [0.00, 10.00], 3010 games, 8+0.08'
old_count='Play unchanged: the old bench still counts 100'
message bench-change "$old_count"
printf 'tools: x\r\n\r\nBench: 123\r\n%s\r\n' "$old_count" > "$tmp/bench-change-crlf"
message bench-change-new-count 'Play unchanged: the old bench now counts 123'
message bench-change-longer-count 'Play unchanged: the old bench still counts 1001'
message bench-change-count-only 'Play unchanged: 100'
message bench-change-h0 "$old_count" 'STC: -3.10 ± 6.10 nElo, LLR -2.95 (-2.94, 2.94) [0.00, 10.00], 3010 games, 8+0.08'
message play-unchanged-ltc "$unchanged" "$stc_gainer" "$ltc_guard" "$base"
message blind-stc "$stc_gainer" "$same_base"
message blind-ltc "$stc_gainer" "$ltc_guard" "$same_base"
message blind-no-base "$stc_gainer" "$ltc_guard"
message blind-h0 'STC: -3.10 ± 6.10 nElo, LLR -2.95 (-2.94, 2.94) [0.00, 10.00], 3010 games, 8+0.08' "$ltc_guard" "$same_base"

message exempt "$stc_gainer" "$exemption" "$base"
printf 'feat: x\r\n\r\nBench: 123\r\n%s\r\n%s\r\n%s\r\n' "$stc_gainer" "$exemption" "$base" > "$tmp/exempt-crlf"
message exempt-at-cap "$(stc_line 0.85 '0.00, 10.00' "$stc_cap")" "$exemption" "$base"
message exempt-with-reference "$stc_gainer" 'LTC-exempt: standard late move reductions (as in the wiki)' "$base"
message exempt-with-link "$stc_gainer" 'LTC-exempt: standard lmr https://example.com/lmr' "$base"
message exempt-no-feature "$stc_gainer" 'LTC-exempt: standard' "$base"
message exempt-not-standard "$stc_gainer" 'LTC-exempt: late move reductions' "$base"
message exempt-too-long "$stc_gainer" \
    'LTC-exempt: standard late move reductions with a log formula of depth and move number' "$base"
message exempt-twice "$stc_gainer" "$exemption" 'LTC-exempt: standard reverse futility pruning' "$base"
message exempt-and-ltc "$stc_gainer" "$ltc_guard" "$exemption" "$base"
message exempt-nonreg "$stc_nonreg" "$exemption" "$base"
message exempt-term "$stc_gainer" 'LTC-exempt: standard mobility' "$base"
message exempt-refit "$stc_gainer" 'LTC-exempt: standard evaluation weight fit' "$base"
message exempt-nonreg-term "$stc_nonreg" 'LTC-exempt: standard mobility' "$base"
message nonreg-ltc "$stc_nonreg" "$ltc_guard" "$base"
message nonreg-guard-at-cap "$stc_nonreg" "$(ltc_line 1.20 '-10.00, 0.00' "$ltc_cap")" "$base"
decided="$sprt_decided_exemption"
message decided-nonreg "$stc_nonreg" "$decided" 'Base bench: 123'
message decided-gainer "$stc_gainer" "$decided" 'Base bench: 123'
message decided-changed-bench "$stc_nonreg" "$decided" "$base"
message decided-and-ltc "$stc_nonreg" "$ltc_guard" "$decided" 'Base bench: 123'
message decided-and-standard "$stc_nonreg" "$decided" "$exemption" 'Base bench: 123'
message decided-no-stc "$decided" 'Base bench: 123'
message decided-near-miss "$stc_nonreg" 'LTC-exempt: decided at root' 'Base bench: 123'
message decided-with-reason "$stc_nonreg" "$decided by the PV's checkmate" 'Base bench: 123'
message search-ltc "$stc_gainer" "$ltc_guard" "$base"

printf 'internal/board/movegen.go\n' > "$tmp/plain-change"
printf 'internal/eval/passer.go\ninternal/eval/passer_test.go\ninternal/search/testdata/timed-decisions.txt\n' > "$tmp/eval-change"
printf 'internal/eval/passer_test.go\ninternal/evalx/x.go\ncmd/eval/x.go\n' > "$tmp/eval-lookalike-change"
printf 'internal/eval/passer.go\ninternal/search/negamax.go\n' > "$tmp/eval-and-search-change"
printf 'docs/roadmap.md\ninternal/search/negamax.go\n' > "$tmp/search-change"
printf 'internal/eval/nnue/stone-3f9a1c0e2b7d.nnue\n' > "$tmp/net-change"
printf 'internal/searchx/x.go\ninternal/board/search/x.go\nscripts/eval/nnue/x.sh\n' > "$tmp/lookalike-change"
printf 'internal/search/tt_test.go\ninternal/search/ttx.go\ninternal/search/x/tt.go\n' > "$tmp/guarded-lookalike-change"
printf 'internal/search/tt.go\r\n' > "$tmp/guarded-crlf-change"

expect 2 "no arguments prints usage"
expect 2 "missing message file prints usage" "$tmp/absent" 123
expect 1 "message without a Bench line fails" "$tmp/no-bench" 123
expect 1 "Bench line that differs from the code fails" "$tmp/bench" 124
expect 0 "Bench line matching the code passes without a base" "$tmp/bench" 123
expect 0 "Bench line with CRLF endings passes" "$tmp/bench-crlf" 123
expect 0 "unchanged bench passes without STC" "$tmp/bench" 123 123 "$tmp/plain-change"
expect 1 "unchanged bench with a failed STC line fails" "$tmp/h0" 123 123 "$tmp/plain-change"
expect 1 "unchanged bench with a failed LTC line fails" "$tmp/failed-ltc" 123 123 "$tmp/plain-change"
expect 0 "unchanged bench with a passing STC line passes" "$tmp/bench-stc" 123 123 "$tmp/plain-change"
expect 0 "unchanged bench recording a guard against an older base passes" "$tmp/guard-record" 123 123 "$tmp/plain-change"
expect 1 "unchanged bench with no changed-files list fails" "$tmp/bench" 123 123
expect 1 "changed bench without STC fails" "$tmp/bench" 123 100 "$tmp/plain-change"
expect 0 "changed bench with STC passes" "$tmp/bench-stc" 123 100 "$tmp/plain-change"
expect 0 "changed bench with STC and Base bench lines with CRLF endings passes" "$tmp/bench-stc-crlf" 123 100 "$tmp/plain-change"
expect 1 "changed bench without a Base bench line fails" "$tmp/stc-no-base" 123 100 "$tmp/plain-change"
expect 1 "changed bench with a Base bench line but no STC fails" "$tmp/base-no-stc" 123 100 "$tmp/plain-change"
expect 1 "an SPRT against a base whose bench differs from the base branch fails" "$tmp/stale-base" 123 100 "$tmp/plain-change"
expect 1 "one stale Base bench line among current ones fails" "$tmp/one-stale-base" 123 100 "$tmp/plain-change"
expect 0 "changed bench from a zero base passes without STC" "$tmp/bench" 123 0
expect 1 "a gainer passed at [0, 5], the release bounds, fails" "$tmp/release-gainer" 123 100 "$tmp/plain-change"
expect 1 "a non-regression SPRT passed at [-5, 0], the release bounds, fails" "$tmp/release-nonreg" 123 100 "$tmp/plain-change"
expect 0 "a non-regression SPRT whose LLR equals the upper bound passes" "$tmp/nonreg" 123 100 "$tmp/plain-change"
expect 0 "passing STC and LTC lines pass" "$tmp/stc-ltc" 123 100 "$tmp/plain-change"
expect 0 "a result with only the LLR part, the game count and the time control passes" "$tmp/minimal" 123 100 "$tmp/plain-change"
expect 1 "an STC line without a game count fails" "$tmp/no-games" 123 100 "$tmp/plain-change"
expect 1 "an STC line without a time control fails" "$tmp/no-tc" 123 100 "$tmp/plain-change"
expect 1 "an STC line played at the LTC time control fails" "$tmp/stc-at-ltc" 123 100 "$tmp/plain-change"
expect 1 "an LTC line played at the STC time control fails" "$tmp/ltc-at-stc" 123 100 "$tmp/plain-change"
expect 1 "a time control that only ends in 8+0.08 fails" "$tmp/longer-tc" 123 100 "$tmp/plain-change"
expect 0 "a time control followed by a book name passes" "$tmp/named-book" 123 100 "$tmp/plain-change"
expect 1 "an SPRT that accepted H0 fails" "$tmp/h0" 123 100 "$tmp/plain-change"
expect 1 "an SPRT stopped below the upper bound fails" "$tmp/undecided" 123 100 "$tmp/plain-change"
expect 1 "an LLR one hundredth below the upper bound fails" "$tmp/just-below" 123 100 "$tmp/plain-change"
expect 1 "a failed LTC line fails beside a passing STC line" "$tmp/failed-ltc" 123 100 "$tmp/plain-change"
expect 1 "gainer bounds wider than allowed fail" "$tmp/wide-gainer" 123 100 "$tmp/plain-change"
expect 1 "non-regression bounds wider than allowed fail" "$tmp/wide-nonreg" 123 100 "$tmp/plain-change"
expect 1 "an LTC line with gainer bounds fails, because the LTC is the guard" "$tmp/ltc-gainer" 123 100 "$tmp/plain-change"
expect 1 "LLR bounds other than 2.94 fail" "$tmp/loose-alpha" 123 100 "$tmp/plain-change"
expect 0 "an STC line wrapped onto a second line passes" "$tmp/wrapped-stc" 123 100 "$tmp/plain-change"
expect 0 "wrapped STC and LTC lines pass for a search change" "$tmp/wrapped-stc-ltc" 123 100 "$tmp/search-change"
expect 0 "an STC line wrapped inside its LLR bounds passes" "$tmp/wrapped-in-llr" 123 100 "$tmp/plain-change"
expect 1 "a wrapped STC line stopped below the upper bound fails" "$tmp/wrapped-undecided" 123 100 "$tmp/plain-change"
expect 1 "prose after a blank line is not joined to an STC line" "$tmp/prose-after-blank" 123 100 "$tmp/plain-change"
expect 0 "a squash commit whose STC line wrapped at 72 columns passes" "$tmp/squash-wrapped" 123 100 "$tmp/plain-change"
expect 1 "a lower LLR bound other than -2.94 fails" "$tmp/lopsided" 123 100 "$tmp/plain-change"
expect 1 "an STC line without an LLR result fails" "$tmp/other-format" 123 100 "$tmp/plain-change"

expect 0 "a gainer at exactly the STC cap with an LLR above 0 passes" "$tmp/gainer-at-cap" 123 100 "$tmp/plain-change"
expect 1 "a gainer at the STC cap with an LLR of 0 fails" "$tmp/gainer-at-cap-zero" 123 100 "$tmp/plain-change"
expect 1 "a gainer at the STC cap with a negative LLR fails" "$tmp/gainer-at-cap-negative" 123 100 "$tmp/plain-change"
expect 1 "a gainer stopped below the STC cap with an LLR above 0 fails" "$tmp/gainer-below-cap" 123 100 "$tmp/plain-change"
expect 1 "a gainer that passed above the STC cap fails" "$tmp/gainer-above-cap" 123 100 "$tmp/plain-change"
expect 0 "a gainer that reached the upper bound in its last game passes" "$tmp/gainer-passed-at-cap" 123 100 "$tmp/plain-change"
expect 1 "a non-regression SPRT at the STC cap with an LLR above 0 fails" "$tmp/nonreg-at-cap" 123 100 "$tmp/plain-change"
expect 0 "a gainer at the cap whose line a merge wrapped passes" "$tmp/wrapped-at-cap" 123 100 "$tmp/plain-change"
expect 0 "an LTC guard at exactly its cap with an LLR above 0 passes" "$tmp/guard-at-cap" 123 100 "$tmp/plain-change"
expect 1 "an LTC guard at its cap with an LLR of 0 fails" "$tmp/guard-at-cap-zero" 123 100 "$tmp/plain-change"
expect 1 "an LTC guard at its cap with a negative LLR fails" "$tmp/guard-at-cap-negative" 123 100 "$tmp/plain-change"
expect 1 "an LTC guard stopped below its cap with an LLR above 0 fails" "$tmp/guard-below-cap" 123 100 "$tmp/plain-change"
expect 0 "an LTC guard at its cap whose line a merge wrapped passes" "$tmp/wrapped-guard-at-cap" 123 100 "$tmp/plain-change"
expect 0 "a non-regression change to internal/search/ whose guard passed at its cap passes" \
    "$tmp/nonreg-guard-at-cap" 123 100 "$tmp/search-change"
expect 0 "an LTC guard that reached the upper bound at its cap passes" "$tmp/guard-passed-at-cap" 123 100 "$tmp/plain-change"
expect 1 "an LTC guard that passed above its cap fails" "$tmp/guard-above-cap" 123 100 "$tmp/plain-change"
expect 1 "an LTC gainer at its cap with an LLR above 0 fails" "$tmp/ltc-gainer-at-cap" 123 100 "$tmp/plain-change"

expect 1 "a bench change to internal/search/ with neither LTC nor an exemption fails" "$tmp/bench-stc" 123 100 "$tmp/search-change"
expect 0 "a bench change to internal/search/ with the LTC guard passes" "$tmp/search-ltc" 123 100 "$tmp/search-change"
expect 0 "a bench change to internal/search/ with a standard-feature exemption passes" "$tmp/exempt" 123 100 "$tmp/search-change"
expect 0 "an exemption in a message with CRLF endings passes" "$tmp/exempt-crlf" 123 100 "$tmp/search-change"
expect 0 "an exempt gainer that passed at the cap passes" "$tmp/exempt-at-cap" 123 100 "$tmp/search-change"
expect 1 "an exemption that cites a source fails" "$tmp/exempt-with-reference" 123 100 "$tmp/search-change"
expect 1 "an exemption with a link fails" "$tmp/exempt-with-link" 123 100 "$tmp/search-change"
expect 1 "an exemption that names no feature fails" "$tmp/exempt-no-feature" 123 100 "$tmp/search-change"
expect 1 "an exemption without the word standard fails" "$tmp/exempt-not-standard" 123 100 "$tmp/search-change"
expect 1 "an exemption line longer than a squash merge keeps whole fails" "$tmp/exempt-too-long" 123 100 "$tmp/search-change"
expect 1 "two exemptions in one change fail" "$tmp/exempt-twice" 123 100 "$tmp/search-change"
expect 1 "an exemption beside an LTC line fails" "$tmp/exempt-and-ltc" 123 100 "$tmp/search-change"
expect 1 "a non-regression change claiming the exemption fails" "$tmp/exempt-nonreg" 123 100 "$tmp/search-change"
expect 1 "a non-regression change to internal/search/ without LTC fails" "$tmp/nonreg" 123 100 "$tmp/search-change"
expect 0 "a non-regression change to internal/search/ with the LTC guard passes" "$tmp/nonreg-ltc" 123 100 "$tmp/search-change"
expect 1 "an evaluation gainer with neither LTC nor an exemption fails" "$tmp/bench-stc" 123 100 "$tmp/eval-change"
expect 0 "an evaluation gainer counted towards the batch guard passes" "$tmp/exempt-term" 123 100 "$tmp/eval-change"
expect 0 "a refit of the evaluation's weights counted towards the batch guard passes" "$tmp/exempt-refit" 123 100 "$tmp/eval-change"
expect 0 "an evaluation gainer with the LTC guard passes" "$tmp/search-ltc" 123 100 "$tmp/eval-change"
expect 0 "a non-regression evaluation change needs no LTC, even when it rewrites the search's test data" \
    "$tmp/nonreg" 123 100 "$tmp/eval-change"
expect 1 "a non-regression evaluation change claiming the exemption fails" "$tmp/exempt-nonreg-term" 123 100 "$tmp/eval-change"
expect 0 "paths that only resemble the evaluation's need no LTC" "$tmp/bench-stc" 123 100 "$tmp/eval-lookalike-change"
expect 1 "a non-regression change to the evaluation and the search without LTC fails" \
    "$tmp/nonreg" 123 100 "$tmp/eval-and-search-change"
for path in $sprt_batched_paths; do
    [ -d "$root/$path" ] || fail "$path, a path whose gainers count towards the batch guard, does not exist"
done
expect 1 "a bench change to the net file without LTC fails" "$tmp/bench-stc" 123 100 "$tmp/net-change"
for path in $sprt_ltc_paths; do
    case "$path" in
        */) changed="${path}x" ;;
        *) changed="$path" ;;
    esac
    slug=$(echo "$changed" | tr '/.' '--')
    printf 'docs/roadmap.md\n%s\n' "$changed" > "$tmp/guarded-$slug"
    expect 1 "a gainer touching $changed without LTC fails" "$tmp/bench-stc" 123 100 "$tmp/guarded-$slug"
    expect 1 "a gainer touching $changed with only an exemption fails" "$tmp/exempt" 123 100 "$tmp/guarded-$slug"
    expect 0 "a gainer touching $changed with the LTC guard passes" "$tmp/search-ltc" 123 100 "$tmp/guarded-$slug"
    expect 1 "a non-regression change touching $changed without LTC fails" "$tmp/nonreg" 123 100 "$tmp/guarded-$slug"
    expect 0 "a non-regression change touching $changed with the LTC guard passes" "$tmp/nonreg-ltc" 123 100 "$tmp/guarded-$slug"
    case "$path" in
        */) ;;
        *) [ -f "$root/$path" ] || fail "$path, a path that needs the LTC guard, does not exist" ;;
    esac
done
expect 1 "a changed-files list with CRLF endings still needs the LTC guard for tt.go" "$tmp/exempt" 123 100 "$tmp/guarded-crlf-change"
expect 0 "search files that only resemble the guarded ones accept the exemption" \
    "$tmp/exempt" 123 100 "$tmp/guarded-lookalike-change"
expect 1 "search files that only resemble the guarded ones still need LTC or the exemption" \
    "$tmp/bench-stc" 123 100 "$tmp/guarded-lookalike-change"
expect 0 "paths that only resemble search/ or eval/nnue/ need no LTC" "$tmp/bench-stc" 123 100 "$tmp/lookalike-change"
expect 1 "a bench change with no changed-files list fails" "$tmp/bench-stc" 123 100
expect 1 "a bench change with a missing changed-files list fails" "$tmp/bench-stc" 123 100 "$tmp/absent"
expect 0 "an unchanged bench needs no LTC for a search change" "$tmp/bench" 123 123 "$tmp/search-change"

for path in $sprt_bench_blind_paths; do
    printf 'docs/roadmap.md\n%s\n' "$path" > "$tmp/blind-change"
    printf '%s_test.go\n%s.md\n' "${path%.go}" "$path" > "$tmp/blind-lookalike-change"
    expect 1 "unchanged bench touching $path without evidence fails" "$tmp/bench" 123 123 "$tmp/blind-change"
    expect 0 "unchanged bench touching $path passes with a reason why play is unchanged" \
        "$tmp/play-unchanged" 123 123 "$tmp/blind-change"
    expect 0 "unchanged bench touching $path with STC and LTC lines passes" "$tmp/blind-ltc" 123 123 "$tmp/blind-change"
    expect 1 "unchanged bench touching $path with a failed STC line fails" "$tmp/blind-h0" 123 123 "$tmp/blind-change"
    expect 1 "unchanged bench touching $path with no Base bench line fails" "$tmp/blind-no-base" 123 123 "$tmp/blind-change"
    expect 1 "unchanged bench touching $path with an STC line alone fails" "$tmp/blind-stc" 123 123 "$tmp/blind-change"
    expect 0 "unchanged bench touching files that only resemble $path passes" "$tmp/bench" 123 123 "$tmp/blind-lookalike-change"
done
for file in limits.go timecontrol.go searcher.go ttrules.go tt.go score.go pv.go pvwalk.go; do
    printf 'internal/search/%s\n' "$file" > "$tmp/blind-change"
    expect 1 "the bench is blind to internal/search/$file, so an unchanged count needs evidence" \
        "$tmp/bench" 123 123 "$tmp/blind-change"
done
printf 'internal/search/searcher.go\ninternal/search/mate_test.go\ninternal/search/testdata/timed-decisions.txt\n' \
    > "$tmp/decided-change"
expect 0 "a non-regression change to searcher.go decided at the root passes with its STC alone" \
    "$tmp/decided-nonreg" 123 123 "$tmp/decided-change"
expect 0 "a gainer to searcher.go decided at the root passes with its STC alone" \
    "$tmp/decided-gainer" 123 123 "$tmp/decided-change"
expect 1 "a change decided at the root that changes the bench count fails" \
    "$tmp/decided-changed-bench" 123 100 "$tmp/decided-change"
expect 1 "a change decided at the root that also carries an LTC line fails" \
    "$tmp/decided-and-ltc" 123 123 "$tmp/decided-change"
expect 1 "a change decided at the root that also claims a standard feature fails" \
    "$tmp/decided-and-standard" 123 123 "$tmp/decided-change"
expect 1 "a change decided at the root without its STC fails" "$tmp/decided-no-stc" 123 123 "$tmp/decided-change"
expect 1 "an exemption that only resembles the decided-at-the-root line fails" \
    "$tmp/decided-near-miss" 123 123 "$tmp/decided-change"
expect 1 "the decided-at-the-root line with words added fails" "$tmp/decided-with-reason" 123 123 "$tmp/decided-change"
for guarded in $sprt_ltc_paths; do
    case $guarded in */) guarded=${guarded}x.go ;; esac
    printf 'internal/search/searcher.go\n%s\n' "$guarded" > "$tmp/decided-guarded-change"
    expect 1 "a change decided at the root that also touches $guarded still needs the LTC guard" \
        "$tmp/decided-nonreg" 123 123 "$tmp/decided-guarded-change"
done
for file in pv.go pvwalk.go score.go; do
    printf 'internal/search/searcher.go\ninternal/search/%s\n' "$file" > "$tmp/decided-proof-change"
    expect 1 "a change decided at the root that also touches internal/search/$file, the proof's code, needs the LTC guard" \
        "$tmp/decided-nonreg" 123 123 "$tmp/decided-proof-change"
    expect 0 "a change to internal/search/$file passes with its STC and the LTC guard" \
        "$tmp/blind-ltc" 123 123 "$tmp/decided-proof-change"
done
printf 'internal/search/searcher.go\ninternal/search/pv_test.go\ninternal/search/testdata/pv.go\n' > "$tmp/decided-proof-lookalike"
expect 0 "a change decided at the root may change the proof's tests" "$tmp/decided-nonreg" 123 123 "$tmp/decided-proof-lookalike"
printf 'internal/search/searcher.go\r\n' > "$tmp/blind-change"
expect 1 "unchanged bench touching a blind file in a CRLF list fails" "$tmp/bench" 123 123 "$tmp/blind-change"
expect 0 "a reason why play is unchanged passes with CRLF endings" "$tmp/play-unchanged-crlf" 123 123 "$tmp/blind-change"
expect 1 "an empty reason why play is unchanged fails" "$tmp/play-unchanged-empty" 123 123 "$tmp/blind-change"
expect 1 "a one-word reason why play is unchanged fails" "$tmp/play-unchanged-word" 123 123 "$tmp/blind-change"
expect 1 "the reason's placeholder left in place fails" "$tmp/play-unchanged-placeholder" 123 123 "$tmp/blind-change"
expect 1 "a failed STC line fails beside a reason why play is unchanged" "$tmp/play-unchanged-h0" 123 123 "$tmp/blind-change"
expect 1 "a changed bench that says play is unchanged fails" "$tmp/play-unchanged-ltc" 123 100 "$tmp/blind-change"

printf 'internal/bench/bench.go\ninternal/bench/bench_test.go\ninternal/uci/bench_test.go\ndocs/roadmap.md\nCONTRIBUTING.md\n' > "$tmp/bench-change-files"
sed "s/\$/$(printf "\r")/" "$tmp/bench-change-files" > "$tmp/bench-change-files-crlf"
expect 0 "a change to the bench alone passes with the old bench's count" "$tmp/bench-change" 123 100 "$tmp/bench-change-files"
expect 0 "a change to the bench alone passes with CRLF endings" "$tmp/bench-change-crlf" 123 100 "$tmp/bench-change-files-crlf"
expect 1 "a change to the bench alone fails without evidence" "$tmp/bench" 123 100 "$tmp/bench-change-files"
expect 0 "a change to the bench alone passes with an STC line instead" "$tmp/bench-stc" 123 100 "$tmp/bench-change-files"
expect 1 "a change to the bench that gives only the new count fails" "$tmp/bench-change-new-count" 123 100 "$tmp/bench-change-files"
expect 1 "a change to the bench whose count only starts like the old one fails" "$tmp/bench-change-longer-count" 123 100 "$tmp/bench-change-files"
expect 1 "a change to the bench that gives the old count without a reason fails" "$tmp/bench-change-count-only" 123 100 "$tmp/bench-change-files"
expect 1 "a change to the bench with a failed STC line fails" "$tmp/bench-change-h0" 123 100 "$tmp/bench-change-files"
expect 1 "a change to the bench with no changed-files list fails" "$tmp/bench-change" 123 100
for other in internal/search/negamax.go internal/eval/tables.go internal/board/movegen.go internal/uci/bench.go \
    internal/benchx/x.go internal/search/testdata/x.txt cmd/stone/default.pgo go.mod \
    internal/eval/nnue/stone-3f9a1c0e2b7d.nnue \
    internal/chess/magic_amd64.s scripts/worktree-build.sh; do
    printf 'internal/bench/bench.go\n%s\n' "$other" > "$tmp/bench-and-other"
    expect 1 "a change to the bench and $other can't say play is unchanged" "$tmp/bench-change" 123 100 "$tmp/bench-and-other"
done
printf 'internal/search/negamax_test.go\ndocs/roadmap.md\n' > "$tmp/no-bench-files"
expect 1 "a changed count can't say play is unchanged when the bench didn't change" "$tmp/bench-change" 123 100 "$tmp/no-bench-files"
[ -d "$root/$sprt_bench_path" ] || fail "$sprt_bench_path, the bench's path, does not exist"
expect 0 "a bench change from a zero base needs no LTC for a search change" "$tmp/bench" 123 0 "$tmp/search-change"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
