#!/bin/sh
# Runs gauntlet.sh in a throwaway repository against a fake go, gauntlet tool, fastchess and ps, and checks its blocks, arguments, identity and refusals. Usage: gauntlet_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/gauntlet.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
run_dir="$tmp/run"
FAKE_LOG="$tmp/log"
FAKE_TOOL="$tmp/fake-gauntlet"
FAKE_PS="$tmp/ps-list"
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG FAKE_TOOL FAKE_PS GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL \
    GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

mkdir -p "$tmp/bin"
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
printf '%s\n' "go $* GOAMD64=$GOAMD64" >> "$FAKE_LOG"
case $1 in
    env) echo "" ;;
    build)
        while [ $# -gt 1 ]; do
            [ "$1" = -o ] && out=$2
            shift
        done
        case $1 in
            ./cmd/stone) printf '#!/bin/sh\necho "%s nodes 1000 nps"\n' "$(cat bench-nodes)" > "$out" ;;
            ./cmd/gauntlet) cp "$FAKE_TOOL" "$out" ;;
        esac
        chmod +x "$out"
        exit "${FAKE_BUILD_STATUS:-0}"
        ;;
esac
EOF

cat > "$FAKE_TOOL" <<'EOF'
#!/bin/sh
printf '%s\n' "tool $1" >> "$FAKE_LOG"
state() {
    if [ ! -f "$1/identity.txt" ]; then
        echo missing
    elif [ -f "$1/stone-fault" ]; then
        echo stone-fault
    elif grep -q '"reason":"completed"' "$1/events.ndjson" 2> /dev/null; then
        echo valid
    else
        echo invalid
    fi
}
case $1 in
    prepare)
        [ "${FAKE_PREPARE_STATUS:-0}" -eq 0 ] || exit "$FAKE_PREPARE_STATUS"
        mkdir -p "$4"
        printf -- '-engine\ncmd=%s\nname=Stone\n' "$3" > "$4/stone.args"
        printf -- '-engine\ncmd=/engines/alpha.exe\nname=Alpha\noption.Hash=128\n' > "$4/anchor-alpha.args"
        printf -- '-engine\ncmd=/engines/Beta.exe\nname=Beta One\noption.Hash=128\noption.Threads=1\n' \
            > "$4/anchor-beta-one.args"
        printf 'alpha\nbeta-one\n'
        ;;
    blocks)
        for slug in alpha beta-one; do
            echo "$slug $(state "$3/$slug") reason"
        done
        ;;
    estimate)
        for slug in alpha beta-one; do
            [ "$(state "$3/$slug")" = valid ] || { echo "FAIL block $slug"; echo FAIL; exit 1; }
        done
        printf 'CCRL Blitz estimate: 1850.0\nPASS\n'
        ;;
esac
EOF

