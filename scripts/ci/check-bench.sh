#!/bin/sh
# Checks the Bench line against the code, and the SPRT evidence when the count changed, rejoining STC and LTC lines a merge wrapped (CONTRIBUTING.md section 4). Usage: check-bench.sh <message-file> <head-nodes> [<base-nodes> [<changed-files>]]

msg_file="$1"
head_nodes="$2"
base_nodes="$3"
changed_files="$4"
failures=0
. "$(dirname "$0")/../sprt-settings.sh"
ltc_paths=$sprt_ltc_paths
case " $sprt_allowed_bounds " in
    *" $sprt_early_gainer_bounds "*) ltc_paths=$sprt_early_ltc_paths ;;
esac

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

ltc_files() {
    tr -d '\r' < "$changed_files" | awk -v paths="$ltc_paths" '
        BEGIN { count = split(paths, list, " ") }
        {
            for (i = 1; i <= count; i++)
                if ($0 == list[i] || (list[i] ~ /\/$/ && index($0, list[i]) == 1)) { print; next }
        }'
}

trailer_values() {
    message | sed -n -E "s/^$1: *([0-9]+) *\$/\\1/p"
}

sprt_results() {
    awk -v alpha="$sprt_alpha" -v beta="$sprt_beta" -v allowed="$sprt_allowed_bounds" \
        -v stc_tc="$sprt_stc_tc" -v ltc_tc="$sprt_ltc_tc" '
        BEGIN {
            count = split(allowed, list, " ")
            for (i = 1; i <= count; i++) {
                allowed_set[list[i]] = 1
                shown = list[i]
                sub(/,/, ", ", shown)
                readable = readable (i > 1 ? ", " : "") "[" shown "]"
            }
            llr_bound = sprintf("%.2f", log((1 - beta) / alpha)) + 0
            tc["STC"] = stc_tc
            tc["LTC"] = ltc_tc
        }
        function refuse(text) { print "::error::" label " line: " text; failed = 1 }
        function has_token(line, token,    fields, n, i) {
            n = split(line, fields, /[ ,]+/)
            for (i = 1; i <= n; i++) if (fields[i] == token) return 1
            return 0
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
            llr = v[1] + 0; lower = v[2] + 0; upper = v[3] + 0; bounds = (v[4] + 0) "," (v[5] + 0)
            if (lower != -llr_bound || upper != llr_bound)
                refuse("LLR bounds (" v[2] ", " v[3] ") are not (-" llr_bound ", " llr_bound "): alpha must be " alpha " and beta " beta ".")
            if (llr < upper)
                refuse("LLR " v[1] " is below the upper bound " v[3] ", so the SPRT did not pass.")
            if (!(bounds in allowed_set))
                refuse("bounds [" v[4] ", " v[5] "] are not allowed; CONTRIBUTING.md section 4 allows " readable ".")
        }
        END { exit failed }
    '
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

if [ -z "$base_nodes" ] || [ "$base_nodes" = "$head_nodes" ]; then
    echo "Bench $head_nodes matches the message${base_nodes:+ and is unchanged from the base branch}."
    exit 0
fi

if [ "$base_nodes" = 0 ]; then
    echo "Bench changed: 0 -> $head_nodes. The base branch has no search to test against, so no STC result is required; the description must carry the first search's evidence (docs/roadmap.md, Phase 2)."
    exit 0
fi

message | grep -Eq '^STC: ' ||
    refuse "The bench count changed ($base_nodes -> $head_nodes), so this change needs an SPRT result. Add the 'STC:' line (and 'LTC:' if required) from CONTRIBUTING.md section 4."

message | sprt_results || failures=$((failures + 1))

if [ ! -f "$changed_files" ]; then
    refuse "CI has no list of the changed files, so it can't tell whether an LTC SPRT is required."
elif ltc_changed=$(ltc_files) && [ -n "$ltc_changed" ]; then
    message | grep -Eq '^LTC: ' ||
        refuse "The bench count changed and the change touches $(echo "$ltc_changed" | head -n 1), so it needs an LTC SPRT as well. Add the 'LTC:' line (CONTRIBUTING.md section 4)."
fi

tested=$(trailer_values 'Base bench')
[ -n "$tested" ] ||
    refuse "The bench count changed, so the message needs the 'Base bench:' line that sprt.sh prints with its result. It records the base the SPRT was played against."
for nodes in $tested; do
    [ "$nodes" = "$base_nodes" ] ||
        refuse "An SPRT was played against a base with bench $nodes, but the base branch now benches $base_nodes: main has changed since. Rebase, rerun the SPRT and replace its lines (CONTRIBUTING.md section 5)."
done

if [ "$failures" -ne 0 ]; then
    exit 1
fi
echo "Bench changed: $base_nodes -> $head_nodes, with an STC result against the current base."
