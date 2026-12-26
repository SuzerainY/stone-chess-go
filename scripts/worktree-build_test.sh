#!/bin/sh
# Sources worktree-build.sh in a throwaway repository with a fake go, sleep and CPU times, and checks its builds, fresh and kept profiles, bench reading, hashes and paths. Usage: worktree-build_test.sh

helpers="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/worktree-build.sh"
machine="$(dirname -- "$helpers")/machine.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
FAKE_TEST_BINARY="$tmp/fake-bench.test"
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
unset GOEXPERIMENT GOAMD64
export FAKE_LOG FAKE_TEST_BINARY MACHINE_STAT FAKE_LOADS GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

mkdir -p "$tmp/bin" "$tmp/dir/sub"
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
[ "$1" = env ] && echo "" && exit 0
printf '%s\n' "go $* GOEXPERIMENT=$GOEXPERIMENT GOAMD64=$GOAMD64 in $(basename "$PWD")" >> "$FAKE_LOG"
command=$1
while [ $# -gt 0 ]; do
    case $1 in
        -o) out=$2 ;;
        -pgo=*) pgo=${1#-pgo=} ;;
    esac
    shift
done
if [ "$command" = test ]; then
    sed "s/NODES/$(cat bench-nodes)/" "$FAKE_TEST_BINARY" > "$out"
    chmod +x "$out"
    exit 0
fi
printf '#!/bin/sh\necho "Nodes searched"\necho "%s nodes 1000 nps"\n' "$(cat bench-nodes)" > "$out"
[ -z "$pgo" ] || printf '# built with %s\n' "$(cat "$pgo")" >> "$out"
chmod +x "$out"
exit "${FAKE_BUILD_STATUS:-0}"
EOF
cat > "$FAKE_TEST_BINARY" <<'EOF'
#!/bin/sh
echo "bench.test $*" >> "$FAKE_LOG"
if [ "$1" = -test.list ]; then
    [ -f benchmark-run ] && echo BenchmarkRun
    exit 0
fi
while [ $# -gt 1 ]; do
    [ "$1" = -test.cpuprofile ] && echo "profile of NODES" > "$2"
    shift
done
EOF
cat > "$tmp/bin/sleep" <<'EOF'
#!/bin/sh
echo "sleep $1" >> "$FAKE_LOG"
awk -v used="$(cat "$FAKE_LOADS")" -v s="$1" '/^cpu / { busy = $2; idle = $5 }
    END { printf "cpu %d 0 0 %d\n", busy + used * s, idle + 400 * s - used * s }' "$MACHINE_STAT" > "$MACHINE_STAT.next"
cat "$MACHINE_STAT.next" >> "$MACHINE_STAT"
EOF
chmod +x "$tmp/bin/go" "$tmp/bin/sleep"
printf 'cpu 100 0 0 900\ncpu0 0\ncpu1 0\ncpu2 0\ncpu3 0\n' > "$MACHINE_STAT"
echo 0 > "$FAKE_LOADS"
PATH="$tmp/bin:$PATH"

git init -q -b main "$repo"
echo 50 > "$repo/bench-nodes"
mkdir -p "$repo/internal/bench"
touch "$repo/internal/bench/bench_test.go"
git -C "$repo" add bench-nodes internal && git -C "$repo" commit -q -m ancient
git -C "$repo" tag ancient
echo 100 > "$repo/bench-nodes"
touch "$repo/internal/bench/benchmark-run"
git -C "$repo" add bench-nodes internal && git -C "$repo" commit -q -m old
echo 200 > "$repo/bench-nodes"
git -C "$repo" commit -q -am new
echo 300 > "$repo/bench-nodes"
touch "$tmp/dir/sub/file"

check() {
    if [ "$2" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: got \"$2\", want \"$3\""
        failures=$((failures + 1))
    fi
}

in_repo() {
    (cd "$repo" && . "$helpers" && . "$machine" && "$@")
}

worktrees() {
    git -C "$repo" worktree list | wc -l | tr -d ' '
}

: > "$FAKE_LOG"
in_repo build_ref main~1 ./cmd/stone "$tmp/old" "$tmp/tree"
check "a build succeeds" "$?" 0
check "the named commit is built, not the working tree" "$(in_repo bench_nodes "$tmp/old")" 100
check "it builds the package for x86-64-v3 inside the worktree" "$(cat "$FAKE_LOG")" \
    "go build -trimpath -o $tmp/old ./cmd/stone GOEXPERIMENT=simd GOAMD64=v3 in tree"
check "the worktree is removed after a build" "$(worktrees)" 1
check "the worktree directory is gone" "$([ -e "$tmp/tree" ] && echo present)" ""

in_repo build_ref main ./cmd/gauntlet "$tmp/new" "$tmp/tree"
check "another commit and package build" "$(in_repo bench_nodes "$tmp/new")" 200

git -C "$repo" worktree add -q --detach "$tmp/stale" main
in_repo build_ref main~1 ./cmd/stone "$tmp/again" "$tmp/stale"
check "a stale worktree at the path is replaced" "$(in_repo bench_nodes "$tmp/again")" 100
check "the replaced worktree is removed" "$(worktrees)" 1

(FAKE_BUILD_STATUS=3 && export FAKE_BUILD_STATUS && in_repo build_ref main ./cmd/stone "$tmp/broken" "$tmp/tree")
check "a failed build returns its status" "$?" 3
check "the worktree is removed after a failed build" "$(worktrees)" 1

git -C "$repo" worktree add -q --detach "$tmp/gone" main
rm -rf "$tmp/gone"
in_repo build_ref main~1 ./cmd/stone "$tmp/pruned" "$tmp/gone"
check "a registered worktree whose directory is gone is pruned" "$(in_repo bench_nodes "$tmp/pruned")" 100

mkdir "$tmp/plain" && echo 999 > "$tmp/plain/bench-nodes" && touch "$tmp/plain/other"
in_repo build_ref main ./cmd/stone "$tmp/plain-build" "$tmp/plain" 2> /dev/null
check "a plain directory at the worktree path fails the build" "$?" 1
check "a plain directory at the worktree path is never built" "$([ -e "$tmp/plain-build" ] && echo built)" ""

in_repo build_ref nosuchref ./cmd/stone "$tmp/none" "$tmp/tree"
check "an unknown commit fails" "$?" 1
check "an unknown commit leaves no worktree" "$(worktrees)" 1

check "the caller's variables survive a build" "$(cd "$repo" && tree=keep built=keep dir=keep &&
    . "$helpers" && build_ref main ./cmd/stone "$tmp/vars" "$tmp/tree" && absolute bench-nodes > /dev/null &&
    echo "$tree $built $dir")" "keep keep keep"

fresh() {
    rm -f "$tmp/fresh" "$tmp/fresh.pgo"
    : > "$FAKE_LOG"
    (cd "$repo" && . "$helpers" && . "$machine" &&
        build_ref "$1" ./cmd/stone "$tmp/fresh" "$tmp/tree" "$tmp/fresh.pgo" && echo "idle at $idle_busy_cores")
}

check "a fresh-profile build succeeds" "$(fresh main~1)" "idle at 0.00"
check "the profile is the named commit's" "$(cat "$tmp/fresh.pgo")" "profile of 100"
check "the binary is built from that profile" "$(tail -n 1 "$tmp/fresh")" "# built with profile of 100"
check "it compiles the bench tests, checks for BenchmarkRun, waits for idle, profiles 20 s of runs, then builds" \
    "$(cat "$FAKE_LOG")" "go test -c -trimpath -o $tmp/bench.test ./internal/bench GOEXPERIMENT=simd GOAMD64=v3 in tree
bench.test -test.list ^BenchmarkRun$
sleep 10
sleep 10
bench.test -test.run ^$ -test.bench ^BenchmarkRun$ -test.benchtime 20s -test.cpuprofile $tmp/fresh.pgo
go build -trimpath -pgo=$tmp/fresh.pgo -o $tmp/fresh ./cmd/stone GOEXPERIMENT=simd GOAMD64=v3 in tree"
check "the worktree is removed after a fresh-profile build" "$(worktrees)" 1
check "the bench test binary beside the profile is removed" "$([ -e "$tmp/bench.test" ] && echo kept)" ""

rm -f "$tmp/checkout.pgo"
: > "$FAKE_LOG"
git -C "$repo" worktree add -q --detach "$tmp/checkout" main~1
(cd "$tmp/checkout" && . "$helpers" && . "$machine" && record_profile . "$tmp/checkout.pgo")
check "a profile is recorded in a checkout, as make pgo does" "$(cat "$tmp/checkout.pgo")" "profile of 100"
check "a checkout gets no bench test binary" "$(git -C "$tmp/checkout" status --porcelain)" ""
check "the profile of a checkout is recorded at idle too" "$(grep -c '^sleep 10$' "$FAKE_LOG")" 2
git -C "$repo" worktree remove --force "$tmp/checkout"

PGO_SECONDS=5 fresh main > /dev/null
check "PGO_SECONDS sets the profiled bench time" "$(grep -c -- '-test.benchtime 5s' "$FAKE_LOG")" 1

check "a PGO_SECONDS that is not a positive whole number is refused" "$(PGO_SECONDS=0 fresh main 2>&1)" \
    'build: PGO_SECONDS is "0"; it must be a positive whole number of seconds'
check "nothing is built when PGO_SECONDS is refused" "$([ -e "$tmp/fresh" ] && echo built)" ""

check "a commit without BenchmarkRun is refused by name" "$(fresh ancient 2>&1)" \
    "build: $(git -C "$repo" rev-parse --short=12 ancient) has no BenchmarkRun in internal/bench to profile"
check "a commit without BenchmarkRun is never built" "$([ -e "$tmp/fresh" ] && echo built)" ""
check "a commit without BenchmarkRun leaves no worktree" "$(worktrees)" 1
check "a commit without BenchmarkRun leaves no bench test binary" "$([ -e "$tmp/bench.test" ] && echo kept)" ""

echo 120 > "$FAKE_LOADS"
fresh main > /dev/null 2> "$tmp/busy"
check "a machine that stays busy fails the build" "$?" 1
check "a busy machine gets no profile" "$([ -e "$tmp/fresh.pgo" ] && echo profiled)" ""
check "a busy machine gets no build" "$([ -e "$tmp/fresh" ] && echo built)" ""
check "a busy machine is named" "$(grep -c '^machine: still busy after 600 s, 1.20 cores' "$tmp/busy")" 1
check "a busy machine leaves no worktree" "$(worktrees)" 1
echo 0 > "$FAKE_LOADS"

rm -f "$tmp/kept.pgo"
: > "$FAKE_LOG"
in_repo profile_ref main~1 "$tmp/tree" "$tmp/kept.pgo"
check "a commit's profile is recorded on its own" "$(cat "$tmp/kept.pgo")" "profile of 100"
check "recording a profile alone builds nothing and waits for idle" "$(cat "$FAKE_LOG")" \
    "go test -c -trimpath -o $tmp/bench.test ./internal/bench GOEXPERIMENT=simd GOAMD64=v3 in tree
bench.test -test.list ^BenchmarkRun$
sleep 10
sleep 10
bench.test -test.run ^$ -test.bench ^BenchmarkRun$ -test.benchtime 20s -test.cpuprofile $tmp/kept.pgo"
check "the worktree is removed after a profile is recorded" "$(worktrees)" 1
check "recording a profile alone leaves no bench test binary" "$([ -e "$tmp/bench.test" ] && echo kept)" ""
in_repo profile_ref ancient "$tmp/tree" "$tmp/ancient.pgo" 2> /dev/null
check "a commit without BenchmarkRun gets no profile of its own" "$?" 1
check "a refused profile leaves no worktree" "$(worktrees)" 1

: > "$FAKE_LOG"
in_repo build_ref_with_profile main ./cmd/stone "$tmp/with-kept" "$tmp/tree" "$tmp/kept.pgo"
check "a build from a kept profile succeeds" "$?" 0
check "a build from a kept profile records none and uses the one given" "$(cat "$FAKE_LOG")" \
    "go build -trimpath -pgo=$tmp/kept.pgo -o $tmp/with-kept ./cmd/stone GOEXPERIMENT=simd GOAMD64=v3 in tree"
check "the kept profile is built in, whatever the commit" "$(tail -n 1 "$tmp/with-kept")" "# built with profile of 100"
check "the kept profile is left as it was" "$(cat "$tmp/kept.pgo")" "profile of 100"
check "the worktree is removed after a build from a kept profile" "$(worktrees)" 1
(FAKE_BUILD_STATUS=4 && export FAKE_BUILD_STATUS &&
    in_repo build_ref_with_profile main ./cmd/stone "$tmp/with-kept" "$tmp/tree" "$tmp/kept.pgo")
check "a failed build from a kept profile returns its status" "$?" 4
check "the worktree is removed after a failed build from a kept profile" "$(worktrees)" 1

printf 'abc\n' > "$tmp/abc"
check "a file's SHA-256 is its hex digest" "$(. "$helpers" && sha256_of "$tmp/abc")" \
    edeaaff3f1774ad2888673770c6d64097e391bc362d7d6fb34982ddf0efd18cb

check "a relative file is made absolute" "$(cd "$tmp/dir" && . "$helpers" && absolute sub/file)" "$tmp/dir/sub/file"
check "a file in the current directory is made absolute" "$(cd "$tmp/dir/sub" && . "$helpers" && absolute file)" \
    "$tmp/dir/sub/file"
check "a file that does not exist yet keeps its name" "$(cd "$tmp/dir" && . "$helpers" && absolute sub/new.pgn)" \
    "$tmp/dir/sub/new.pgn"
check "a relative directory is made absolute" "$(cd "$tmp/dir" && . "$helpers" && absolute_dir ../dir/sub)" \
    "$tmp/dir/sub"
check "a missing directory fails" "$( (cd "$tmp/dir" && . "$helpers" && absolute_dir absent) > /dev/null 2>&1 ||
    echo failed)" failed
check "CDPATH is ignored" "$(cd "$tmp" && CDPATH="$tmp/dir" && export CDPATH && . "$helpers" &&
    absolute_dir sub 2> /dev/null)" ""

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
