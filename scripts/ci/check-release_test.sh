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

printf '## [0.1.0] - 2026-12-08\n\n### Added\n- First release\n' > "$tmp/section"
printf '# Changelog\n\n' > "$tmp/changelog"
cat "$tmp/section" >> "$tmp/changelog"
printf '\n## [0.0.9] - 2026-12-01\n\n### Added\n- Older\n' >> "$tmp/changelog"
printf '# Changelog\n\n' > "$tmp/changelog-refs"
cat "$tmp/section" >> "$tmp/changelog-refs"
printf '\n[0.1.0]: https://example.com/v0.1.0\n[0.0.9]: https://example.com/v0.0.9\n' >> "$tmp/changelog-refs"
cp "$tmp/section" "$tmp/section-refs"
printf '\n[0.1.0]: https://example.com/v0.1.0\n' >> "$tmp/section-refs"

commit() {
    printf '%s\n' "$2" > "$repo/$1"
    git -C "$repo" add "$1" && git -C "$repo" commit -q -m "change $1" -m "Bench: $3"
}

candidate() {
    git -C "$repo" tag -a -m "candidate" "$1"
}

changelog() {
    cp "${2:-$tmp/changelog}" "$repo/CHANGELOG.md"
    git -C "$repo" add CHANGELOG.md && git -C "$repo" commit -q -m "docs: changelog" -m "Bench: ${1:-123}"
}

release() {
    git -C "$repo" tag -a --cleanup=verbatim -F "$tmp/section" v0.1.0
}

new_repo() {
    rm -rf "$repo"
    git init -q -b main "$repo"
    commit engine.go one 123
}

standard() {
    new_repo
    candidate v0.1.0-rc.1
    changelog
    release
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

standard
expect 2 "no arguments prints usage"
expect 2 "an empty bench prints usage" v0.1.0 main "" "$tmp/notes"
check 0 "a release that follows every rule passes"
if cmp -s "$tmp/notes" "$tmp/section"; then
    echo "ok   the notes are the changelog section"
else
    echo "FAIL the notes are not the changelog section"
    failures=$((failures + 1))
fi
expect 1 "a candidate tag is not a release tag" v0.1.0-rc.1 main 123 "$tmp/notes"
expect 1 "a bench that differs from the Bench lines fails" v0.1.0 main 124 "$tmp/notes"

new_repo
candidate v0.1.0-rc.1
changelog
git -C "$repo" tag v0.1.0
check 1 "a lightweight tag fails"

new_repo
candidate v0.1.0-rc.1
changelog
git -C "$repo" tag -a -F "$tmp/section" v0.1.0
check 1 "a tag message stripped of its ## lines fails"

new_repo
candidate v0.1.0-rc.1
changelog
git -C "$repo" tag -a -m "release" v0.1.0
check 1 "a tag message that is not the changelog section fails"

new_repo
changelog
release
check 1 "a release without a candidate fails"

new_repo
candidate v0.1.0-rc.1
release
check 1 "a release on the candidate itself, with no changelog, fails"

new_repo
candidate v0.1.0-rc.1
commit fix.go two 123
changelog
release
check 1 "a code change after the candidate fails"

new_repo
candidate v0.1.0-rc.2
commit fix.go two 123
candidate v0.1.0-rc.10
changelog
release
check 0 "the latest candidate by version, rc.10 after rc.2, is the one compared"

new_repo
candidate v0.1.0-rc.1
changelog 999
release
check 1 "a release commit whose Bench line differs fails"

rm -rf "$repo"
git init -q -b main "$repo"
commit engine.go one 999
candidate v0.1.0-rc.1
changelog 123
release
check 1 "a candidate whose Bench line differs fails"

new_repo
candidate v0.1.0-rc.1
git -C "$repo" switch -q -c side
changelog
release
git -C "$repo" switch -q main
check 1 "a release commit that is not on main fails"

new_repo
candidate v0.1.0-rc.1
printf '# Changelog\n\n## [0.0.9] - 2026-12-01\n' > "$repo/CHANGELOG.md"
git -C "$repo" add CHANGELOG.md && git -C "$repo" commit -q -m "docs: changelog" -m "Bench: 123"
release
check 1 "a changelog without the release's section fails"

new_repo
candidate v0.1.0-rc.1
changelog 123 "$tmp/changelog-refs"
release
check 0 "a last section followed by link references passes"
if cmp -s "$tmp/notes" "$tmp/section"; then
    echo "ok   the notes leave out the link references"
else
    echo "FAIL the notes are not the section without its link references"
    failures=$((failures + 1))
fi

new_repo
candidate v0.1.0-rc.1
changelog 123 "$tmp/changelog-refs"
git -C "$repo" tag -a --cleanup=verbatim -F "$tmp/section-refs" v0.1.0
check 1 "a tag message that includes the link references fails"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
