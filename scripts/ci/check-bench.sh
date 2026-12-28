#!/bin/sh
# Checks the Bench line against the code, and the SPRT evidence when the count changed, unless only the bench itself did, or when a file the bench is blind to did: bounds, game caps, the LTC guard and LTC exemptions, rejoining STC and LTC lines a merge wrapped (CONTRIBUTING.md section 4). Usage: check-bench.sh <message-file> <head-nodes> [<base-nodes> [<changed-files>]]

msg_file="$1"
head_nodes="$2"
base_nodes="$3"
changed_files="$4"
failures=0
. "$(dirname "$0")/../sprt-settings.sh"
exemption_form='LTC-exempt: standard [A-Za-z0-9-]+( [A-Za-z0-9-]+)*'
exemption_width=72
play_unchanged_form='Play unchanged:( +[^ ]+){3,}'

if [ ! -f "$msg_file" ] || [ -z "$head_nodes" ]; then
    echo "usage: check-bench.sh <message-file> <head-nodes> [<base-nodes> [<changed-files>]]" >&2
    exit 2
fi

message() {
    tr -d '\r' < "$msg_file" | awk '
        function flush() { if (held != "") print held; held = "" }
        /^(STC|LTC): / { flush(); held = $0; next }
        held != "" && $0 != "" && $0 !~ /^[A-Za-z][A-Za-z -]*: / { held = held " " $0; next }
        { flush(); print }
        END { flush() }'
}

refuse() {
    echo "::error::$1"
    failures=$((failures + 1))
}

trailer_values() {
    message | sed -n -E "s/^$1: *([0-9]+) *\$/\\1/p"
}

sprt_results() {
    awk -v alpha="$sprt_alpha" -v beta="$sprt_beta" -v gainer="$sprt_gainer_bounds" -v nonreg="$sprt_nonreg_bounds" \
        -v at_cap="$sprt_passes_at_cap" -v stc_tc="$sprt_stc_tc" -v ltc_tc="$sprt_ltc_tc" -v stc_cap="$sprt_stc_max_games" -v ltc_cap="$sprt_ltc_max_games" '
        BEGIN {
            llr_bound = sprintf("%.2f", log((1 - beta) / alpha)) + 0
            tc["STC"] = stc_tc
            tc["LTC"] = ltc_tc
            cap["STC"] = stc_cap
            cap["LTC"] = ltc_cap
            allowed["STC"] = shown(gainer) " or " shown(nonreg)
            allowed["LTC"] = shown(nonreg) " (the guard)"
        }
        function shown(bounds) { sub(/,/, ", ", bounds); return "[" bounds "]" }
        function refuse(text) { print "::error::" label " line: " text; failed = 1 }
        function has_token(line, token,    fields, n, i) {
            n = split(line, fields, /[ ,]+/)
            for (i = 1; i <= n; i++) if (fields[i] == token) return 1
            return 0
        }
        function kind() { return bounds == gainer ? "gainer" : "nonreg" }
        function may_pass_at_cap() { return index(" " at_cap " ", " " label ":" kind() " ") > 0 }
        function passed_at_cap() { return may_pass_at_cap() && games == cap[label] && llr > 0 }
        function check_pass() {
            if (llr >= upper || passed_at_cap()) return
            if (may_pass_at_cap())
                refuse("LLR " llr_text " is below the upper bound " upper_text ", and this SPRT passes at the cap only with exactly " cap[label] " games and an LLR above 0, so it did not pass.")
            else
                refuse("LLR " llr_text " is below the upper bound " upper_text ", so the SPRT did not pass. An STC non-regression SPRT never passes at the cap.")
        }
        /^(STC|LTC): / {
            label = substr($0, 1, 3)
            if (!has_token($0, tc[label]))
                refuse("no time control " tc[label] ": an " label " SPRT is played at " tc[label] ".")
            if (!match($0, /LLR -?[0-9.]+ \(-?[0-9.]+, *-?[0-9.]+\) \[-?[0-9.]+, *-?[0-9.]+\]/)) {
                refuse("no result in the form LLR <llr> (<lower>, <upper>) [<elo0>, <elo1>]. Copy the line sprt.sh printed.")
                next
            }
            result = substr($0, RSTART + 4, RLENGTH - 4)
            gsub(/[](),[]/, " ", result)
            split(result, v, " ")
            llr_text = v[1]; upper_text = v[3]
            llr = v[1] + 0; lower = v[2] + 0; upper = v[3] + 0; bounds = (v[4] + 0) "," (v[5] + 0)
            if (lower != -llr_bound || upper != llr_bound)
                refuse("LLR bounds (" v[2] ", " v[3] ") are not (-" llr_bound ", " llr_bound "): alpha must be " alpha " and beta " beta ".")
            if (bounds != nonreg && !(label == "STC" && bounds == gainer))
                refuse("bounds [" v[4] ", " v[5] "] are not allowed; CONTRIBUTING.md section 4 allows " allowed[label] " on an " label " line.")
            if (!match($0, /[0-9]+ games/)) {
                refuse("no game count in the form <games> games. Copy the line sprt.sh printed.")
                next
            }
            games = substr($0, RSTART, RLENGTH) + 0
            if (games > cap[label])
                refuse(games " games is above the cap of " cap[label] " games for an " label " SPRT.")
            else
                check_pass()
        }
        END { exit failed }
    '
}

