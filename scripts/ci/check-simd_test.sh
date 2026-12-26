#!/bin/sh
# Runs check-simd.sh against a fake go that reports scripted build settings. Usage: check-simd_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-simd.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

mkdir -p "$tmp/bin"
cat > "$tmp/bin/go" <<'FAKE'
#!/bin/sh
[ "$1 $2" = "version -m" ] || exit 2
[ -f "$3" ] || exit 1
echo "$3: go1.27.4"
cat "$3"
FAKE
chmod +x "$tmp/bin/go"
PATH="$tmp/bin:$PATH"

printf '\tbuild\t-pgo=default.pgo\n\tbuild\tGOAMD64=v3\n\tbuild\tGOEXPERIMENT=simd\n' > "$tmp/with-simd"
printf '\tbuild\t-pgo=default.pgo\n\tbuild\tGOAMD64=v3\n' > "$tmp/without-simd"
printf '\tbuild\tGOEXPERIMENT=nosimd\n' > "$tmp/other-experiment"
printf '\tbuild\tvcs.revision=GOEXPERIMENT=simd\n' > "$tmp/simd-in-another-setting"

expect() {
    want="$1"
    name="$2"
    shift 2
    sh "$script" "$@" > "$tmp/out" 2>&1
    got=$?
    if [ "$got" -eq "$want" ]; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want"
        sed 's/^/     /' "$tmp/out"
        failures=$((failures + 1))
    fi
}

contains() {
    if grep -qF -- "$2" "$tmp/out"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no line containing '$2'"
        failures=$((failures + 1))
    fi
}

expect 2 "no arguments prints usage"
expect 0 "a binary built with the experiment passes" "$tmp/with-simd"
contains "the experiment is named" "$tmp/with-simd: GOEXPERIMENT=simd"
expect 1 "a binary built without it fails" "$tmp/without-simd"
expect 1 "another experiment does not count" "$tmp/other-experiment"
expect 1 "the setting inside another one does not count" "$tmp/simd-in-another-setting"
expect 1 "a missing file fails" "$tmp/missing"
expect 1 "one binary without it fails the set" "$tmp/with-simd" "$tmp/without-simd"
contains "the failing binary is named" "::error::$tmp/without-simd"

[ "$failures" -eq 0 ] && echo "check-simd: all tests passed"
[ "$failures" -eq 0 ]
