#!/bin/sh
# Runs check-pgo.sh against a fake go that reports scripted build settings. Usage: check-pgo_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/check-pgo.sh"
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

printf '\tbuild\t-pgo=default.pgo\n\tbuild\t-trimpath=true\n\tbuild\tGOAMD64=v3\n' > "$tmp/with-pgo"
printf '\tbuild\t-trimpath=true\n\tbuild\tGOAMD64=v3\n' > "$tmp/without-pgo"
printf '\tbuild\tGOAMD64=v3\n\tbuild\tvcs.revision=-pgo=x\n' > "$tmp/pgo-in-another-setting"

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
expect 0 "a binary built with a profile passes" "$tmp/with-pgo"
contains "the profile is named" "$tmp/with-pgo: PGO default.pgo"
expect 1 "a binary built without a profile fails" "$tmp/without-pgo"
expect 1 "-pgo= inside another setting does not count" "$tmp/pgo-in-another-setting"
expect 1 "a missing file fails" "$tmp/missing"
expect 1 "one binary without a profile fails the set" "$tmp/with-pgo" "$tmp/without-pgo"
contains "the failing binary is named" "::error::$tmp/without-pgo"

[ "$failures" -eq 0 ] && echo "check-pgo: all tests passed"
[ "$failures" -eq 0 ]
