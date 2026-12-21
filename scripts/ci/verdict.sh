#!/bin/sh
# Decides the required ci check from the lane, the event and each job's result, read as job=result lines (CONTRIBUTING.md section 9). Usage: verdict.sh <lane> <event> < results

lane="$1"
event="$2"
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

case "$event" in
    pull_request) left_out=race ;;
    push | schedule | workflow_dispatch) left_out=race-pr ;;
    *) refuse "No known event ('$event'), so no job may be skipped." ;;
esac

while IFS='=' read -r job result || [ -n "$job" ]; do
    echo "$job: $result"
    case "$job=$result" in
        changes=success) changes_passed=1 ;;
        *=success) ;;
        *=skipped) [ "$lane" = docs ] || [ "$job" = "${left_out-}" ] || refuse "$job was skipped in the $lane lane on $event." ;;
        *) refuse "$job ended $result." ;;
    esac
done

[ "$changes_passed" -eq 1 ] || refuse "No successful changes job was reported."

if [ "$failures" -ne 0 ]; then
    exit 1
fi
echo "Every job passed in the $lane lane."