files_under() {
    tr -d '\r' < "$changed_files" | awk -v paths="$1" '
        BEGIN { count = split(paths, list, " ") }
        /_test\.go$/ || /\/testdata\// { next }
        {
            for (i = 1; i <= count; i++)
                if ($0 == list[i] || (list[i] ~ /\/$/ && index($0, list[i]) == 1)) { print; next }
        }'
}

files_beside_bench() {
    tr -d '\r' < "$changed_files" | awk -v bench="$sprt_bench_path" '
        index($0, bench) == 1 || /_test\.go$/ || /^docs\// || /^[^\/]*\.md$/ { next }
        { print }'
}

has_line() {
    message | grep -Eq "^$1: "
}

stc_bounds() {
    message | awk '/^STC: / && match($0, /\) *\[-?[0-9.]+, *-?[0-9.]+\]/) {
        bounds = substr($0, RSTART, RLENGTH)
        gsub(/[]()[ ]/, "", bounds)
        split(bounds, v, ",")
        print (v[1] + 0) "," (v[2] + 0)
    }'
}

check_standard_exemption() {
    echo "$1" | grep -Eqx "$exemption_form" && [ "${#1}" -le "$exemption_width" ] ||
        refuse "'$1' is not in the form 'LTC-exempt: standard <feature>': the feature's name in words of letters, digits and hyphens, with no engine names or references, and the whole line at most $exemption_width characters; or exactly '$sprt_decided_exemption' (CONTRIBUTING.md section 4)."
    ! stc_bounds | grep -qx -- "$sprt_nonreg_bounds" ||
        refuse "A non-regression change can't claim a standard exemption, so it needs the LTC guard's 'LTC:' line (CONTRIBUTING.md section 4)."
}

check_decided_exemption() {
    [ "$base_nodes" = "$head_nodes" ] ||
        refuse "'$sprt_decided_exemption' covers a change that alters play only once the root's result is proven, so it leaves the bench count unchanged, but the count changed ($base_nodes -> $head_nodes). Add the LTC guard's 'LTC:' line (CONTRIBUTING.md section 4)."
    proof=$([ ! -f "$changed_files" ] || files_under "$sprt_proof_paths" | head -n 1)
    [ -z "$proof" ] ||
        refuse "'$sprt_decided_exemption' never covers the code that verifies the proof, and the change touches $proof. Add the LTC guard's 'LTC:' line (CONTRIBUTING.md section 4)."
}

check_exemption() {
    count=$(message | grep -c '^LTC-exempt:')
    [ "$count" -gt 0 ] || return 0
    line=$(message | grep '^LTC-exempt:' | head -n 1)
    [ "$count" -eq 1 ] ||
        refuse "The message has $count 'LTC-exempt:' lines. An exemption covers one standard search feature, one evaluation term, one refit of the evaluation's weights or one change decided at the root, and a PR carries only one (CONTRIBUTING.md section 4)."
    if [ "$line" = "$sprt_decided_exemption" ]; then
        check_decided_exemption
    else
        check_standard_exemption "$line"
    fi
    ! has_line LTC ||
        refuse "The message has both an 'LTC:' line and an 'LTC-exempt:' line. Keep the 'LTC:' line, the guard's result, and remove the exemption."
}

check_sprt_lines() {
    message | sprt_results || failures=$((failures + 1))
}

says_play_unchanged() {
    message | grep -q '^Play unchanged:' || return 1
    message | grep '^Play unchanged:' | grep -Evqx "$play_unchanged_form" || return 0
    refuse "A 'Play unchanged:' line needs a reason of at least three words that a reviewer can check, such as 'Play unchanged: moves code only' (CONTRIBUTING.md section 4)."
}

says_count() {
    message | grep '^Play unchanged:' | tr -c '0-9\n' ' ' | grep -Eq "(^| )$1( |\$)"
}

check_bench_change() {
    [ -f "$changed_files" ] || {
        refuse "CI has no list of the changed files, so it can't tell whether only the bench changed."
        return
    }
    other=$(files_beside_bench | head -n 1)
    [ -z "$other" ] || {
        refuse "$why, and the change touches $other, so the message can't say 'Play unchanged:'. Remove that line and add the SPRT lines, or change the bench in a PR of its own (CONTRIBUTING.md section 4)."
        return
    }
    [ -n "$(files_under "$sprt_bench_path")" ] ||
        refuse "$why, but the change touches nothing in $sprt_bench_path, so the message can't say 'Play unchanged:'."
    says_play_unchanged
    says_count "$base_nodes" ||
        refuse "$why, so the 'Play unchanged:' line must give the count of the new code under the old bench, which is the base's: $base_nodes. For example: 'Play unchanged: the old bench still counts $base_nodes' (CONTRIBUTING.md section 4)."
}

