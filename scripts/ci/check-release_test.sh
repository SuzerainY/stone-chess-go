#!/bin/sh
# Runs check-release.sh against throwaway git repositories, one per release rule. Usage: check-release_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-release.sh"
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

printf '## [0.1.0] - 2026-12-08\n\n### Strength\n- Gauntlet\n\n### Added\n- First release\n' > "$tmp/notes-ok"
printf '## [0.0.9] - 2026-12-08\n\n### Strength\n- Gauntlet\n' > "$tmp/notes-other-version"
printf 'Release\n\n## [0.1.0] - 2026-12-08\n\n### Strength\n- Gauntlet\n' > "$tmp/notes-text-first"
printf '## [0.1.0] - 2026-12-08\n\n### Added\n- First release\n' > "$tmp/notes-no-strength"
printf '## [0.1.0] - 2026-12-08\n\n### Strengths\n- Gauntlet\n' > "$tmp/notes-strength-misspelt"

commit() {
    printf '%s\n' "$2" > "$repo/$1"
    git -C "$repo" add "$1" && git -C "$repo" commit -q -m "change $1" -m "Bench: $3"
}

candidate() {
    git -C "$repo" tag -a -m "candidate" "$1"
}

release() {
    git -C "$repo" tag -a --cleanup=verbatim -F "${2:-$tmp/notes-ok}" v0.1.0 "${1:-HEAD}"
}

new_repo() {
    rm -rf "$repo"
    git init -q -b main "$repo"
    commit engine.go one "${1:-123}"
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
    expect "$1" "$2" v0.1.0 main 123 "$tmp/notes"
}

message_case() {
    new_repo
    candidate v0.1.0-rc.1
    release HEAD "$1"
    check 1 "$2"
}

new_repo
candidate v0.1.0-rc.1
release
expect 2 "no arguments prints usage"
expect 2 "an empty bench prints usage" v0.1.0 main "" "$tmp/notes"
check 0 "a release on the candidate's commit passes"
if cmp -s "$tmp/notes" "$tmp/notes-ok"; then
    echo "ok   the notes are the tag message"
else
    echo "FAIL the notes are not the tag message"
    failures=$((failures + 1))
fi
expect 1 "a candidate tag is not a release tag" v0.1.0-rc.1 main 123 "$tmp/notes"
expect 1 "a bench that differs from the Bench line fails" v0.1.0 main 124 "$tmp/notes"

new_repo
candidate v0.1.0-rc.1
git -C "$repo" tag v0.1.0
check 1 "a lightweight tag fails"

new_repo
candidate v0.1.0-rc.1
git -C "$repo" tag -a -F "$tmp/notes-ok" v0.1.0
check 1 "a tag message stripped of its ## lines fails"

message_case "$tmp/notes-other-version" "a tag message that starts with another version's heading fails"
message_case "$tmp/notes-text-first" "a tag message with text before its heading fails"
message_case "$tmp/notes-no-strength" "a tag message with no Strength heading fails"
message_case "$tmp/notes-strength-misspelt" "a tag message whose Strength heading is misspelt fails"

new_repo
candidate v0.1.0-rc.1
git -C "$repo" -c advice.nestedTag=false tag -a --cleanup=verbatim -F "$tmp/notes-ok" v0.1.0 v0.1.0-rc.1
check 1 "a release tag of the candidate tag, not its commit, fails"

new_repo
release
check 1 "a release without a candidate fails"

new_repo
candidate v0.1.0-rc.1
commit fix.go two 123
release
check 1 "a release on a commit after the candidate fails"

new_repo
candidate v0.1.0-rc.1
commit fix.go two 123
candidate v0.1.0-rc.2
release v0.1.0-rc.1^{commit}
check 1 "a release on an earlier candidate's commit fails"

new_repo
candidate v0.1.0-rc.2
commit fix.go two 123
candidate v0.1.0-rc.10
release
check 0 "the latest candidate by version, rc.10 after rc.2, is the one compared"

new_repo 999
candidate v0.1.0-rc.1
release
check 1 "a release commit whose Bench line differs fails"

new_repo
git -C "$repo" switch -q -c side
commit fix.go two 123
candidate v0.1.0-rc.1
release
git -C "$repo" switch -q main
check 1 "a release commit that is not on main fails"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
