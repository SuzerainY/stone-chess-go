#!/bin/sh
# Checks a pushed position-types-vX.Y.Z tag before CI publishes the program, and writes its notes. Usage: check-position-types-release.sh <tag> <main-ref> <list-version> <notes-file>

if [ $# -ne 4 ] || [ -z "$3" ]; then
    echo "usage: check-position-types-release.sh <tag> <main-ref> <list-version> <notes-file>" >&2
    exit 2
fi
tag=$1
main=$2
version=$3
notes=$4
prefix=position-types-v

fail() {
    echo "::error::$tag: $1"
    exit 1
}

printf '%s\n' "$tag" | grep -Eqx "$prefix[0-9]+\.[0-9]+\.[0-9]+" || fail "not a tag of the form ${prefix}X.Y.Z"
usage="git tag -a -m '<notes>' $tag <commit on $main>"
[ "$(git cat-file -t "refs/tags/$tag" 2>/dev/null)" = tag ] || fail "not an annotated tag. Tag with: $usage"
[ "$(git cat-file tag "refs/tags/$tag" | sed -n 's/^type //p' | head -n 1)" = commit ] || fail "does not tag a commit. Tag with: $usage"
release=$(git rev-parse "$tag^{commit}") || fail "names no commit"
git merge-base --is-ancestor "$release" "$main" || fail "its commit is not on $main"
[ "${tag#"$prefix"}" = "$version" ] || fail "the program's list is version $version, not ${tag#"$prefix"}"

git for-each-ref --format='%(contents)' "refs/tags/$tag" | tr -d '\r' > "$notes" || exit 2
echo "$tag: annotated, on $main, list version $version, notes from the tag message."
