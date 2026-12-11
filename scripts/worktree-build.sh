# Sourced by the match scripts: builds a commit in a temporary git worktree for x86-64-v3, with a fresh PGO profile on request, reads its bench, hashes files and makes paths absolute.

wb_profile_runs=${PGO_RUNS:-20}

build_ref() {
    wb_tree=$4
    git worktree remove --force "$wb_tree" > /dev/null 2>&1
    git worktree add --detach "$wb_tree" "$1" > /dev/null 2>&1 || return 1
    if [ -z "${5-}" ]; then
        (cd "$wb_tree" && GOAMD64=v3 go build -trimpath -o "$3" "$2")
    else
        record_profile "$wb_tree" "$5" && (cd "$wb_tree" && GOAMD64=v3 go build -trimpath -pgo="$5" -o "$3" "$2")
    fi
    wb_built=$?
    git worktree remove --force "$wb_tree"
    return "$wb_built"
}

record_profile() {
    case $wb_profile_runs in
        '' | 0 | *[!0-9]*)
            echo "build: PGO_RUNS is \"$wb_profile_runs\"; it must be a positive number of bench runs" >&2
            return 1
            ;;
    esac
    wb_bench_test="$(absolute_dir "$(dirname -- "$2")")/bench.test$(go env GOEXE)"
    (cd "$1" && GOAMD64=v3 go test -c -trimpath -o "$wb_bench_test" ./internal/bench) || return 1
    profile_bench "$1" "$2"
    wb_profiled=$?
    rm -f "$wb_bench_test"
    return "$wb_profiled"
}

profile_bench() {
    (cd "$1/internal/bench" && "$wb_bench_test" -test.list '^BenchmarkRun$') | tr -d '\r' | grep -qx BenchmarkRun || {
        echo "build: $(git -C "$1" rev-parse --short=12 HEAD) has no BenchmarkRun in internal/bench to profile" >&2
        return 1
    }
    wait_until_idle || return 1
    (cd "$1/internal/bench" && "$wb_bench_test" -test.run '^$' -test.bench '^BenchmarkRun$' \
        -test.benchtime "${wb_profile_runs}x" -test.cpuprofile "$2" > /dev/null)
}

bench_nodes() {
    "$1" bench | awk '/ nodes / { print $1 }'
}

sha256_of() {
    if command -v sha256sum > /dev/null; then
        sha256sum "$1"
    else
        shasum -a 256 "$1"
    fi | cut -d ' ' -f 1
}

absolute() {
    wb_dir=$(CDPATH= cd -- "$(dirname -- "$1")" && pwd) && echo "$wb_dir/$(basename -- "$1")"
}

absolute_dir() {
    (CDPATH= cd -- "$1" && pwd)
}
