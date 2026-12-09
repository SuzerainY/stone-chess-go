#!/bin/sh
# Sources worktree-build.sh in a throwaway repository with a fake go and checks its builds, bench reading and paths. Usage: worktree-build_test.sh

helpers="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/worktree-build.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

mkdir -p "$tmp/bin" "$tmp/dir/sub"
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
printf '%s\n' "go $* GOAMD64=$GOAMD64 in $(basename "$PWD")" >> "$FAKE_LOG"
while [ $# -gt 0 ]; do
    [ "$1" = -o ] && out=$2
    shift
done
printf '#!/bin/sh\necho "Nodes searched"\necho "%s nodes 1000 nps"\n' "$(cat bench-nodes)" > "$out"
chmod +x "$out"
exit "${FAKE_BUILD_STATUS:-0}"
EOF
chmod +x "$tmp/bin/go"
PATH="$tmp/bin:$PATH"

git init -q -b main "$repo"
echo 100 > "$repo/bench-nodes"
git -C "$repo" add bench-nodes && git -C "$repo" commit -q -m old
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
    (cd "$repo" && . "$helpers" && "$@")
}

worktrees() {
    git -C "$repo" worktree list | wc -l | tr -d ' '
}

: > "$FAKE_LOG"
in_repo build_ref main~1 ./cmd/stone "$tmp/old" "$tmp/tree"
check "a build succeeds" "$?" 0
check "the named commit is built, not the working tree" "$(in_repo bench_nodes "$tmp/old")" 100
check "it builds the package for x86-64-v3 inside the worktree" "$(cat "$FAKE_LOG")" \
    "go build -trimpath -o $tmp/old ./cmd/stone GOAMD64=v3 in tree"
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
