#!/bin/sh
# Runs ltc-batch.sh in throwaway repositories and in this one, and checks the batch it lists and when it calls the guard due. Usage: ltc-batch_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/ltc-batch.sh"
. "$(dirname "$script")/sprt-settings.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

run() {
    want="$1"
    name="$2"
    pattern="$3"
    dir="$4"
    shift 4
    (cd "$dir" && sh "$script" "$@") > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/output"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

holds() {
    if eval "$2"; then
        echo "ok   $1"
    else
        echo "FAIL $1"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

commit() {
    printf "$2" > "$tmp/message"
    git -C "$1" commit -q --allow-empty --cleanup=verbatim -F "$tmp/message"
}

name_checkpoint() {
    printf '# Contributing\n\n- **LTC batch checkpoint:** `%s`, the last checked main.\n' "$2" > "$1/CONTRIBUTING.md"
    git -C "$1" add CONTRIBUTING.md
    commit "$1" 'docs: move the LTC batch checkpoint\n'
}

exempt() {
    commit "$1" "feat(search): add $2\n\nBody.\n\nSTC: result\nLTC-exempt: standard $2\nBase bench: 1\nBench: 2\n"
}

repo="$tmp/repo"
git init -q -b main "$repo"
exempt "$repo" "before the checkpoint"
commit "$repo" 'feat: start\n'
start=$(git -C "$repo" rev-parse --short=12 HEAD)
name_checkpoint "$repo" "$start"
run 0 "no exempt change since the checkpoint is not due" "^0 of $sprt_ltc_batch_size exempt changes since the checkpoint $start: the batch guard is not due yet.$" "$repo"
holds "a change before the checkpoint is not listed" '! grep -q "before the checkpoint" "$tmp/output"'

exempt "$repo" "late move reductions"
commit "$repo" 'feat(eval): add a term\n\nThe LTC-exempt: line is not needed here.\n\nBench: 3\n'
printf 'feat(search): add reverse futility pruning\r\n\r\nSTC: result\r\nLTC-exempt: standard reverse futility pruning\r\nBench: 4\r\n' > "$tmp/message"
git -C "$repo" commit -q --allow-empty --cleanup=verbatim -F "$tmp/message"
third=$(git -C "$repo" rev-parse HEAD)
exempt "$repo" "a check extension"
run 0 "three exempt changes are not due" "^3 of $sprt_ltc_batch_size exempt changes since the checkpoint $start: the batch guard is not due yet.$" "$repo"
holds "the exempt changes are listed oldest first, with their features" '[ "$(sed -n 1,3p "$tmp/output" | sed "s/^[0-9a-f]* //")" = "feat(search): add late move reductions (standard late move reductions)
feat(search): add reverse futility pruning (standard reverse futility pruning)
feat(search): add a check extension (standard a check extension)" ]'
holds "a change without the line at the start of a line is not listed" '! grep -q "add a term" "$tmp/output"'
run 0 "a ref limits the batch" "^2 of $sprt_ltc_batch_size exempt changes" "$repo" "$third"

exempt "$repo" "late move pruning"
commit "$repo" "fix(search): stop on a mate later\n\nSTC: result\n$sprt_decided_exemption\nBase bench: 2\nBench: 2\n"
due=$(git -C "$repo" rev-parse --short=12 HEAD)
run 0 "the fifth exempt change makes the batch guard due" "^5 of $sprt_ltc_batch_size exempt changes since the checkpoint $start: the batch guard is due" "$repo"
holds "a change decided at the root counts towards the batch" \
    'grep -q "fix(search): stop on a mate later (decided at the root)$" "$tmp/output"'
holds "a due batch prints the guard against the checkpoint" \
    'grep -Fxq "sh scripts/sprt.sh ltc nonreg <fastchess> <book.pgn> $start <out-dir>" "$tmp/output"'

name_checkpoint "$repo" "$due"
run 0 "moving the checkpoint starts a new batch" "^0 of $sprt_ltc_batch_size exempt changes since the checkpoint $due:" "$repo"

none="$tmp/none"
git init -q -b main "$none"
commit "$none" 'feat: start\n'
run 2 "a CONTRIBUTING.md without a checkpoint is refused" "must name one checkpoint" "$none"
name_checkpoint "$none" 0123456789ab
run 2 "a checkpoint that names no commit is refused" "the checkpoint 0123456789ab names no commit" "$none"
printf -- '- **LTC batch checkpoint:** `%s`\n- **LTC batch checkpoint:** `%s`\n' "$start" "$due" > "$none/CONTRIBUTING.md"
git -C "$none" add CONTRIBUTING.md
commit "$none" 'docs: two checkpoints\n'
run 2 "two checkpoints are refused" "must name one checkpoint" "$none"

side="$tmp/side"
git init -q -b main "$side"
commit "$side" 'feat: start\n'
git -C "$side" checkout -q -b other
commit "$side" 'feat: elsewhere\n'
elsewhere=$(git -C "$side" rev-parse --short=12 HEAD)
git -C "$side" checkout -q main
name_checkpoint "$side" "$elsewhere"
run 2 "a checkpoint that is not an ancestor is refused" "is not an ancestor of HEAD" "$side"
run 2 "an unknown ref is refused" "nosuchref names no commit" "$side" nosuchref
run 2 "two arguments print usage" "usage" "$side" HEAD HEAD

run 0 "this repository's CONTRIBUTING.md names a checkpoint on its history" "exempt changes since the checkpoint" \
    "$(dirname "$script")"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
