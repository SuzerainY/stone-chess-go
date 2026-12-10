#!/bin/sh
# Runs lane.sh against commits in a throwaway repository and checks the lane it prints. Usage: lane_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/lane.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

git init -q -b main "$repo"
mkdir -p "$repo/internal"
echo base > "$repo/README.md"
echo base > "$repo/internal/old.go"
git -C "$repo" add -A && git -C "$repo" commit -q -m base
base=$(git -C "$repo" rev-parse HEAD)

check() {
    want="$1"
    name="$2"
    shift 2
    got=$(cd "$repo" && sh "$script" "$@" 2> "$tmp/err")
    if [ "$got" = "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: lane '$got', want '$want'"
        sed 's/^/     /' "$tmp/err"
        failures=$((failures + 1))
    fi
}

change() {
    for path in "$@"; do
        case "$path" in
            -*) git -C "$repo" rm -q -- "${path#-}" ;;
            *'=>'*) mkdir -p "$repo/$(dirname -- "${path#*=>}")" && git -C "$repo" mv -- "${path%%=>*}" "${path#*=>}" ;;
            *) mkdir -p "$repo/$(dirname -- "$path")" && echo change >> "$repo/$path" ;;
        esac
    done
    git -C "$repo" add -A && git -C "$repo" commit -q -m change
}

on_base() {
    git -C "$repo" checkout -q --detach "$base"
    change "$@"
}

pushed() {
    want="$1"
    name="$2"
    shift 2
    on_base "$@"
    check "$want" "$name" push "$base"
}

merged() {
    want="$1"
    name="$2"
    main_change="$3"
    shift 3
    on_base "$@"
    feature=$(git -C "$repo" rev-parse HEAD)
    on_base "$main_change"
    git -C "$repo" merge -q --no-ff -m merge "$feature"
    check "$want" "$name" pull_request
}

pushed docs "a file under docs/ is documentation" docs/roadmap.md
pushed docs "a file deep under docs/ is documentation" docs/img/board.svg
pushed docs "a Markdown file at the root is documentation" README.md
pushed docs "a file under .claude/ is documentation" .claude/settings.json
pushed docs "docs/, root Markdown and .claude/ together are documentation" \
    docs/roadmap.md CONTRIBUTING.md .claude/agents/chad.md
pushed full "a Go file outside docs/ needs the full lane" internal/board/board.go
pushed full "a Go file under .claude/ needs the full lane" .claude/x.go
pushed full "a Go file under docs/ needs the full lane" docs/example.go
pushed full "go.mod at the root needs the full lane" go.mod
pushed full "go.sum at the root needs the full lane" go.sum
pushed full "go.mod under docs/ needs the full lane" docs/go.mod
pushed full "go.sum under .claude/ needs the full lane" .claude/go.sum
pushed full "testdata/ under docs/ needs the full lane" docs/testdata/suite.epd
pushed full "testdata/ under .claude/ needs the full lane" .claude/testdata/notes.md
pushed full "testdata/ at the root needs the full lane" testdata/notes.md
pushed full "a Markdown file below the root needs the full lane" scripts/README.md
pushed full "a directory that only starts with docs needs the full lane" docsextra/notes.md
pushed full "a directory that only starts with .claude needs the full lane" .claude-old/notes.md
pushed full "a root file that is not Markdown needs the full lane" LICENSE
pushed full "a workflow needs the full lane" .github/workflows/ci.yml
pushed full "a script needs the full lane" scripts/ci/lane.sh
pushed full "the Makefile needs the full lane" Makefile
pushed full "the tools module needs the full lane" tools/go.mod
pushed full "one Go file among documentation needs the full lane" docs/roadmap.md internal/board/board.go
pushed full "a deleted Go file needs the full lane" -internal/old.go
pushed full "a Go file renamed into docs/ needs the full lane" 'internal/old.go=>docs/old.md'

on_base docs/roadmap.md
check docs "a documentation commit pushed after its parent is documentation" push "$base"
check full "a push of a new branch needs the full lane" push 0000000000000000000000000000000000000000
check full "a push with no before commit needs the full lane" push
check full "a push that changes no file needs the full lane" push "$(git -C "$repo" rev-parse HEAD)"
check full "a push from an unknown commit needs the full lane" push 1234567890123456789012345678901234567890
check full "a scheduled run needs the full lane" schedule
check full "a manual run needs the full lane" workflow_dispatch
check full "no event needs the full lane"

merged docs "a pull request that changes only documentation is documentation" README.md docs/roadmap.md
merged docs "a pull request is compared with its first parent, not with older main" \
    internal/board/board.go docs/roadmap.md
merged full "a pull request that changes Go code needs the full lane" README.md internal/board/board.go
on_base docs/roadmap.md
check full "a pull request run that is not on a merge commit needs the full lane" pull_request

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
