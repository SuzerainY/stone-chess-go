#!/bin/sh
# Runs base.sh on commits in a throwaway repository and checks the base commit it prints. Usage: base_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/base.sh"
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

check() {
    want_status="$1"
    want="$2"
    name="$3"
    shift 3
    got=$(cd "$repo" && sh "$script" "$@" 2> "$tmp/err")
    status=$?
    if [ "$status" -eq "$want_status" ] && [ "$got" = "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $status printing '$got', want exit $want_status printing '$want'"
        sed 's/^/     /' "$tmp/err"
        failures=$((failures + 1))
    fi
}

commit() {
    echo "$1" >> "$repo/$1"
    git -C "$repo" add -A && git -C "$repo" commit -q -m "$1"
    git -C "$repo" rev-parse HEAD
}

git init -q -b main "$repo"
first=$(commit first)
main=$(commit main)
git -C "$repo" checkout -q --detach "$first"
feature=$(commit feature)
git -C "$repo" checkout -q --detach "$main"
git -C "$repo" merge -q --no-ff -m merge "$feature"

check 0 "$main" "a pull request's base is its merge commit's first parent" pull_request
check 0 "$first" "a push's base is its before commit" push "$first"
check 0 "$main" "a push's short before commit is printed in full" push "$(git -C "$repo" rev-parse --short "$main")"
check 1 "" "a push of a new branch has no base" push 0000000000000000000000000000000000000000
check 1 "" "a push from an unknown commit has no base" push 1234567890123456789012345678901234567890
check 1 "" "a push with no before commit has no base" push
check 1 "" "a scheduled run has no base" schedule
check 1 "" "a manual run has no base" workflow_dispatch
check 1 "" "no event has no base"
git -C "$repo" checkout -q --detach "$feature"
check 1 "" "a pull request run that is not on a merge commit has no base" pull_request

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
