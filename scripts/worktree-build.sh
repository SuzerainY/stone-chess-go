# Sourced by the match scripts: builds a commit in a temporary git worktree for x86-64-v3, with a fresh PGO profile or a kept one on request, records a commit's profile, reads its bench, hashes files and makes paths absolute.

wb_profile_seconds=${PGO_SECONDS:-20}
wb_profile_length="$wb_profile_seconds s of bench runs"

build_ref() {
    open_tree "$1" "$4" || return 1
    { [ -z "${5-}" ] || record_profile "$4" "$5"; } && build_tree "$4" "$2" "$3" "${5-}"
    close_tree "$4" "$?"
}

build_ref_with_profile() {
    open_tree "$1" "$4" || return 1
    build_tree "$4" "$2" "$3" "$5"
    close_tree "$4" "$?"
}

profile_ref() {
    open_tree "$1" "$2" || return 1
    record_profile "$2" "$3"
    close_tree "$2" "$?"
}

open_tree() {
    git worktree remove --force "$2" > /dev/null 2>&1
    git worktree add --detach "$2" "$1" > /dev/null 2>&1
}

close_tree() {
    git worktree remove --force "$1"
    return "$2"
}

build_tree() {
    (cd "$1" && GOEXPERIMENT=simd GOAMD64=v3 go build -trimpath ${4:+"-pgo=$4"} -o "$3" "$2")
}

record_profile() {
    case $wb_profile_seconds in
        '' | 0 | *[!0-9]*)
            echo "build: PGO_SECONDS is \"$wb_profile_seconds\"; it must be a positive whole number of seconds" >&2
            return 1
            ;;
    esac
    wb_bench_test="$(absolute_dir "$(dirname -- "$2")")/bench.test$(go env GOEXE)"
    (cd "$1" && GOEXPERIMENT=simd GOAMD64=v3 go test -c -trimpath -o "$wb_bench_test" ./internal/bench) || return 1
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
        -test.benchtime "${wb_profile_seconds}s" -test.cpuprofile "$2" > /dev/null)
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
