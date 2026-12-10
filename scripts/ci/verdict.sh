#!/bin/sh
# Decides the required ci check from the lane and each job's result, read as job=result lines (CONTRIBUTING.md section 9). Usage: verdict.sh <lane> < results

lane="$1"
failures=0
changes_passed=0

refuse() {
    echo "::error::$1"
    failures=$((failures + 1))
}

case "$lane" in
    docs | full) ;;
    *) refuse "The changes job chose no lane ('$lane'), so nothing can pass." ;;
esac

while IFS='=' read -r job result || [ -n "$job" ]; do
    echo "$job: $result"
    case "$job=$result" in
        changes=success) changes_passed=1 ;;
        *=success) ;;
        *=skipped) [ "$lane" = docs ] || refuse "$job was skipped in the $lane lane." ;;
        *) refuse "$job ended $result." ;;
    esac
done

[ "$changes_passed" -eq 1 ] || refuse "No successful changes job was reported."

if [ "$failures" -ne 0 ]; then
    exit 1
fi
echo "Every job passed in the $lane lane."
