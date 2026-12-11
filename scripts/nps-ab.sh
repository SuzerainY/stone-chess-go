#!/bin/sh
# Measures the bench speed of HEAD against a base commit, interleaved, and prints the NPS trailer (CONTRIBUTING.md section 4). Usage: nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]

min_rounds=7
footprint_hash_mb=256
rounds=${NPS_ROUNDS:-$min_rounds}
core=${NPS_CORE:-2}
max_spread_percent=2
min_claim_percent=2
control_factor=2
noisy_status=3
no_claim_status=4
scripts="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
. "$scripts/worktree-build.sh"
. "$scripts/machine.sh"

usage() {
    echo "usage: nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]" >&2
    exit 2
}

refuse() {
    echo "nps-ab: $1" >&2
    exit 2
}

fail() {
    echo "nps-ab: $1" >&2
    exit "${2:-1}"
}

concurrent=0
fresh=0
while :; do
    case ${1-} in
        --concurrent)
            [ $# -ge 2 ] || usage
            concurrent=$2
            shift 2
            case $concurrent in
                '' | 0 | 1 | *[!0-9]*) usage ;;
            esac
            ;;
        --fresh-pgo)
            fresh=1
            shift
            ;;
        *) break ;;
    esac
done
[ $# -eq 2 ] || [ $# -eq 3 ] || usage
base=$1
out=$2
control=${3-}
case $rounds in
    '' | *[!0-9]*) usage ;;
esac
case $core in
    '' | *[!0-9]*) usage ;;
esac
[ "$rounds" -ge "$min_rounds" ] || refuse "NPS_ROUNDS is $rounds; the evidence rule needs at least $min_rounds"

git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
[ -z "$(git status --porcelain --untracked-files=no)" ] || refuse "HEAD has uncommitted changes; commit them, because HEAD is what gets measured"
mkdir -p "$out" || exit 2
out=$(absolute_dir "$out") || exit 2
exe=$(go env GOEXE) || refuse "go is not on PATH"

names="base new"
commit_new=$(git rev-parse --verify HEAD) || refuse "HEAD names no commit"
commit_base=$(git rev-parse --verify --quiet "$base^{commit}") || refuse "$base names no commit"
if [ -n "$control" ]; then
    names="base new control"
    commit_control=$(git rev-parse --verify --quiet "$control^{commit}") || refuse "$control names no commit"
fi

commit_of() {
    eval "echo \"\$commit_$1\""
}

binary() {
    echo "$out/stone-$1$exe"
}

fresh_profile() {
    [ "$fresh" -eq 0 ] || echo "$out/stone-$1.pgo"
}

profile() {
    setting=$(go version -m "$(binary "$1")" | awk '$1 == "build" && index($2, "-pgo=") == 1 { print substr($2, 6) }')
    case $setting in
        '') echo off ;;
        default.pgo | */cmd/stone/default.pgo)
            echo "default.pgo@$(git rev-parse --short=7 --verify --quiet "$(commit_of "$1"):cmd/stone/default.pgo")"
            ;;
        stone-*.pgo) echo "fresh@$(sha256_of "$out/$setting" | cut -c 1-7)" ;;
        *) echo "$setting" ;;
    esac
}

bench_once() {
    "$(binary "$1")" bench $2 | tr -d '\r' | awk '/^[0-9]+ nodes [0-9]+ nps$/ { print $1, $3 }'
}

bench_concurrent() {
    k=0
    while [ $k -lt "$concurrent" ]; do
        bench_once "$1" "$footprint_hash_mb" > "$out/concurrent-$k" &
        k=$((k + 1))
    done
    wait
    k=0
    while [ $k -lt "$concurrent" ]; do
        cat "$out/concurrent-$k"
        k=$((k + 1))
    done | awk -v want="$concurrent" '
        { counts[$1]; sum += $2; n++ }
        END {
            for (c in counts) kinds++
            if (n == want && kinds == 1) for (c in counts) printf "%s %.0f\n", c, sum / n
        }'
}

bench_round() {
    if [ "$concurrent" -eq 0 ]; then
        bench_once "$1"
    else
        bench_concurrent "$1"
    fi
}

