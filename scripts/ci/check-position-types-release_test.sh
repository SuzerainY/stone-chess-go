#!/bin/sh
# Runs check-position-types-release.sh against throwaway git repositories, one per rule. Usage: check-position-types-release_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-position-types-release.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
tag=position-types-v2.0.0
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

new_repo() {
    rm -rf "$repo"
    git init -q -b main "$repo"
    printf 'one\n' > "$repo/list.go"
    git -C "$repo" add list.go && git -C "$repo" commit -q -m "add the list"
}

expect() {
    want="$1"
    name="$2"
    shift 2
    rm -f "$tmp/notes"
    (cd "$repo" && sh "$script" "$@") > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

check() {
    expect "$1" "$2" "${3:-$tag}" main "${4:-2.0.0}" "$tmp/notes"
}

new_repo
git -C "$repo" tag -a -m "Position types 2.0.0" "$tag"
expect 2 "no arguments prints usage"
expect 2 "an empty list version prints usage" "$tag" main "" "$tmp/notes"
check 0 "an annotated tag on main whose version is the program's passes"
if [ "$(cat "$tmp/notes")" = "Position types 2.0.0" ]; then
    echo "ok   the notes are the tag message"
else
    echo "FAIL the notes are not the tag message"
    failures=$((failures + 1))
fi
check 1 "a tag for another version than the program's list fails" "$tag" 2.0.1
git -C "$repo" tag -a -m "engine" v2.0.0
check 1 "an engine release tag is not a position-types tag" v2.0.0 2.0.0
git -C "$repo" tag -a -m "candidate" position-types-v2.0.0-rc.1
check 1 "a tag with a suffix fails" position-types-v2.0.0-rc.1 2.0.0-rc.1

new_repo
git -C "$repo" tag "$tag"
check 1 "a lightweight tag fails"

new_repo
git -C "$repo" tag -a -m "tree" "$tag" "HEAD^{tree}"
check 1 "a tag of something other than a commit fails"

new_repo
git -C "$repo" switch -q -c side
printf 'two\n' > "$repo/list.go"
git -C "$repo" commit -q -am "change the list"
git -C "$repo" tag -a -m "Position types 2.0.0" "$tag"
git -C "$repo" switch -q main
check 1 "a tag whose commit is not on main fails"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