cat > "$tmp/fastchess" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" -- >> "$FAKE_LOG"
while [ $# -gt 0 ]; do
    case $1 in
        -events) events=${2#file=} ;;
    esac
    shift
done
printf '{"event":"tournament_finished","reason":"%s"}\n' "${FAKE_ENDING:-completed}" > "$events"
[ -z "$FAKE_BUSY_AFTER" ] || echo "$FAKE_BUSY_AFTER" >> "$FAKE_PS"
if [ -n "$FAKE_STARTED" ]; then
    touch "$FAKE_STARTED"
    sleep 60
fi
echo "Finished match"
exit "${FAKE_STATUS:-0}"
EOF

cat > "$tmp/bin/ps" <<'EOF'
#!/bin/sh
if [ "$1" = -W ]; then
    [ -z "$FAKE_NO_W" ] || exit 1
    echo "      PID    PPID    PGID     WINPID   TTY         UID    STIME COMMAND"
    while IFS= read -r name; do
        printf '     1234       0       0       5678  ?              0 10:00:00 C:\\Program Files\\Some Dir\\%s\n' "$name"
    done < "$FAKE_PS"
    echo "     4194308       0       0          4  ?              0   Dec  6 System"
    echo "     1235       1    1235       5679  pty0        197609 10:00:00 /usr/bin/bash"
elif [ "$*" = "-A -o args=" ]; then
    cat "$FAKE_PS"
else
    exit 1
fi
EOF

chmod +x "$tmp/bin/go" "$tmp/bin/ps" "$FAKE_TOOL" "$tmp/fastchess"
printf '[Event "book"]\n' > "$tmp/book.pgn"
printf 'name\tccrl\n' > "$tmp/engines.tsv"
: > "$FAKE_PS"
PATH="$tmp/bin:$PATH"

git init -q -b main "$repo"
echo 100 > "$repo/bench-nodes"
git -C "$repo" add bench-nodes && git -C "$repo" commit -q -m stone
stone_commit=$(git -C "$repo" rev-parse HEAD)
stone_short=$(git -C "$repo" rev-parse --short=12 HEAD)
echo 200 > "$repo/bench-nodes"
git -C "$repo" commit -q -am tools
tool_short=$(git -C "$repo" rev-parse --short=12 HEAD)

run() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    : > "$FAKE_LOG"
    (cd "$repo" && sh "$script" "$@") > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/output"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

fresh() {
    rm -rf "$run_dir"
    run "$@"
}

holds() {
    if eval "$2"; then
        echo "ok   $1"
    else
        echo "FAIL $1"
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

argument() {
    if grep -Fxq -- "$2" "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no argument \"$2\""
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

option() {
    if awk -v flag="$2" -v value="$3" 'previous == flag && $0 == value { found = 1 } { previous = $0 } END { exit !found }' \
        "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no \"$2 $3\" in the arguments"
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

played() {
    grep -c -- '^-recover$' "$FAKE_LOG"
}

routine() {
    echo "--size routine $tmp/fastchess $tmp/book.pgn $tmp/engines.tsv main~1 $run_dir"
}

run 2 "no arguments print usage" "usage"
run 2 "a missing size prints usage" "usage" "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" main~1 "$run_dir"
run 2 "an unknown size prints usage" "usage" --size long "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" main~1 \
    "$run_dir"
run 2 "a size without a value prints usage" "usage" --size
run 2 "an unknown option prints usage" "usage" --pairs 10 $(routine)
run 2 "an empty --only prints usage" "usage" --only , $(routine)
run 2 "a missing fastchess prints usage" "usage" --size routine "$tmp/absent" "$tmp/book.pgn" "$tmp/engines.tsv" \
    main~1 "$run_dir"
run 2 "a missing book prints usage" "usage" --size routine "$tmp/fastchess" "$tmp/absent.pgn" "$tmp/engines.tsv" \
    main~1 "$run_dir"
run 2 "a missing engine list prints usage" "usage" --size routine "$tmp/fastchess" "$tmp/book.pgn" "$tmp/absent.tsv" \
    main~1 "$run_dir"
run 2 "an unknown Stone commit prints its name" "nosuchref names no commit" --size routine "$tmp/fastchess" \
    "$tmp/book.pgn" "$tmp/engines.tsv" nosuchref "$run_dir"

fresh 0 "a full routine gauntlet plays every block and passes" "^PASS$" $(routine)
holds "Stone is built at the named commit and benched" 'grep -Fxq "stone $stone_short bench 100" "$tmp/output"'
argument "Stone is built for x86-64-v3" "go build -trimpath -o $run_dir/build/stone-$stone_short ./cmd/stone GOAMD64=v3"
argument "the gauntlet tool is built from HEAD" \
    "go build -trimpath -o $run_dir/build/gauntlet-$tool_short ./cmd/gauntlet GOAMD64=v3"
holds "the build worktrees are removed" '[ "$(git -C "$repo" worktree list | wc -l)" -eq 1 ]'
holds "prepare checks the engines before any game" '[ "$(grep -n "^tool prepare$" "$FAKE_LOG" | cut -d: -f1)" -lt \
    "$(grep -n "^-recover$" "$FAKE_LOG" | head -n 1 | cut -d: -f1)" ]'
holds "the estimate runs after the games" '[ "$(tail -n 1 "$FAKE_LOG")" = "tool estimate" ]'
holds "both blocks are played" '[ "$(played)" -eq 2 ]'
holds "Stone's arguments come first, then the anchor's, one argument per line" 'grep -A 8 -Fx -- "-engine" "$FAKE_LOG" |
    head -n 8 | tr "\n" "|" | grep -Fq -- "-engine|cmd=$run_dir/build/stone-$stone_short|name=Stone|-engine|cmd=/engines/alpha.exe|name=Alpha|option.Hash=128|-each|"'
argument "an engine name with a space stays one argument" "name=Beta One"
argument "the anchor's options are passed on" "option.Threads=1"
argument "the time control is 75+0.6" "tc=75+0.6"
option "the concurrency is 7" -concurrency 7
option "each opening is played with both colours" -games 2
option "a routine block is 125 pairs" -rounds 125
option "the opening seed is fixed" -srand 2700
argument "a crashed engine does not end the block" "-recover"
argument "the book is a PGN" "format=pgn"
argument "the book is shuffled by the seed" "order=random"
argument "the book is passed by its absolute path" "file=$tmp/book.pgn"
argument "the events go into the block's directory" "file=$run_dir/alpha/events.ndjson"
argument "every game is saved" "file=$run_dir/beta-one/games.pgn"
argument "the log goes into the block's directory" "file=$run_dir/alpha/fastchess.log"
argument "the log keeps warnings" "level=warn"
holds "identity.txt is the same in every block" 'cmp -s "$run_dir/alpha/identity.txt" "$run_dir/beta-one/identity.txt"'
holds "identity.txt names Stone's commit and bench" 'grep -Fxq "stone $stone_commit" "$run_dir/alpha/identity.txt" &&
    grep -Fxq "bench 100" "$run_dir/alpha/identity.txt"'
holds "identity.txt names the size" 'grep -Fxq "size routine, 125 pairs per anchor" "$run_dir/alpha/identity.txt"'
holds "identity.txt names the conditions" 'grep -Fxq "tc 75+0.6" "$run_dir/alpha/identity.txt" &&
    grep -Fxq "concurrency 7" "$run_dir/alpha/identity.txt" && grep -Fxq "seed 2700" "$run_dir/alpha/identity.txt"'
holds "identity.txt names the files by SHA-256" '[ "$(grep -Ec "^(stone|engines|book|fastchess)-sha256 [0-9a-f]{64}$" \
    "$run_dir/alpha/identity.txt")" -eq 4 ]'
holds "block.txt records the start and end in UTC" '[ "$(grep -Ec \
    "^(start|end) [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$" "$run_dir/alpha/block.txt")" -eq 2 ]'
holds "block.txt records an idle machine" '[ "$(grep -Ec "^idle at (start|end): yes$" "$run_dir/alpha/block.txt")" -eq 2 ]'
holds "block.txt records fastchess's status" 'grep -Fxq "fastchess exit 0" "$run_dir/alpha/block.txt"'
holds "the estimate is saved" 'grep -Fxq PASS "$run_dir/estimate.txt"'

run 0 "a rerun skips valid blocks" "^gauntlet: block alpha is valid; skipped$" $(routine)
holds "a rerun plays no game" '[ "$(played)" -eq 0 ]'

fresh 1 "--only plays the named block and withholds the estimate" "^FAIL block beta-one$" --only alpha $(routine)
holds "--only plays only that block" '[ "$(played)" -eq 1 ] && grep -Fxq "name=Alpha" "$FAKE_LOG"'
run 0 "--only resumes the same run with the other block" "^PASS$" --only beta-one,beta-one $(routine)
holds "a block named twice is played once" '[ "$(played)" -eq 1 ] && grep -Fxq "name=Beta One" "$FAKE_LOG"'
run 2 "--only refuses a name that is no anchor" "--only names gamma, which is not an anchor" --only alpha,gamma $(routine)

run 2 "a changed size is refused" "block alpha was played with a different identity" --size exit "$tmp/fastchess" \
    "$tmp/book.pgn" "$tmp/engines.tsv" main~1 "$run_dir"
holds "a refused run plays no game" '[ "$(played)" -eq 0 ]'
printf '[Event "other"]\n' > "$tmp/other.pgn"
run 2 "a changed book is refused" "different identity" --size routine "$tmp/fastchess" "$tmp/other.pgn" \
    "$tmp/engines.tsv" main~1 "$run_dir"
run 2 "a changed Stone is refused" "different identity" --size routine "$tmp/fastchess" "$tmp/book.pgn" \
    "$tmp/engines.tsv" main "$run_dir"

printf '{"event":"tournament_finished","reason":"interrupted"}\n' > "$run_dir/beta-one/events.ndjson"
run 0 "an invalid block is replayed" "^gauntlet: playing block beta-one, 125 pairs at 75\+0.6$" $(routine)
holds "only the invalid block is replayed" '[ "$(played)" -eq 1 ] && grep -Fxq "name=Beta One" "$FAKE_LOG"'
holds "the replaced block is kept" 'grep -q interrupted "$run_dir"/replaced/beta-one-*/events.ndjson'

touch "$run_dir/alpha/stone-fault"
run 2 "a Stone fault refuses the run" "Stone faulted in block\(s\) alpha: fix Stone and start a new run directory" \
    $(routine)
holds "a Stone fault plays no game" '[ "$(played)" -eq 0 ]'
holds "a Stone fault prints the estimate's report" 'grep -q "^FAIL block alpha$" "$tmp/output"'

fresh 0 "an exit gauntlet passes" "^PASS$" --size exit "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" main~1 \
    "$run_dir"
option "an exit block is 200 pairs" -rounds 200
holds "identity.txt names the exit size" 'grep -Fxq "size exit, 200 pairs per anchor" "$run_dir/alpha/identity.txt"'

echo stockfish.exe > "$FAKE_PS"
fresh 1 "a busy machine starts no block" "the machine is not idle \(stockfish.exe\); block alpha and the rest" $(routine)
holds "a busy machine plays no game" '[ "$(played)" -eq 0 ]'
holds "a busy machine still gets the estimate" 'grep -q "^FAIL$" "$tmp/output"'
printf 'python3\ngo\n' > "$FAKE_PS"
FAKE_NO_W=1 fresh 1 "plain process names are checked too" "the machine is not idle \(go python3\)" $(routine)
printf '/usr/bin/python3 /home/bot/lichess-bot.py\n/usr/lib/go/pkg/tool/linux_amd64/compile -o a.a\n' > "$FAKE_PS"
FAKE_NO_W=1 fresh 1 "plain commands are named by their program, not their arguments" \
    "the machine is not idle \(compile python3\)" $(routine)
printf 'compile.exe\nlink.exe\n' > "$FAKE_PS"
fresh 1 "a Go build counts as busy" "the machine is not idle \(compile.exe link.exe\)" $(routine)
echo alpha.exe > "$FAKE_PS"
fresh 1 "an anchor's binary counts as busy" "the machine is not idle \(alpha.exe\); block alpha and the rest" $(routine)
echo BETA.EXE > "$FAKE_PS"
fresh 1 "an anchor's binary counts as busy in any case" "the machine is not idle \(BETA.EXE\)" $(routine)
echo "stone-$stone_short" > "$FAKE_PS"
fresh 1 "the gauntlet's own Stone left running counts as busy" "the machine is not idle \(stone-$stone_short\)" \
    $(routine)
printf 'gopls.exe\nCode.exe\nalphabet.exe\nlinker.exe\n' > "$FAKE_PS"
fresh 0 "other programs do not count as busy" "^PASS$" $(routine)
: > "$FAKE_PS"
FAKE_BUSY_AFTER=python.exe fresh 1 "a process that starts during a block stops the next" \
    "the machine is not idle \(python.exe\); block beta-one and the rest" $(routine)
holds "block.txt records the busy process at the end" \
    'grep -Fxq "idle at start: yes" "$run_dir/alpha/block.txt" &&
    grep -Fxq "idle at end: no: python.exe" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"
FAKE_BUSY_AFTER=alpha.exe fresh 1 "an anchor left running after its block stops the next" \
    "the machine is not idle \(alpha.exe\); block beta-one and the rest" $(routine)
holds "block.txt records the anchor left running" 'grep -Fxq "idle at end: no: alpha.exe" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"

FAKE_PREPARE_STATUS=1 fresh 2 "a failed prepare is refused" "gauntlet prepare failed; no game was played" $(routine)
FAKE_BUILD_STATUS=1 fresh 2 "a failed build is refused" "the Stone build failed" $(routine)

FAKE_STATUS=1 FAKE_ENDING=interrupted fresh 1 "a failed fastchess leaves the block invalid" "^FAIL$" $(routine)
holds "block.txt records fastchess's failure" 'grep -Fxq "fastchess exit 1" "$run_dir/alpha/block.txt"'

rm -rf "$run_dir"
: > "$FAKE_LOG"
(cd "$repo" && FAKE_STARTED="$tmp/started" FAKE_ENDING=interrupted &&
    export FAKE_STARTED FAKE_ENDING &&
    exec perl -e 'setpgrp(0, 0); $SIG{INT} = "DEFAULT"; exec @ARGV or die' sh "$script" $(routine)) > "$tmp/output" 2>&1 &
pid=$!
waited=0
while [ ! -e "$tmp/started" ] && [ "$waited" -lt 120 ] && kill -0 "$pid" 2> /dev/null; do
    sleep 1
    waited=$((waited + 1))
done
kill -INT -"$pid" 2> /dev/null
wait "$pid"
status=$?
holds "Ctrl-C stops the gauntlet after the block in play" '[ "$status" -eq 1 ] && [ "$(played)" -eq 1 ] &&
    [ ! -e "$run_dir/beta-one" ]'
holds "Ctrl-C still records the block's end" 'grep -q "^end " "$run_dir/alpha/block.txt"'
holds "Ctrl-C still prints the estimate" 'grep -q "^FAIL block alpha$" "$tmp/output"'

rm -rf "$run_dir"
: > "$FAKE_LOG"
(cd "$repo" && sh "$script" --size routine ../fastchess ../book.pgn ../engines.tsv main~1 ../run) > "$tmp/output" 2>&1
holds "relative paths are accepted" 'grep -qx PASS "$tmp/output"'
holds "a relative run directory is made absolute" 'grep -Fxq -- "file=$run_dir/alpha/events.ndjson" "$FAKE_LOG"'

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