in_order() {
    if [ $(($1 % 2)) -eq 1 ]; then
        echo "$names"
    else
        echo "$names" | awk '{ for (i = NF; i > 0; i--) printf "%s%s", $i, (i > 1 ? " " : "\n") }'
    fi
}

play_round() {
    for name in $(in_order "$1"); do
        result=$(bench_round "$name")
        [ -n "$result" ] || fail "$name: the bench printed no result, or concurrent runs disagreed on its node count"
        [ "$1" -eq 0 ] || echo "$result" >> "$out/samples-$name"
    done
}

stats() {
    cut -d ' ' -f 2 "$out/samples-$1" | sort -n | awk '{ v[NR] = $1 } END {
        m = v[int((NR + 1) / 2)]
        printf "%d %.1f\n", m, (v[NR] - v[1]) * 100 / m
    }'
}

change() {
    awk -v from="$1" -v to="$2" 'BEGIN { printf "%+.1f\n", (to - from) * 100 / from }'
}

mnps() {
    awk -v nps="$1" 'BEGIN { printf "%.2fM\n", nps / 1e6 }'
}

above() {
    awk -v a="$1" -v b="$2" 'BEGIN { exit !(a > b) }'
}

for name in $names; do
    build_ref "$(commit_of "$name")" ./cmd/stone "$(binary "$name")" "$out/src-$name" "$(fresh_profile "$name")" ||
        refuse "the $name build failed"
    rm -f "$out/samples-$name"
done

if [ "$concurrent" -eq 0 ]; then
    placement=$(pin_to_core "$core")
else
    placement="$concurrent concurrent processes, not pinned"
fi
round=0
while [ $round -le "$rounds" ]; do
    play_round $round
    round=$((round + 1))
done

echo "Machine: $(cpu_name | sed 's/[[:space:]]*$//'), $(os_build), power plan $(power_plan "$core"), $placement"
method="one warm-up round, then $rounds rounds, each running every build once, the order reversed every other round"
[ "$fresh" -eq 0 ] || method="$method; fresh PGO profiles of $wb_profile_runs bench runs, recorded at idle"
echo "Method: $method"
noisy=0
for name in $names; do
    set -- $(stats "$name")
    eval "median_$name=$1 spread_$name=$2"
    above "$2" "$max_spread_percent" && noisy=1
    printf '%s %s, %s, PGO %s: median %s nps, spread %s%%, runs %s\n' "$name" \
        "$(git rev-parse --short=12 "$(commit_of "$name")")" "$(go version "$(binary "$name")" | awk '{ print $2 }')" \
        "$(profile "$name")" "$(mnps "$1")" "$2" "$(cut -d ' ' -f 2 "$out/samples-$name" | paste -s -d ' ' -)"
done

counts=$(for name in $names; do cut -d ' ' -f 1 "$out/samples-$name"; done | sort -u | paste -s -d ' ' -)
case $counts in
    *' '*) fail "the bench counts differ ($counts): a perf change keeps the bench count" ;;
esac
echo "Bench: $counts"
[ "$noisy" -eq 0 ] || fail "a spread is over $max_spread_percent%: the run is noisy, so find the noise and measure again" $noisy_status

gain=$(change "$median_base" "$median_new")
above "$gain" 0 || fail "no speed-up: HEAD is $gain% against the base" $no_claim_status
evidence="median of $rounds interleaved rounds, spread $spread_base%/$spread_new%"
if [ -n "$control" ]; then
    noise=$(change "$median_base" "$median_control")
    above "$gain" "$(awk -v n="$noise" -v f="$control_factor" 'BEGIN { print f * (n < 0 ? -n : n) }')" ||
        fail "$gain% is within placement noise: under $control_factor× the control's $noise%" $no_claim_status
    evidence="$evidence, control $noise%"
else
    above "$gain" "$min_claim_percent" ||
        fail "$gain% is under $min_claim_percent%: add a control-ref, the base with only a cold-code change" $no_claim_status
fi
case $concurrent in
    0) where=$placement ;;
    *) where="$concurrent concurrent, hash $footprint_hash_mb MB" ;;
esac
echo "NPS: $(mnps "$median_base") → $(mnps "$median_new") ($gain%), $evidence, PGO $(profile base)/$(profile new), $where"
