#!/bin/sh
# Checks a pushed release tag before CI publishes it (CONTRIBUTING.md section 7) and writes its notes. Usage: check-release.sh <tag> <main-ref> <bench-nodes> <notes-file>

if [ $# -ne 4 ] || [ -z "$3" ]; then
    echo "usage: check-release.sh <tag> <main-ref> <bench-nodes> <notes-file>" >&2
    exit 2
fi
tag=$1
main=$2
nodes=$3
notes=$4

fail() {
    echo "::error::$tag: $1"
    exit 1
}

bench_of() {
    git log -1 --format=%B "$1" | tr -d '\r' | sed -n -E 's/^Bench: *([0-9]+) *$/\1/p' | tail -n 1
}

changelog_section() {
    git show "$1:CHANGELOG.md" 2>/dev/null | tr -d '\r' | awk -v head="## [$2]" '
        /^\[[^]]+\]: / { inside = 0 }
        index($0, "## [") == 1 { inside = index($0, head) == 1 }
        inside
    '
}

printf '%s\n' "$tag" | grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+' || fail "not a release tag of the form vX.Y.Z"
[ "$(git cat-file -t "refs/tags/$tag" 2>/dev/null)" = tag ] ||
    fail "not an annotated tag. Tag with: git tag -a --cleanup=verbatim -F <changelog-section> $tag"
release=$(git rev-parse "$tag^{commit}") || fail "names no commit"
git merge-base --is-ancestor "$release" "$main" || fail "its commit is not on $main"

candidate=$(git tag -l --sort=-v:refname "$tag-rc.*" | head -n 1)
[ -n "$candidate" ] || fail "has no release candidate $tag-rc.N"
git merge-base --is-ancestor "$candidate" "$release" || fail "$candidate is not an ancestor of the release commit"
changed=$(git diff --name-only "$candidate" "$release" | tr '\n' ' ')
[ "$changed" = "CHANGELOG.md " ] || fail "the only change since $candidate must be CHANGELOG.md; found: ${changed:-nothing}"

[ "$(bench_of "$release")" = "$nodes" ] || fail "the release commit's Bench line is not the built bench, $nodes"
[ "$(bench_of "$candidate")" = "$nodes" ] || fail "$candidate's Bench line is not the built bench, $nodes"

section=$(changelog_section "$release" "${tag#v}")
[ -n "$section" ] || fail "CHANGELOG.md has no section '## [${tag#v}]'"
message=$(git for-each-ref --format='%(contents)' "refs/tags/$tag" | tr -d '\r')
[ "$message" = "$section" ] ||
    fail "the tag message is not the CHANGELOG.md section. Tag with --cleanup=verbatim, or git strips its ## lines"

printf '%s\n' "$section" > "$notes" || exit 2
echo "$tag: annotated, on $main, only CHANGELOG.md changed since $candidate, bench $nodes, notes from CHANGELOG.md."
