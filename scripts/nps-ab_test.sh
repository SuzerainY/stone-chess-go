#!/bin/sh
# Runs nps-ab.sh in a throwaway repository against a fake go whose builds print scripted bench results, with a fake sleep, CPU times and process table, and checks its refusals, order, repeats, intervals, verdicts, profiles and trailer. Usage: nps-ab_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/nps-ab.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
profiles=$(sed -n 's/^fresh_profiles=//p' "$script")
fresh_rounds=$(sed -n 's/^fresh_rounds=//p' "$script")
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
FAKE_TEST_BINARY="$tmp/fake-bench.test"
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
FAKE_PS="$tmp/processes"
NPS_CORE=0
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG FAKE_TEST_BINARY MACHINE_STAT FAKE_LOADS FAKE_PS NPS_CORE GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME
export GIT_COMMITTER_EMAIL

mkdir -p "$tmp/bin"
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
case $1 in
    env) echo "" ;;
    version)
        [ "$2" = -m ] && shift
        echo "$2: go1.27.4"
        [ "$1" = -m ] || exit 0
        [ -s "$2.buildinfo" ] && printf '\tbuild\t-pgo=%s\n' "$(cat "$2.buildinfo")"
        printf '\tbuild\tGOAMD64=%s\n' "$GOAMD64"
        ;;
    test)
        while [ $# -gt 0 ]; do
            [ "$1" = -o ] && out=$2
            shift
        done
        sed "s/NAME/$(cat name)/" "$FAKE_TEST_BINARY" > "$out"
        chmod +x "$out"
        ;;
    build)
        pgo=
        while [ $# -gt 0 ]; do
            case $1 in
                -o) out=$2 ;;
                -pgo=*) pgo=${1#-pgo=} ;;
            esac
            shift
        done
        [ -f cmd/stone/default.pgo ] && echo default.pgo > "$out.buildinfo"
        [ -z "$pgo" ] || basename "$pgo" > "$out.buildinfo"
        {
            echo '#!/bin/sh'
            echo '[ "$1" = bench ] || exit 2'
            echo 'count=$(cat "$0.count" 2> /dev/null || echo 0)'
            echo 'echo "$*" >> "$0.args"'
            echo 'echo $((count + 1)) > "$0.count"'
            echo "echo \"$(cat name)\" >> \"\$FAKE_LOG\""
            speeds="nps-${out##*-}"
            [ -f "$speeds" ] || speeds=nps
            echo "set -- $(cat "$speeds")"
            echo '[ "$count" -lt $# ] || count=$(($# - 1))'
            echo 'shift "$count"'
            printf 'printf "%%s nodes %%s nps\\r\\n" "%s" "$1"\n' "$(cat bench-nodes)"
        } > "$out"
        chmod +x "$out"
        exit "${FAKE_BUILD_STATUS:-0}"
        ;;
esac
EOF
cat > "$FAKE_TEST_BINARY" <<'EOF'
#!/bin/sh
if [ "$1" = -test.list ]; then
    [ -f benchmark-run ] && echo BenchmarkRun
    exit 0
fi
while [ $# -gt 1 ]; do
    [ "$1" = -test.cpuprofile ] && echo "profile of NAME, $$" > "$2"
    shift
done
EOF
cat > "$tmp/bin/sleep" <<'EOF'
#!/bin/sh
awk -v s="$1" '/^cpu / { busy = $2; idle = $5 } END { printf "cpu %d 0 0 %d\n", busy, idle + 400 * s }' \
    "$MACHINE_STAT" > "$MACHINE_STAT.next"
cat "$MACHINE_STAT.next" >> "$MACHINE_STAT"
EOF
cat > "$tmp/bin/ps" <<'EOF'
#!/bin/sh
[ "$1" = -A ] && [ -z "$FAKE_PS_FAIL" ] || exit 1
calls=$(($(cat "$FAKE_PS.calls" 2> /dev/null || echo 0) + 1))
echo "$calls" > "$FAKE_PS.calls"
cat "$FAKE_PS"
[ -z "$FAKE_PS_LATE" ] || [ "$calls" -lt "$FAKE_PS_FROM" ] || echo "$FAKE_PS_LATE"
EOF
chmod +x "$tmp/bin/go" "$tmp/bin/sleep" "$tmp/bin/ps"
echo "/bin/sh nps-ab.sh" > "$FAKE_PS"
printf 'cpu 100 0 0 900\ncpu0 0\ncpu1 0\ncpu2 0\ncpu3 0\n' > "$MACHINE_STAT"
PATH="$tmp/bin:$PATH"

commit() {
    printf '%s\n' "$1" > "$repo/name"
    printf '%s\n' "$2" > "$repo/nps"
    printf '%s\n' "${3:-20000000}" > "$repo/bench-nodes"
    mkdir -p "$repo/internal/bench"
    touch "$repo/internal/bench/benchmark-run"
    git -C "$repo" add name nps bench-nodes internal && git -C "$repo" commit -q -m "build $1"
}

repository() {
    rm -rf "$repo" "$tmp/out"
    git init -q -b main "$repo"
    commit base "$1" "${4-}"
    git -C "$repo" tag base
    git -C "$repo" checkout -q -b change
    commit new "$2" "$3"
}

with_control() {
    git -C "$repo" checkout -q -b control base
    commit control "$1"
    git -C "$repo" checkout -q change
}

from_profiles() {
    git -C "$repo" checkout -q "$1"
    i=1
    while [ $i -le "$profiles" ]; do
        [ $((i % 2)) -eq 1 ] && speed=$2 || speed=$3
        echo "$speed" > "$repo/nps-$i"
        i=$((i + 1))
    done
    git -C "$repo" add . && git -C "$repo" commit -q -m "build $1 from profiles of two speeds"
}

expect() {
    want="$1"
    name="$2"
    shift 2
    rm -f "$FAKE_LOG" "$FAKE_PS.calls"
    (cd "$repo" && sh "$script" "$@") > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

contains() {
    if grep -qF -- "$2" "$tmp/output"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no line containing '$2' in"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

runs() {
    got=$(paste -s -d ' ' - < "$FAKE_LOG")
    if [ "$got" = "$2" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: ran '$got', want '$2'"
        failures=$((failures + 1))
    fi
}

alternating() {
    awk -v a="$1" -v b="$2" -v n="$3" 'BEGIN { for (i = 0; i < n; i++) printf "%s%s", (i % 2 ? b : a), (i < n - 1 ? " " : "\n") }'
}

order() {
    awk -v names="$1" -v rounds="${2:-15}" 'BEGIN {
        n = split(names, name, " ")
        for (r = 0; r <= rounds; r++) for (i = 1; i <= n; i++) {
            k = r % 2 ? i : n + 1 - i
            printf "%s%s", name[k], (r < rounds || i < n ? " " : "\n")
        }
    }'
}

runs_of() {
    grep -c "^$1\$" "$FAKE_LOG"
}

repository 6200000 6850000
expect 2 "no arguments prints usage"
expect 2 "a concurrency of one prints usage" --concurrent 1 base "$tmp/out"
expect 2 "a concurrency that is not a number prints usage" --concurrent x base "$tmp/out"
NPS_ROUNDS=14 expect 2 "fewer than 15 rounds is refused" base "$tmp/out"
expect 2 "a base that names no commit is refused" nowhere "$tmp/out"
echo dirty > "$repo/nps"
expect 2 "uncommitted changes are refused" base "$tmp/out"
git -C "$repo" checkout -q -- nps
FAKE_BUILD_STATUS=1 expect 2 "a failed build is refused" base "$tmp/out"

echo "/usr/bin/python3 lichess-bot.py -v" >> "$FAKE_PS"
expect 2 "a running Lichess bot is refused" base "$tmp/out"
contains "the bot is named" "an engine or the Lichess bot is running (lichess-bot); stop it and run again"
echo "/bin/sh nps-ab.sh" > "$FAKE_PS"
echo "/opt/fastchess/fastchess -engine cmd=stone" >> "$FAKE_PS"
expect 2 "a running engine is refused" base "$tmp/out"
contains "the engine is named" "is running (fastchess); stop it"
if [ ! -s "$FAKE_LOG" ]; then
    echo "ok   a refused run benches nothing"
else
    echo "FAIL a refused run benches nothing: ran $(paste -s -d ' ' - < "$FAKE_LOG")"
    failures=$((failures + 1))
fi
echo "/bin/sh nps-ab.sh" > "$FAKE_PS"
FAKE_PS_FAIL=1 expect 2 "a process table that can't be listed is refused" base "$tmp/out"
contains "the listing failure is named" "the running programs could not be listed"
FAKE_PS_LATE="/usr/bin/python3 lichess-bot.py" FAKE_PS_FROM=5 expect 3 "a bot started during the run fails as noisy" \
    base "$tmp/out"
contains "the round it started in is named" "running (lichess-bot) during round 1; stop it first. This run is not a result: measure again"

expect 0 "a clear speed-up passes" base "$tmp/out"
contains "the trailer gives medians, the paired gain with its interval, the rounds and PGO" \
    "NPS: 6.20M → 6.85M (+10.48% ± 0.00%), 15 paired rounds of samples of at least 2 s, 95% interval, PGO off/off, "
contains "the paired change is printed" "new against base: +10.48% ± 0.00% (95%, 15 paired rounds)"
contains "the bench count is printed" "Bench: 20000000"
contains "the method names the repeats" "a sample repeats the bench to last at least 2 s: base 1 runs, new 1 runs"
if [ "$(sort -u "$tmp/out/stone-new.args")" = "bench" ]; then
    echo "ok   a single process runs bench at its fingerprint hash"
else
    echo "FAIL a single process runs bench at its fingerprint hash: $(sort -u "$tmp/out/stone-new.args" | paste -s -d '|' -)"
    failures=$((failures + 1))
fi
runs "a warm-up round, then the order reverses every other round" "$(order "base new")"

repository "1 6200000" "1 6850000"
expect 0 "the warm-up runs are not counted" base "$tmp/out"

repository 6200000 6850000 5000000 5000000
expect 0 "short benches are repeated" base "$tmp/out"
contains "each build's repeats are named" "at least 2 s: base 4 runs, new 4 runs"
if [ "$(runs_of base)" -eq 61 ] && [ "$(runs_of new)" -eq 61 ]; then
    echo "ok   each sample repeats the bench in fresh processes"
else
    echo "FAIL each sample repeats the bench in fresh processes: base $(runs_of base), new $(runs_of new), want 61"
    failures=$((failures + 1))
fi
contains "the shortest sample is shown" "shortest sample 2.920 s"

repository "6200000 13000000" "6850000 14000000" 5000000 5000000
expect 3 "a sample under 2 s fails as noisy" base "$tmp/out"
contains "the short sample is named" "a sample lasted 1.429 s, under 2 s"

repository 6200000 6850000 20000001
expect 1 "a changed bench count fails" base "$tmp/out"
contains "the counts are named" "the bench counts differ (20000000 20000001)"

repository "$(alternating 6200000 6600000 16)" 6850000
expect 3 "an interval wider than 1% fails as noisy" base "$tmp/out"
contains "the wide interval is shown" "new against base: +6.91% ± 1.91%"
contains "the noise is named, and the run may be repeated" \
    "sampling noise is wider than ±1%: find its cause first. This run is not a result: measure again"

repository "$(alternating 6200000 6600000 16)" "$(alternating 6850000 7292000 16)"
expect 0 "drift shared by both builds in a round cancels in the paired ratio" base "$tmp/out"
contains "the shared drift leaves a narrow interval" "(+10.48% ± 0.00%)"

repository 6200000 6100000
expect 4 "a slowdown makes no claim" base "$tmp/out"
contains "the slowdown is named" "a slowdown: HEAD is -1.61% ± 0.00% against the base"
contains "a run without a claim is still the result" "report it with its interval and don't measure again"

repository "$(alternating 6200000 6250000 16)" 6230000
expect 4 "a change within its interval makes no claim" base "$tmp/out"
contains "it is not called neutral" "no speed-up or slowdown shown, which doesn't show they are equal: HEAD is "

repository 6200000 6280000
expect 4 "a gain under 3% needs a control" base "$tmp/out"
contains "the missing control is named" "+1.29% ± 0.00% is under 3%, which needs a control-ref from the start"

with_control 6150000
expect 4 "a gain under twice the control's change is placement noise" base "$tmp/out" control
contains "the placement noise is named" "+1.29% ± 0.00% is within placement noise: under 2× the control's -0.81%"
runs "the control is interleaved too" "$(order "base new control")"

repository 6200000 6280000
with_control 6180000
expect 0 "a gain over twice the control's change passes" base "$tmp/out" control
contains "the trailer names the control" "95% interval, control -0.32% ± 0.00%, PGO off/off, "

repository 6200000 6850000
expect 0 "the concurrent mode passes" --concurrent 3 base "$tmp/out"
contains "the trailer names the concurrency and the hash" "PGO off/off, 3 concurrent, hash 256 MB"
if [ "$(sort -u "$tmp/out/stone-new.args")" = "bench 256" ]; then
    echo "ok   concurrent runs bench with a 256 MB hash"
else
    echo "FAIL concurrent runs bench with a 256 MB hash: $(sort -u "$tmp/out/stone-new.args" | paste -s -d '|' -)"
    failures=$((failures + 1))
fi
if [ "$(runs_of base)" -eq 48 ] && [ "$(runs_of new)" -eq 48 ]; then
    echo "ok   each concurrent round runs every build in parallel copies"
else
    echo "FAIL each concurrent round runs every build in parallel copies: $(paste -s -d ' ' - < "$FAKE_LOG")"
    failures=$((failures + 1))
fi

repository 6200000 6850000
mkdir -p "$repo/cmd/stone"
echo profile > "$repo/cmd/stone/default.pgo"
git -C "$repo" add cmd/stone/default.pgo && git -C "$repo" commit -q -m "build: profile"
expect 0 "a build with a committed profile passes" base "$tmp/out"
contains "the profile is named by its blob" \
    "PGO off/default.pgo@$(git -C "$repo" rev-parse --short=7 HEAD:cmd/stone/default.pgo)"

short_digest() {
    (. "$(dirname "$script")/worktree-build.sh" && sha256_of "$1" | cut -c 1-7)
}

fresh_order() {
    i=1
    while [ $i -le "$profiles" ]; do
        printf '%s ' "$1"
        i=$((i + 1))
    done
}

repository 6200000 6850000
NPS_ROUNDS=$((fresh_rounds - 1)) expect 2 "fewer rounds than fresh profiles need is refused" --fresh-pgo base "$tmp/out"
expect 0 "a run with fresh profiles passes" --fresh-pgo base "$tmp/out"
contains "the trailer gives the profiles per side" \
    "(+10.48% ± 0.00%), $profiles fresh profiles per side, $fresh_rounds rounds of samples of at least 2 s, 95% interval, PGO $profiles fresh/$profiles fresh, "
contains "the paired change gives the sampling noise beside its interval" \
    "new against base: +10.48% ± 0.00% (95%, $profiles fresh profiles per side, $fresh_rounds rounds; sampling noise alone ± 0.00%)"
contains "each build's line names its fresh profile" \
    "PGO fresh@$(short_digest "$tmp/out/stone-new-1.pgo"): median"
contains "the method names the fresh profiles" \
    "$profiles builds per side, each from its own fresh PGO profile of 20 s of bench runs, recorded at idle"
runs "the sides alternate, and the order reverses every other round" "$(order "$(fresh_order "base new")" "$fresh_rounds")"
if [ "$(sort -u "$tmp/out"/stone-*.pgo | wc -l | tr -d ' ')" -eq $((2 * profiles)) ] &&
    [ "$(grep -l "^profile of new, " "$tmp/out"/stone-new-*.pgo | wc -l | tr -d ' ')" -eq "$profiles" ] &&
    [ "$(grep -l "^profile of base, " "$tmp/out"/stone-base-*.pgo | wc -l | tr -d ' ')" -eq "$profiles" ]; then
    echo "ok   each build's profile is kept, recorded separately from its own commit"
else
    echo "FAIL each build's profile is kept, recorded separately from its own commit"
    failures=$((failures + 1))
fi

repository 6200000 6400000
from_profiles main 6000000 6400000
from_profiles change 6250000 6650000
expect 4 "a gain inside the spread between profiles makes no claim" --fresh-pgo main "$tmp/out"
contains "the spread between profiles widens the interval, not the sampling noise" "sampling noise alone ± 0.00%)"
contains "the unproven gain is reported" "no speed-up or slowdown shown, which doesn't show they are equal: HEAD is +"

repository 6200000 6850000
from_profiles main 6190000 6210000
from_profiles change 6840000 6860000
expect 0 "a gain beyond the spread between profiles passes" --fresh-pgo main "$tmp/out"

repository "$(alternating 6200000 7400000 16)" 6850000
expect 3 "noisy samples are refused whatever the change" --fresh-pgo base "$tmp/out"
contains "the sampling noise is named" "sampling noise is wider than ±1%"

repository 6850000 6200000
expect 4 "a slowdown with fresh profiles makes no claim" --fresh-pgo base "$tmp/out"
contains "the slowdown with fresh profiles is named" "a slowdown: HEAD is -9.49% ± 0.00% against the base"

repository 6200000 6280000
with_control 6180000
expect 0 "a small gain with fresh profiles passes beside its control" --fresh-pgo base "$tmp/out" control
contains "the control is in the trailer" "95% interval, control -0.32% ± 0.00%, PGO $profiles fresh/$profiles fresh, "
runs "the control gets as many fresh profiles" "$(order "$(fresh_order "base new control")" "$fresh_rounds")"

repository 6200000 6850000
expect 0 "fresh profiles and the concurrent mode combine" --fresh-pgo --concurrent 3 base "$tmp/out"
contains "the concurrent trailer names the fresh profiles" "/$profiles fresh, 3 concurrent"
expect 0 "the options combine in either order" --concurrent 3 --fresh-pgo base "$tmp/out"
contains "the options in either order give fresh profiles" "/$profiles fresh, 3 concurrent"

repository 6850000 6850000
expect 4 "HEAD against itself makes no claim" --fresh-pgo HEAD "$tmp/out" HEAD

[ "$failures" -eq 0 ] && echo "nps-ab: all tests passed"
[ "$failures" -eq 0 ]
