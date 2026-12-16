#!/bin/sh
# Measures the bench speed of HEAD against a base commit in paired, interleaved rounds and prints the NPS trailer (CONTRIBUTING.md section 4). Usage: nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]

min_rounds=15
fresh_profiles=4
fresh_rounds=6
min_sample_seconds=2
sample_margin=1.25
footprint_hash_mb=256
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
profiles=1
if [ "$fresh" -eq 1 ]; then
    profiles=$fresh_profiles
    min_rounds=$fresh_rounds
fi
rounds=${NPS_ROUNDS:-$min_rounds}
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

sides="base new"
commit_new=$(git rev-parse --verify HEAD) || refuse "HEAD names no commit"
commit_base=$(git rev-parse --verify --quiet "$base^{commit}") || refuse "$base names no commit"
if [ -n "$control" ]; then
    sides="base new control"
    commit_control=$(git rev-parse --verify --quiet "$control^{commit}") || refuse "$control names no commit"
fi

commit_of() {
    eval "echo \"\$commit_${1%%-*}\""
}

builds_of() {
    if [ "$fresh" -eq 0 ]; then
        echo "$1"
        return
    fi
    b=1
    while [ $b -le "$profiles" ]; do
        echo "$1-$b"
        b=$((b + 1))
    done
}

interleaved_builds() {
    for side in $sides; do
        builds_of "$side" | awk -v side="$side" '{ print NR, side, $0 }'
    done | sort -s -n -k 1,1 | cut -d ' ' -f 3 | paste -s -d ' ' -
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
    repeats=$(cat "$out/repeats-$1")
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
    repeats_for $result > "$out/repeats-$1"
}

in_order() {
    if [ $(($1 % 2)) -eq 1 ]; then
        echo "$names"
    else
        echo "$names" | awk '{ for (i = NF; i > 0; i--) printf "%s%s", $i, (i > 1 ? " " : "\n") }'
    fi
}

play_round() {
    why=$(quiet_machine) || no_result "$why during round $1; stop it first"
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

side_median() {
    for build in $(builds_of "$1"); do
        cut -d ' ' -f 2 "$out/samples-$build"
    done | sort -n | awk '{ v[NR] = $1 } END { print v[int((NR + 1) / 2)] }'
}

student_t='function student_t(df,    z, t) {
    z = 1.959964
    t = z + (z ^ 3 + z) / (4 * df)
    t += (5 * z ^ 5 + 16 * z ^ 3 + 3 * z) / (96 * df ^ 2)
    return t + (3 * z ^ 7 + 19 * z ^ 5 + 17 * z ^ 3 - 15 * z) / (384 * df ^ 3)
}'

change_over_rounds() {
    awk "$student_t"'
        NR == FNR { from[$1] = $2; next }
        $1 in from { n++; r[n] = $2 / from[$1]; sum += r[n] }
        END {
            mean = sum / n
            for (i = 1; i <= n; i++) squares += (r[i] - mean) ^ 2
            width = student_t(n - 1) * sqrt(squares / (n - 1) / n) * 100
            printf "%+.2f %.2f %.2f\n", (mean - 1) * 100, width, width
        }' "$out/samples-base" "$out/samples-$1"
}

change_over_profiles() {
    for build in $(builds_of base) $(builds_of "$1"); do
        awk -v side="${build%%-*}" -v build="$build" '{ print side, build, $1, $2 }' "$out/samples-$build"
    done | awk -v side="$1" "$student_t"'
        {
            if (!($2 in side_of)) { side_of[$2] = $1; builds[$1]++; total++ }
            if (!($3 in round_sum)) rounds++
            round_sum[$3] += $4
            build[NR] = $2; round[NR] = $3; nps[NR] = $4
        }
        END {
            for (i = 1; i <= NR; i++) {
                share[i] = nps[i] * total / round_sum[round[i]]
                mean[build[i]] += share[i] / rounds
            }
            for (i = 1; i <= NR; i++) residual += (share[i] - mean[build[i]]) ^ 2
            for (b in mean) side_mean[side_of[b]] += mean[b] / builds[side_of[b]]
            for (b in mean) between += (mean[b] - side_mean[side_of[b]]) ^ 2
            k = builds["base"]
            df = 2 * k - 2
            sampling_df = (total - 1) * (rounds - 1)
            base = side_mean["base"]
            width = student_t(df) * sqrt(2 * between / df / k) / base * 100
            sampling = student_t(sampling_df) * sqrt(2 * residual / sampling_df / (k * rounds)) / base * 100
            printf "%+.2f %.2f %.2f\n", (side_mean[side] / base - 1) * 100, width, sampling
        }'
}

