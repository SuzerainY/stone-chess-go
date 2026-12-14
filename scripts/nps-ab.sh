#!/bin/sh
# Measures the bench speed of HEAD against a base commit in paired, interleaved rounds and prints the NPS trailer (CONTRIBUTING.md section 4). Usage: nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]

min_rounds=15
min_sample_seconds=2
sample_margin=1.25
footprint_hash_mb=256
rounds=${NPS_ROUNDS:-$min_rounds}
core=${NPS_CORE:-2}
max_half_width_percent=1
min_claim_percent=3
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

quiet_machine() {
    busy=$(running_engines) || {
        echo "the running programs could not be listed"
        return 1
    }
    [ -z "$busy" ] || {
        echo "an engine or the Lichess bot is running ($busy)"
        return 1
    }
}

git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
[ -z "$(git status --porcelain --untracked-files=no)" ] || refuse "HEAD has uncommitted changes; commit them, because HEAD is what gets measured"
why=$(quiet_machine) || refuse "$why; stop it and run again"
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

bench_run() {
    if [ "$concurrent" -eq 0 ]; then
        bench_once "$1"
    else
        bench_concurrent "$1"
    fi
}

repeats_for() {
    awk -v nodes="$1" -v nps="$2" -v least="$min_sample_seconds" -v margin="$sample_margin" 'BEGIN {
        n = least * margin * nps / nodes
        r = int(n)
        if (r < n) r++
        print (r < 1 ? 1 : r)
    }'
}

sample() {
    eval "repeats=\$repeats_$1"
    r=0
    while [ $r -lt "$repeats" ]; do
        result=$(bench_run "$1")
        [ -n "$result" ] || fail "$1: the bench printed no result, or concurrent runs disagreed on its node count"
        echo "$2 $result" >> "$out/runs-$1"
        r=$((r + 1))
    done
    awk -v round="$2" '$1 == round { nodes += $2; seconds += $2 / $3 }
        END { printf "%d %.0f %.3f\n", round, nodes / seconds, seconds }' "$out/runs-$1" >> "$out/samples-$1"
}

warm_up() {
    result=$(bench_run "$1")
    [ -n "$result" ] || fail "$1: the bench printed no result, or concurrent runs disagreed on its node count"
    echo "0 $result" >> "$out/runs-$1"
    eval "repeats_$1=$(repeats_for $result)"
}

in_order() {
    if [ $(($1 % 2)) -eq 1 ]; then
        echo "$names"
    else
        echo "$names" | awk '{ for (i = NF; i > 0; i--) printf "%s%s", $i, (i > 1 ? " " : "\n") }'
    fi
}

play_round() {
    why=$(quiet_machine) || fail "$why during round $1; measure again once it has stopped" $noisy_status
    for name in $(in_order "$1"); do
        if [ "$1" -eq 0 ]; then
            warm_up "$name"
        else
            sample "$name" "$1"
        fi
    done
}

stats() {
    cut -d ' ' -f 2 "$out/samples-$1" | sort -n | awk '{ v[NR] = $1 } END {
        m = v[int((NR + 1) / 2)]
        printf "%d %.1f\n", m, (v[NR] - v[1]) * 100 / m
    }'
}

paired_change() {
    awk 'NR == FNR { from[$1] = $2; next }
        $1 in from { n++; r[n] = $2 / from[$1]; sum += r[n] }
        END {
            mean = sum / n
            for (i = 1; i <= n; i++) squares += (r[i] - mean) ^ 2
            df = n - 1
            z = 1.959964
            t = z + (z ^ 3 + z) / (4 * df)
            t += (5 * z ^ 5 + 16 * z ^ 3 + 3 * z) / (96 * df ^ 2)
            t += (3 * z ^ 7 + 19 * z ^ 5 + 17 * z ^ 3 - 15 * z) / (384 * df ^ 3)
            printf "%+.2f %.2f\n", (mean - 1) * 100, t * sqrt(squares / df / n) * 100
        }' "$out/samples-base" "$out/samples-$1"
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
    rm -f "$out/runs-$name" "$out/samples-$name"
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
repeated=$(for name in $names; do eval "printf '%s %s runs, ' $name \$repeats_$name"; done | sed 's/, $//')
method="one warm-up round sets the repeats, then $rounds paired rounds, each taking one sample of every build, the order"
method="$method reversed every other round; a sample repeats the bench to last at least $min_sample_seconds s: $repeated"
[ "$fresh" -eq 0 ] || method="$method; fresh PGO profiles of $wb_profile_runs bench runs, recorded at idle"
echo "Method: $method"
for name in $names; do
    set -- $(stats "$name")
    eval "median_$name=$1"
    printf '%s %s, %s, PGO %s: median %s nps, spread %s%%, shortest sample %s s, samples %s\n' "$name" \
        "$(git rev-parse --short=12 "$(commit_of "$name")")" "$(go version "$(binary "$name")" | awk '{ print $2 }')" \
        "$(profile "$name")" "$(mnps "$1")" "$2" "$(cut -d ' ' -f 3 "$out/samples-$name" | sort -n | head -n 1)" \
        "$(cut -d ' ' -f 2 "$out/samples-$name" | paste -s -d ' ' -)"
done

counts=$(for name in $names; do cut -d ' ' -f 2 "$out/runs-$name"; done | sort -u | paste -s -d ' ' -)
case $counts in
    *' '*) fail "the bench counts differ ($counts): every run must do identical work, and a perf change keeps the bench count" ;;
esac
echo "Bench: $counts"
short=$(for name in $names; do cut -d ' ' -f 3 "$out/samples-$name"; done | sort -n | head -n 1)
above "$min_sample_seconds" "$short" &&
    fail "a sample lasted $short s, under $min_sample_seconds s: the machine sped up after the warm-up; measure again" $noisy_status

noisy=0
for name in $names; do
    [ "$name" != base ] || continue
    set -- $(paired_change "$name")
    eval "gain_$name=$1 width_$name=$2"
    echo "$name against base: $1% ± $2% (95%, $rounds paired rounds)"
    above "$2" "$max_half_width_percent" && noisy=1
done
[ "$noisy" -eq 0 ] ||
    fail "an interval is wider than ±$max_half_width_percent%: the run is noisy, so find the noise and measure again" $noisy_status

above "$gain_new" "$width_new" || fail "no speed-up shown: HEAD is $gain_new% ± $width_new% against the base" $no_claim_status
evidence="$rounds paired rounds of samples of at least $min_sample_seconds s, 95% interval"
if [ -n "$control" ]; then
    above "$gain_new" "$(awk -v n="$gain_control" -v f="$control_factor" 'BEGIN { print f * (n < 0 ? -n : n) }')" ||
        fail "$gain_new% is within placement noise: under $control_factor× the control's $gain_control%" $no_claim_status
    evidence="$evidence, control $gain_control% ± $width_control%"
else
    above "$min_claim_percent" "$gain_new" &&
        fail "$gain_new% is under $min_claim_percent%: add a control-ref, the base with only a cold-code change" $no_claim_status
fi
case $concurrent in
    0) where=$placement ;;
    *) where="$concurrent concurrent, hash $footprint_hash_mb MB" ;;
esac
echo "NPS: $(mnps "$median_base") → $(mnps "$median_new") ($gain_new% ± $width_new%), $evidence, PGO $(profile base)/$(profile new), $where"
