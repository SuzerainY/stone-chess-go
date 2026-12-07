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
pause_seconds=1
max_spread_permille=20
noisy_status=3
kiwipete='r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1'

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
    printf '%s\n%s\nquit\n' "$1" "$2" | "$exe" |
        awk '/^Nodes searched:/ { n = $3 } /^Time:/ { t = $2 } /^NPS:/ { s = $2 } END { print n, t, s }'
}

summarise() {
    tr ' ' '\n' | sed '/^$/d' | sort -n |
        awk -v limit="$max_spread_permille" '{ v[NR] = $1 } END {
            m = v[int((NR + 1) / 2)]
            spread = (v[NR] - v[1]) * 1000 / m
            printf "%.1f %.1f%% %d\n", m / 1e6, spread / 10, (spread > limit)
        }'
}

measure() {
    run_once "$2" "$3" > /dev/null
    times=
    rates=
    i=0
    while [ $i -lt $runs ]; do
        sleep $pause_seconds
        set -- "$1" "$2" "$3" "$4" $(run_once "$2" "$3")
        [ "$5" = "$4" ] || fail "$1: $5 nodes, want $4"
        times="$times $6"
        rates="$rates $7"
        i=$((i + 1))
    done
    set -- "$1" "$4" "$times" $(echo "$rates" | summarise)
    echo "$1: times (ms)$3, median $4 Mnps, spread $5" >&2
    echo "| $1 | $2 |$3 | $4 | $5 |"
    return "$6"
}

[ "$(build_setting vcs.modified)" = false ] || fail "$exe was not built from a clean, committed tree"
[ -n "$(build_setting GOAMD64)" ] || fail "$exe is not an amd64 build"

pinned=$(pin_to_core)
result=0
rows=$(
    status=0
    measure "Kiwipete d5, every leaf made" "position fen $kiwipete" "go perft 5 leaves" 193690690 || status=$noisy_status
    measure "Kiwipete d5, bulk counting" "position fen $kiwipete" "go perft 5" 193690690 || status=$noisy_status
    measure "Start position d6, every leaf made" "position startpos" "go perft 6 leaves" 119060324 || status=$noisy_status
    measure "Start position d6, bulk counting" "position startpos" "go perft 6" 119060324 || status=$noisy_status
    exit $status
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

| Case | Nodes | Times (ms) | Median Mnps | Spread |
|---|---|---|---|---|
$rows
EOF