change() {
    if [ "$fresh" -eq 0 ]; then
        change_over_rounds "$1"
    else
        change_over_profiles "$1"
    fi
}

side_profiles() {
    if [ "$fresh" -eq 0 ]; then
        profile "$1"
    else
        echo "$profiles fresh"
    fi
}

no_claim() {
    fail "$1. This is the run's result: report it with its interval and don't measure again" $no_claim_status
}

no_result() {
    fail "$1. This run is not a result: measure again" $noisy_status
}

mnps() {
    awk -v nps="$1" 'BEGIN { printf "%.2fM\n", nps / 1e6 }'
}

above() {
    awk -v a="$1" -v b="$2" 'BEGIN { exit !(a > b) }'
}

names=$(interleaved_builds)
rm -f "$out"/runs-* "$out"/samples-* "$out"/repeats-*
for name in $names; do
    build_ref "$(commit_of "$name")" ./cmd/stone "$(binary "$name")" "$out/src-$name" "$(fresh_profile "$name")" ||
        refuse "the $name build failed"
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
repeated=$(for name in $names; do printf '%s %s runs, ' "$name" "$(cat "$out/repeats-$name")"; done | sed 's/, $//')
method="one warm-up round sets the repeats, then $rounds paired rounds, each taking one sample of every build, the order"
method="$method reversed every other round; a sample repeats the bench to last at least $min_sample_seconds s: $repeated"
[ "$fresh" -eq 0 ] || method="$method; $profiles builds per side, each from its own fresh PGO profile of $wb_profile_length, recorded at idle"
echo "Method: $method"
for name in $names; do
    set -- $(stats "$name")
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
    no_result "a sample lasted $short s, under $min_sample_seconds s: the machine sped up after the warm-up"

if [ "$fresh" -eq 0 ]; then
    evidence="$rounds paired rounds of samples of at least $min_sample_seconds s, 95% interval"
    basis="95%, $rounds paired rounds"
else
    evidence="$profiles fresh profiles per side, $rounds rounds of samples of at least $min_sample_seconds s, 95% interval"
    basis="95%, $profiles fresh profiles per side, $rounds rounds; sampling noise alone"
fi
noisy=0
for side in $sides; do
    [ "$side" != base ] || continue
    set -- $(change "$side")
    eval "gain_$side=$1 width_$side=$2"
    if [ "$fresh" -eq 0 ]; then
        echo "$side against base: $1% ± $2% ($basis)"
    else
        echo "$side against base: $1% ± $2% ($basis ± $3%)"
    fi
    above "$3" "$max_half_width_percent" && noisy=1
done
[ "$noisy" -eq 0 ] ||
    no_result "sampling noise is wider than ±$max_half_width_percent%: find its cause first"

above "$(awk -v g="$gain_new" 'BEGIN { print -g }')" "$width_new" &&
    no_claim "a slowdown: HEAD is $gain_new% ± $width_new% against the base"
above "$gain_new" "$width_new" ||
    no_claim "no speed-up or slowdown shown, which doesn't show they are equal: HEAD is $gain_new% ± $width_new% against the base"
if [ -n "$control" ]; then
    above "$gain_new" "$(awk -v n="$gain_control" -v f="$control_factor" 'BEGIN { print f * (n < 0 ? -n : n) }')" ||
        no_claim "$gain_new% ± $width_new% is within placement noise: under $control_factor× the control's $gain_control%"
    evidence="$evidence, control $gain_control% ± $width_control%"
else
    above "$min_claim_percent" "$gain_new" &&
        no_claim "$gain_new% ± $width_new% is under $min_claim_percent%, which needs a control-ref from the start"
fi
case $concurrent in
    0) where=$placement ;;
    *) where="$concurrent concurrent, hash $footprint_hash_mb MB" ;;
esac
speeds="$(mnps "$(side_median base)") → $(mnps "$(side_median new)")"
echo "NPS: $speeds ($gain_new% ± $width_new%), $evidence, PGO $(side_profiles base)/$(side_profiles new), $where"
