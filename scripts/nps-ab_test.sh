#!/bin/sh
# Runs nps-ab.sh in a throwaway repository against a fake go whose builds print scripted bench results, with a fake sleep and CPU times, and checks its refusals, order, verdicts, profiles and trailer. Usage: nps-ab_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/nps-ab.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
FAKE_TEST_BINARY="$tmp/fake-bench.test"
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
NPS_CORE=0
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG FAKE_TEST_BINARY MACHINE_STAT FAKE_LOADS NPS_CORE GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME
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
            echo "set -- $(cat nps)"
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
chmod +x "$tmp/bin/go" "$tmp/bin/sleep"
printf 'cpu 100 0 0 900\ncpu0 0\ncpu1 0\ncpu2 0\ncpu3 0\n' > "$MACHINE_STAT"
PATH="$tmp/bin:$PATH"

commit() {
    printf '%s\n' "$1" > "$repo/name"
    printf '%s\n' "$2" > "$repo/nps"
    printf '%s\n' "${3:-13333455}" > "$repo/bench-nodes"
    mkdir -p "$repo/internal/bench"
    touch "$repo/internal/bench/benchmark-run"
    git -C "$repo" add name nps bench-nodes internal && git -C "$repo" commit -q -m "build $1"
}

repository() {
    rm -rf "$repo" "$tmp/out"
    git init -q -b main "$repo"
    commit base "$1"
    git -C "$repo" tag base
    git -C "$repo" checkout -q -b change
    commit new "$2" "$3"
}

with_control() {
    git -C "$repo" checkout -q -b control base
    commit control "$1"
    git -C "$repo" checkout -q change
}

expect() {
    want="$1"
    name="$2"
    shift 2
    rm -f "$FAKE_LOG"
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

repository 6200000 6850000
expect 2 "no arguments prints usage"
expect 2 "a concurrency of one prints usage" --concurrent 1 base "$tmp/out"
expect 2 "a concurrency that is not a number prints usage" --concurrent x base "$tmp/out"
NPS_ROUNDS=5 expect 2 "fewer than 7 rounds is refused" base "$tmp/out"
expect 2 "a base that names no commit is refused" nowhere "$tmp/out"
echo dirty > "$repo/nps"
expect 2 "uncommitted changes are refused" base "$tmp/out"
git -C "$repo" checkout -q -- nps
FAKE_BUILD_STATUS=1 expect 2 "a failed build is refused" base "$tmp/out"

expect 0 "a clear speed-up passes" base "$tmp/out"
contains "the trailer gives medians, gain, rounds, spreads and PGO" \
    "NPS: 6.20M → 6.85M (+10.5%), median of 7 interleaved rounds, spread 0.0%/0.0%, PGO off/off, "
contains "the bench count is printed" "Bench: 13333455"
if [ "$(sort -u "$tmp/out/stone-new.args")" = "bench" ]; then
    echo "ok   a single process runs bench at its fingerprint hash"
else
    echo "FAIL a single process runs bench at its fingerprint hash: $(sort -u "$tmp/out/stone-new.args" | paste -s -d '|' -)"
    failures=$((failures + 1))
fi
runs "a warm-up round, then the order reverses every other round" \
    "new base base new new base base new new base base new new base base new"

repository "1 6200000" "1 6850000"
expect 0 "the warm-up runs are not counted" base "$tmp/out"

repository 6200000 6850000 13333456
expect 1 "a changed bench count fails" base "$tmp/out"
contains "the counts are named" "the bench counts differ (13333455 13333456)"

repository "6200000 6400000 6200000" 6850000
expect 3 "a spread over 2% fails as noisy" base "$tmp/out"
contains "the noisy spread is shown" "spread 3.2%"

repository 6200000 6100000
expect 4 "a slowdown makes no claim" base "$tmp/out"
contains "the slowdown is named" "no speed-up: HEAD is -1.6% against the base"

repository 6200000 6280000
expect 4 "a gain under 2% needs a control" base "$tmp/out"
contains "the missing control is named" "+1.3% is under 2%: add a control-ref"

with_control 6150000
expect 4 "a gain under twice the control's change is placement noise" base "$tmp/out" control
contains "the placement noise is named" "+1.3% is within placement noise: under 2× the control's -0.8%"
runs "the control is interleaved too" \
    "control new base base new control control new base base new control control new base base new control control new base base new control"

repository 6200000 6280000
with_control 6180000
expect 0 "a gain over twice the control's change passes" base "$tmp/out" control
contains "the trailer names the control" "spread 0.0%/0.0%, control -0.3%, PGO off/off, "

repository 6200000 6850000
expect 0 "the concurrent mode passes" --concurrent 3 base "$tmp/out"
contains "the trailer names the concurrency and the hash" "PGO off/off, 3 concurrent, hash 256 MB"
if [ "$(sort -u "$tmp/out/stone-new.args")" = "bench 256" ]; then
    echo "ok   concurrent runs bench with a 256 MB hash"
else
    echo "FAIL concurrent runs bench with a 256 MB hash: $(sort -u "$tmp/out/stone-new.args" | paste -s -d '|' -)"
    failures=$((failures + 1))
fi
if [ "$(grep -c base "$FAKE_LOG")" -eq 24 ] && [ "$(grep -c new "$FAKE_LOG")" -eq 24 ]; then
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

repository 6200000 6850000
expect 0 "a run with fresh profiles passes" --fresh-pgo base "$tmp/out"
contains "the trailer names each fresh profile by its SHA-256" \
    "PGO fresh@$(short_digest "$tmp/out/stone-base.pgo")/fresh@$(short_digest "$tmp/out/stone-new.pgo"), "
contains "each build's line names its fresh profile" "PGO fresh@$(short_digest "$tmp/out/stone-new.pgo"): median"
contains "the method names the fresh profiles" \
    "the order reversed every other round; fresh PGO profiles of 60 bench runs, recorded at idle"
if grep -q "^profile of new, " "$tmp/out/stone-new.pgo" && grep -q "^profile of base, " "$tmp/out/stone-base.pgo"; then
    echo "ok   each build's profile is kept, recorded from its own commit"
else
    echo "FAIL each build's profile is kept, recorded from its own commit"
    failures=$((failures + 1))
fi

repository 6200000 6850000
expect 0 "fresh profiles and the concurrent mode combine" --fresh-pgo --concurrent 3 base "$tmp/out"
contains "the concurrent trailer names the fresh profiles" "/fresh@$(short_digest "$tmp/out/stone-new.pgo"), 3 concurrent"
expect 0 "the options combine in either order" --concurrent 3 --fresh-pgo base "$tmp/out"
contains "the options in either order give fresh profiles" "/fresh@$(short_digest "$tmp/out/stone-new.pgo"), 3 concurrent"

repository 6850000 6850000
expect 4 "the profile-noise run of HEAD against itself makes no claim" --fresh-pgo HEAD "$tmp/out" HEAD
if [ "$(grep -c '^[a-z]* [0-9a-f]*, go1.27.4, PGO fresh@[0-9a-f]*: median 6.85M nps' "$tmp/output")" -eq 3 ] &&
    [ "$(sort -u "$tmp/out"/stone-*.pgo | wc -l | tr -d ' ')" -eq 3 ]; then
    echo "ok   the profile-noise run prints each of three fresh profiles' median"
else
    echo "FAIL the profile-noise run prints each of three fresh profiles' median"
    sed 's/^/     /' "$tmp/output"
    failures=$((failures + 1))
fi

[ "$failures" -eq 0 ] && echo "nps-ab: all tests passed"
[ "$failures" -eq 0 ]