finish() {
    [ "$failures" -eq 0 ] || exit 1
    echo "$1"
    exit 0
}

claimed=$(trailer_values Bench | tail -n 1)

if [ -z "$claimed" ]; then
    echo "::error::The message has no 'Bench: <nodes>' line. Add this line at the end of the PR description: Bench: $head_nodes"
    exit 1
fi

if [ "$claimed" != "$head_nodes" ]; then
    echo "::error::The message says 'Bench: $claimed' but the code gives $head_nodes nodes. Change the line to: Bench: $head_nodes"
    exit 1
fi

[ -n "$base_nodes" ] || finish "Bench $head_nodes matches the message."

if [ "$base_nodes" = "$head_nodes" ]; then
    [ -f "$changed_files" ] ||
        refuse "CI has no list of the changed files, so it can't tell whether the change touches a file the bench is blind to."
    blind=$([ ! -f "$changed_files" ] || files_under "$sprt_bench_blind_paths" | head -n 1)
    if [ -z "$blind" ] || says_play_unchanged; then
        check_sprt_lines
        finish "Bench $head_nodes matches the message and is unchanged from the base branch."
    fi
    why="The bench count is unchanged, but it can't show whether a change to $blind alters play"
    has_line STC || {
        refuse "$why. If play can't change, as in a refactor, add a line 'Play unchanged: <reason>'. If it can, add the SPRT lines that a changed bench count needs (CONTRIBUTING.md section 4)."
        finish
    }
    result="Bench $head_nodes is unchanged, with an STC result for the change to $blind."
elif [ "$base_nodes" = 0 ]; then
    echo "Bench changed: 0 -> $head_nodes. The base branch has no search to test against, so no STC result is required; the description must carry the first search's evidence (docs/roadmap.md, Phase 2)."
    exit 0
else
    why="The bench count changed ($base_nodes -> $head_nodes)"
    result="Bench changed: $base_nodes -> $head_nodes, with an STC result against the current base."
    if has_line 'Play unchanged'; then
        check_bench_change
        check_sprt_lines
        finish "Bench changed: $base_nodes -> $head_nodes, by a change to the bench alone."
    fi
fi

has_line STC ||
    refuse "$why, so this change needs an SPRT result. Add the 'STC:' line (and 'LTC:' if required) from CONTRIBUTING.md section 4. If only the bench itself changed, add 'Play unchanged: the old bench still counts $base_nodes' instead."

check_sprt_lines
check_exemption

if [ ! -f "$changed_files" ]; then
    refuse "CI has no list of the changed files, so it can't tell whether an LTC SPRT is required."
elif guarded=$(files_under "$sprt_ltc_paths") && [ -n "$guarded" ]; then
    has_line LTC ||
        refuse "$why, and the change touches $(echo "$guarded" | head -n 1), so it needs the LTC guard whatever an 'LTC-exempt:' line says. Add the 'LTC:' line (CONTRIBUTING.md section 4)."
elif exemptible=$(files_under "$sprt_exemptible_paths") && [ -n "$exemptible" ]; then
    has_line LTC || has_line LTC-exempt ||
        refuse "$why, and the change touches $(echo "$exemptible" | head -n 1), so it needs the LTC guard's 'LTC:' line, or 'LTC-exempt: standard <feature>' for a standard search feature, or '$sprt_decided_exemption' for a change that alters play only once the root's result is proven (CONTRIBUTING.md section 4)."
elif batched=$(files_under "$sprt_batched_paths") && [ -n "$batched" ] && stc_bounds | grep -qx -- "$sprt_gainer_bounds"; then
    has_line LTC || has_line LTC-exempt ||
        refuse "$why, and the change is a gainer that touches $(echo "$batched" | head -n 1), so it needs 'LTC-exempt: standard <term>', or 'LTC-exempt: standard evaluation weight fit' for a refit, which counts it towards the batch guard, or the LTC guard's 'LTC:' line (CONTRIBUTING.md section 4)."
fi

tested=$(trailer_values 'Base bench')
[ -n "$tested" ] ||
    refuse "$why, so the message needs the 'Base bench:' line that sprt.sh prints with its result. It records the base the SPRT was played against."
for nodes in $tested; do
    [ "$nodes" = "$base_nodes" ] ||
        refuse "An SPRT was played against a base with bench $nodes, but the base branch now benches $base_nodes: main has changed since. Rebase, rerun the SPRT and replace its lines (CONTRIBUTING.md section 5)."
done

finish "$result"
