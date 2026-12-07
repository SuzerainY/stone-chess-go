#!/bin/sh
# Measures the perft speed baseline for docs/performance.md. Usage: perft-baseline.sh <stone-binary>

set -eu

if [ $# -ne 1 ] || [ ! -x "$1" ]; then
    echo "usage: perft-baseline.sh <stone-binary>" >&2
    exit 2
fi

exe=$1
runs=5
core=${PERFT_CORE:-2}
pause_seconds=3
max_spread_permille=20
noisy_status=3
kiwipete='r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1'
cases="Kiwipete d5, every leaf made|position fen $kiwipete|go perft 5 leaves|193690690|1
Kiwipete d5, bulk counting|position fen $kiwipete|go perft 5|193690690|2
Start position d6, every leaf made|position startpos|go perft 6 leaves|119060324|1
Start position d6, bulk counting|position startpos|go perft 6|119060324|2"

samples=$(mktemp -d)
trap 'rm -rf "$samples"' EXIT

case $(uname -s) in
    Linux) platform=linux ;;
    Darwin) platform=macos ;;
    MINGW* | MSYS* | CYGWIN*) platform=windows ;;
    *) platform=other ;;
esac

fail() {
    echo "perft-baseline: $*" >&2
    exit 1
}

build_setting() {
    go version -m "$exe" | awk -v key="$1" '$1 == "build" && index($2, key "=") == 1 { print substr($2, length(key) + 2) }'
}

pin_to_core() {
    case $platform in
        linux)
            taskset -cp "$core" $$ > /dev/null && echo "logical CPU $core (taskset)" && return
            ;;
        windows)
            powershell.exe -NoProfile -Command \
                "(Get-Process -Id $(cat /proc/$$/winpid)).ProcessorAffinity = $((1 << core))" < /dev/null \
                && echo "logical CPU $core (ProcessorAffinity)" && return
            ;;
        macos | other) ;;
    esac
    echo "not pinned"
}

cpu_name() {
    case $platform in
        linux) sed -n 's/^model name[[:space:]]*: //p' /proc/cpuinfo | head -n 1 ;;
        macos) sysctl -n machdep.cpu.brand_string ;;
        windows) powershell.exe -NoProfile -Command "(Get-CimInstance Win32_Processor).Name" < /dev/null | tr -d '\r' ;;
        other) uname -m ;;
    esac
}

os_build() {
    case $platform in
        linux | other) uname -sr ;;
        macos) echo "macOS $(sw_vers -productVersion)" ;;
        windows) cmd //c ver | tr -d '\r' | sed '/^$/d' ;;
    esac
}

power_plan() {
    case $platform in
        linux) cat "/sys/devices/system/cpu/cpu$core/cpufreq/scaling_governor" 2> /dev/null || echo unknown ;;
        windows) powercfg //getactivescheme | tr -d '\r' | sed -n 's/.*(\(.*\)).*/\1/p' ;;
        macos | other) echo unknown ;;
    esac
}

run_once() {
    commands=$1
    i=0
    while [ $i -lt "$3" ]; do
        commands="$commands
$2"
        i=$((i + 1))
    done
    printf '%s\nquit\n' "$commands" | "$exe" |
        awk -v want="$4" '/^Nodes searched:/ { n++; bad += ($3 != want); nodes += $3 } /^Time:/ { ms += $2 }
            END { print n + 0, bad + 0, nodes + 0, ms + 0 }'
}

run_round() {
    keep=$1
    index=0
    echo "$cases" | while IFS='|' read -r name position command nodes perfts; do
        index=$((index + 1))
        sleep $pause_seconds
        set -- $(run_once "$position" "$command" "$perfts" "$nodes")
        [ "$1" = "$perfts" ] && [ "$2" = 0 ] || fail "$name: $1 of $perfts perfts reported, $2 with a count other than $nodes"
        [ "$keep" = 0 ] || echo "$4 $3" >> "$samples/$index"
    done
}

summarise() {
    sort -n | awk -v limit="$max_spread_permille" '{ v[NR] = $1 } END {
        m = v[int((NR + 1) / 2)]
        spread = (v[NR] - v[1]) * 1000 / m
        printf "%.1f %.1f%% %d\n", m / 1e6, spread / 10, (spread > limit)
    }'
}

report() {
    times=$(cut -d ' ' -f 1 "$samples/$1" | paste -s -d ' ' -)
    set -- "$2" "$3" "$4" "$times" $(awk '{ printf "%.0f\n", $2 * 1000 / $1 }' "$samples/$1" | summarise)
    echo "$1: $3 perft(s) per run, times (ms) $4, median $5 Mnps, spread $6" >&2
    echo "| $1 | $2 | $3 | $4 | $5 | $6 |"
    return "$7"
}

[ "$(build_setting vcs.modified)" = false ] || fail "$exe was not built from a clean, committed tree"
[ -n "$(build_setting GOAMD64)" ] || fail "$exe is not an amd64 build"

pinned=$(pin_to_core)
run_round 0
round=0
while [ $round -lt $runs ]; do
    run_round 1
    round=$((round + 1))
done

result=0
rows=$(
    echo "$cases" | {
        status=0
        index=0
        while IFS='|' read -r name position command nodes perfts; do
            index=$((index + 1))
            report "$index" "$name" "$nodes" "$perfts" || status=$noisy_status
        done
        exit $status
    }
) || result=$?

case $result in
    0) ;;
    "$noisy_status") fail "a spread is over $((max_spread_permille / 10))%: the run is noisy, so find the noise and measure again" ;;
    *) exit "$result" ;;
esac

revision=$(build_setting vcs.revision)
pgo=$(build_setting -pgo)
cpu=$(cpu_name | sed 's/[[:space:]]*$//')
cat << EOF
### $(date -u +%Y-%m-%d), $(echo "$revision" | cut -c 1-7)

- Build: commit $revision, $(go version "$exe" | awk '{ print $2 }'), GOAMD64=$(build_setting GOAMD64), -trimpath=$(build_setting -trimpath), PGO ${pgo:-off}
- Machine: $cpu, $(os_build), power plan $(power_plan), pinned to $pinned
- Method: one warm-up round, then $runs rounds running the cases in turn, each run in a new process after a ${pause_seconds} s pause

| Case | Nodes per perft | Perfts per run | Times per run (ms) | Median Mnps | Spread |
|---|---|---|---|---|---|
$rows
EOF
