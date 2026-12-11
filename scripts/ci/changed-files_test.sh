#!/bin/sh
# Runs changed-files.sh on commits in a throwaway repository and checks the paths it prints. Usage: changed-files_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/changed-files.sh"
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

git init -q -b main "$repo"
mkdir -p "$repo/internal/search" "$repo/docs"
echo search > "$repo/internal/search/search.go"
echo readme > "$repo/README.md"
git -C "$repo" add -A && git -C "$repo" commit -q -m base
base=$(git -C "$repo" rev-parse HEAD)
git -C "$repo" mv internal/search/search.go docs/search.md
echo changed >> "$repo/README.md"
git -C "$repo" commit -q -am change

check 0 "$(printf 'README.md\ndocs/search.md\ninternal/search/search.go')" \
    "a push lists every changed file, with a rename as both of its paths" push "$base"
check 0 "" "a push that changes nothing lists no file" push "$(git -C "$repo" rev-parse HEAD)"
check 1 "" "a run with no base commit fails" schedule

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
