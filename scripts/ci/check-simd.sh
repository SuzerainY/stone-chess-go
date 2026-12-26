#!/bin/sh
# Checks that every given binary was built with GOEXPERIMENT=simd, so it runs the AVX2 kernels (CONTRIBUTING.md section 7). Usage: check-simd.sh <binary>...

[ $# -gt 0 ] || {
    echo "usage: check-simd.sh <binary>..." >&2
    exit 2
}

status=0
for exe in "$@"; do
    if go version -m "$exe" 2> /dev/null | awk '$1 == "build" && $2 == "GOEXPERIMENT=simd" { found = 1 } END { exit !found }'; then
        echo "$exe: GOEXPERIMENT=simd"
    else
        echo "::error::$exe: built without GOEXPERIMENT=simd, or not a Go binary"
        status=1
    fi
done
exit $status
