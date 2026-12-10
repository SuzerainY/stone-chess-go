#!/bin/sh
# Runs nps-ab.sh in a throwaway repository against a fake go whose builds print scripted bench results, and checks its refusals, order, verdicts and trailer. Usage: nps-ab_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/nps-ab.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
NPS_CORE=0
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG NPS_CORE GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME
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
        [ -s "$2.pgo" ] && printf '\tbuild\t-pgo=%s\n' "$(cat "$2.pgo")"
        printf '\tbuild\tGOAMD64=%s\n' "$GOAMD64"
        ;;
    build)
        while [ $# -gt 0 ]; do
            [ "$1" = -o ] && out=$2
            shift
        done
        [ -f cmd/stone/default.pgo ] && echo default.pgo > "$out.pgo"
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
chmod +x "$tmp/bin/go"
PATH="$tmp/bin:$PATH"

commit() {
    printf '%s\n' "$1" > "$repo/name"
    printf '%s\n' "$2" > "$repo/nps"
    printf '%s\n' "${3:-13333455}" > "$repo/bench-nodes"
    git -C "$repo" add name nps bench-nodes && git -C "$repo" commit -q -m "build $1"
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

[ "$failures" -eq 0 ] && echo "nps-ab: all tests passed"
[ "$failures" -eq 0 ]
