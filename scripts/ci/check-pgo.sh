#!/bin/sh
# Checks that every given binary was built with a PGO profile (CONTRIBUTING.md section 7). Usage: check-pgo.sh <binary>...

[ $# -gt 0 ] || {
    echo "usage: check-pgo.sh <binary>..." >&2
    exit 2
}

status=0
for exe in "$@"; do
    profile=$(go version -m "$exe" 2> /dev/null | awk '$1 == "build" && index($2, "-pgo=") == 1 { print substr($2, 6) }')
    if [ -n "$profile" ]; then
        echo "$exe: PGO $profile"
    else
        echo "::error::$exe: built without a PGO profile, or not a Go binary"
        status=1
    fi
done
exit $status
