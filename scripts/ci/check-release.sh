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
version=${tag#v}

fail() {
    echo "::error::$tag: $1"
    exit 1
}

bench_of() {
    git log -1 --format=%B "$1" | tr -d '\r' | sed -n -E 's/^Bench: *([0-9]+) *$/\1/p' | tail -n 1
}

tagged_type() {
    git cat-file tag "refs/tags/$1" | sed -n 's/^type //p' | head -n 1
}

printf '%s\n' "$tag" | grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+' || fail "not a release tag of the form vX.Y.Z"
candidate=$(git tag -l --sort=-v:refname "$tag-rc.*" | head -n 1)
[ -n "$candidate" ] || fail "has no release candidate $tag-rc.N"
usage="git tag -a --cleanup=verbatim -F <notes-file> $tag '$candidate^{commit}'"
[ "$(git cat-file -t "refs/tags/$tag" 2>/dev/null)" = tag ] || fail "not an annotated tag. Tag with: $usage"
[ "$(tagged_type "$tag")" = commit ] || fail "tags a $(tagged_type "$tag"), not a commit. Tag with: $usage"
release=$(git rev-parse "$tag^{commit}") || fail "names no commit"
git merge-base --is-ancestor "$release" "$main" || fail "its commit is not on $main"
[ "$release" = "$(git rev-parse "$candidate^{commit}")" ] || fail "does not point to the same commit as $candidate"
[ "$(bench_of "$release")" = "$nodes" ] || fail "the release commit's Bench line is not the built bench, $nodes"

message=$(git for-each-ref --format='%(contents)' "refs/tags/$tag" | tr -d '\r')
case $(printf '%s\n' "$message" | head -n 1) in
    "## [$version]"*) ;;
    *) fail "the tag message does not start with '## [$version]'. Tag with --cleanup=verbatim, or git strips its ## lines" ;;
esac
printf '%s\n' "$message" | grep -qx '### Strength' || fail "the tag message has no '### Strength' heading"

printf '%s\n' "$message" > "$notes" || exit 2
echo "$tag: annotated, on $main, on $candidate's commit, bench $nodes, notes from the tag message."
