# Sourced by the match scripts: builds a commit in a temporary git worktree for x86-64-v3, reads its bench, and makes paths absolute.

build_ref() {
    wb_tree=$4
    git worktree remove --force "$wb_tree" > /dev/null 2>&1
    git worktree add --detach "$wb_tree" "$1" > /dev/null 2>&1 || return 1
    (cd "$wb_tree" && GOAMD64=v3 go build -trimpath -o "$3" "$2")
    wb_built=$?
    git worktree remove --force "$wb_tree"
    return "$wb_built"
}

bench_nodes() {
    "$1" bench | awk '/ nodes / { print $1 }'
}

absolute() {
    wb_dir=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd) && echo "$wb_dir/$(basename -- "$1")"
}

absolute_dir() {
    (CDPATH= cd -- "$1" && pwd)
}
