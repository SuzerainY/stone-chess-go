#!/bin/sh
# Lists the changes merged with an LTC-exempt line since the LTC batch checkpoint that CONTRIBUTING.md names, and says when the batch guard is due (section 4). Usage: ltc-batch.sh [<ref>]

scripts="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
. "$scripts/sprt-settings.sh"

refuse() {
    echo "ltc-batch: $1" >&2
    exit 2
}

[ $# -le 1 ] || { echo "usage: ltc-batch.sh [<ref>]" >&2; exit 2; }
ref=${1:-HEAD}
git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
git rev-parse --verify --quiet "$ref^{commit}" > /dev/null || refuse "$ref names no commit"
checkpoint=$(MSYS_NO_PATHCONV=1 git show "$ref:CONTRIBUTING.md" 2> /dev/null | tr -d '\r' |
    sed -n -E 's/^- \*\*LTC batch checkpoint:\*\* `([0-9a-f]{7,40})`.*$/\1/p')
[ "$(echo "$checkpoint" | grep -c .)" -eq 1 ] ||
    refuse "CONTRIBUTING.md at $ref must name one checkpoint, in a line that starts: - **LTC batch checkpoint:** \`<commit>\`"
git rev-parse --verify --quiet "$checkpoint^{commit}" > /dev/null || refuse "the checkpoint $checkpoint names no commit"
git merge-base --is-ancestor "$checkpoint" "$ref" || refuse "the checkpoint $checkpoint is not an ancestor of $ref"

git log --first-parent --reverse --format='%x1e%h %s%n%B' "$checkpoint..$ref" | tr -d '\r' |
    awk -v RS='\036' -v size="$sprt_ltc_batch_size" -v checkpoint="$checkpoint" '
        {
            n = split($0, line, "\n")
            for (i = 2; i <= n; i++)
                if (line[i] ~ /^LTC-exempt: /) {
                    count++
                    print line[1] " (" substr(line[i], 13) ")"
                    break
                }
        }
        END {
            printf "%d of %d exempt changes since the checkpoint %s: ", count, size, checkpoint
            if (count < size) {
                print "the batch guard is not due yet."
                exit
            }
            print "the batch guard is due. With the bot stopped, from a worktree at this commit, run:"
            print "sh scripts/sprt.sh ltc nonreg <fastchess> <book.pgn> " checkpoint " <out-dir>"
        }'
