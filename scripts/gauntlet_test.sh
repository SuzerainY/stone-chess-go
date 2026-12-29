#!/bin/sh
# Runs gauntlet.sh in a throwaway repository against a fake go, bench test, CPU times, core count, gauntlet tool, fastchess and ps, and checks its fresh and release profiles, blocks, arguments, identity, anchors added to a run, placement, speed and refusals. Usage: gauntlet_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/gauntlet.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
run_dir="$tmp/run"
FAKE_LOG="$tmp/log"
FAKE_TOOL="$tmp/fake-gauntlet"
FAKE_PS="$tmp/ps-list"
FAKE_SLEEPS="$tmp/sleeps"
FAKE_STOP="$run_dir/build/sampler.stop"
FAKE_TEST_BINARY="$tmp/fake-bench.test"
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
REAL_SLEEP=$(command -v sleep)
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG FAKE_TOOL FAKE_PS FAKE_SLEEPS FAKE_STOP FAKE_TEST_BINARY MACHINE_STAT FAKE_LOADS REAL_SLEEP \
    GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

mkdir -p "$tmp/bin"
cat > "$tmp/bin/go" <<'EOF'
#!/bin/sh
printf '%s\n' "go $* GOAMD64=$GOAMD64" >> "$FAKE_LOG"
case $1 in
    env) echo "" ;;
    test)
        while [ $# -gt 0 ]; do
            [ "$1" = -o ] && out=$2
            shift
        done
        sed "s/NODES/$(cat bench-nodes)/" "$FAKE_TEST_BINARY" > "$out"
        chmod +x "$out"
        ;;
    build)
        pgo=
        [ ! -f cmd/stone/default.pgo ] || pgo=cmd/stone/default.pgo
        while [ $# -gt 1 ]; do
            case $1 in
                -o) out=$2 ;;
                -pgo=*) pgo=${1#-pgo=} ;;
            esac
            shift
        done
        case $1 in
            ./cmd/stone)
                printf '#!/bin/sh\necho "%s nodes 1000 nps"\n' "$(cat bench-nodes)" > "$out"
                [ -z "$pgo" ] || printf '# built with %s\n' "$(cat "$pgo")" >> "$out"
                ;;
            ./cmd/gauntlet) cp "$FAKE_TOOL" "$out" ;;
        esac
        chmod +x "$out"
        exit "${FAKE_BUILD_STATUS:-0}"
        ;;
esac
EOF

cat > "$FAKE_TEST_BINARY" <<'EOF'
#!/bin/sh
echo "bench.test $*" >> "$FAKE_LOG"
if [ "$1" = -test.list ]; then
    [ -f benchmark-run ] && echo BenchmarkRun
    exit 0
fi
while [ $# -gt 1 ]; do
    [ "$1" = -test.cpuprofile ] && echo "profile of NODES" > "$2"
    shift
done
EOF
printf 'cpu 100 0 0 900\ncpu0 0\ncpu1 0\ncpu2 0\ncpu3 0\n' > "$MACHINE_STAT"
echo 0 > "$FAKE_LOADS"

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
slugs() {
    tr -d '\r' < "$1" | awk -F '\t' 'NR > 2 { s = tolower($1); gsub(/[^a-z0-9]+/, "-", s); print s }'
}
case $1 in
    prepare)
        [ "${FAKE_PREPARE_STATUS:-0}" -eq 0 ] || exit "$FAKE_PREPARE_STATUS"
        mkdir -p "$4"
        printf -- '-engine\ncmd=%s\nname=Stone\n' "$3" > "$4/stone.args"
        for slug in $(slugs "$2"); do
            case $slug in
                alpha) printf -- '-engine\ncmd=%s/alpha.exe\nname=Alpha\noption.Hash=128\n' "${FAKE_ENGINES:-/engines}" ;;
                beta-one) printf -- '-engine\ncmd=%s/Beta.exe\nname=Beta One\noption.Hash=128\noption.Threads=1\n' \
                    "${FAKE_BETA_DIR:-${FAKE_ENGINES:-/engines}}" ;;
                *) printf -- '-engine\ncmd=%s/%s.exe\nname=%s\noption.Hash=128\n' "${FAKE_ENGINES:-/engines}" "$slug" \
                    "$slug" ;;
            esac > "$4/anchor-$slug.args"
        done
        slugs "$2"
        ;;
    blocks)
        [ -z "$FAKE_BOT_STARTS" ] || echo "$FAKE_BOT_STARTS" >> "$FAKE_PS"
        for slug in $(slugs "$2"); do
            echo "$slug $(state "$3/$slug") reason"
        done
        ;;
    estimate)
        for slug in $(slugs "$2"); do
            [ "$(state "$3/$slug")" = valid ] || { echo "FAIL block $slug"; echo FAIL; exit 1; }
        done
        printf 'CCRL Blitz estimate: 1850.0 over %s\nPASS\n' "$(slugs "$2" | tr '\n' ' ' | sed 's/ $//')"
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
printf '{"event":"move","engine":"Stone","time_ms":100,"nodes":250000}\n' > "$events"
printf '{"event":"tournament_finished","reason":"%s"}\n' "${FAKE_ENDING:-completed}" >> "$events"
if [ -n "$FAKE_DURING$FAKE_BLIND" ]; then
    block="${events%/*}/block.txt"
    before=$(grep -c '^sample ' "$block")
    [ -z "$FAKE_DURING" ] || printf '%s\n' "$FAKE_DURING" >> "$FAKE_PS"
    [ -z "$FAKE_BLIND" ] || touch "$FAKE_PS.blind"
    tries=0
    while [ "$(grep -c '^sample ' "$block")" -lt $((before + 2)) ] && [ "$tries" -lt 300 ]; do
        "$REAL_SLEEP" 0.1
        tries=$((tries + 1))
    done
    rm -f "$FAKE_PS.blind"
    printf '%s\n' "$FAKE_DURING" | grep -vxF -f - "$FAKE_PS" > "$FAKE_PS.kept"
    mv "$FAKE_PS.kept" "$FAKE_PS"
fi
[ -z "$FAKE_BUSY_AFTER" ] || echo "$FAKE_BUSY_AFTER" >> "$FAKE_PS"
if [ -n "$FAKE_STARTED" ]; then
    touch "$FAKE_STARTED"
    "$REAL_SLEEP" 60
fi
echo "Finished match"
exit "${FAKE_STATUS:-0}"
EOF

cat > "$tmp/bin/ps" <<'EOF'
#!/bin/sh
echo ps >> "$FAKE_SLEEPS"
[ -z "$FAKE_PS_EMPTY" ] && [ ! -e "$FAKE_PS.blind" ] || exit 0
status=0
[ -z "$FAKE_PS_FAIL" ] || [ $(($(grep -c '^ps$' "$FAKE_SLEEPS") % 2)) -eq 1 ] || status=1
if [ "$1" = -W ]; then
    [ -z "$FAKE_NO_W" ] || exit 1
    printf '      PID    PPID    PGID     WINPID   TTY         UID    STIME COMMAND\r\n\r\n\n'
    while IFS= read -r name; do
        case $name in
            */*|*:*) printf '     1236       1    1236       5680  pty0        197609 10:00:00 %s\n' "$name" ;;
            *) printf '     1234       0       0       5678  ?              0 10:00:00 C:\\Program Files\\Some Dir\\%s\n' \
                "$name" ;;
        esac
    done < "$FAKE_PS"
    echo "     4194308       0       0          4  ?              0   Dec  6 System"
    echo "     1235       1    1235       5679  pty0        197609 10:00:00 /usr/bin/bash"
elif [ "$*" = "-A -o args=" ]; then
    cat "$FAKE_PS"
else
    exit 1
fi
exit "$status"
EOF

cat > "$tmp/bin/sleep" <<'EOF'
#!/bin/sh
if [ "$1" != 1 ]; then
    echo "sleep $1" >> "$FAKE_LOG"
    awk -v used="$(cat "$FAKE_LOADS")" -v s="$1" '/^cpu / { busy = $2; idle = $5 }
        END { printf "cpu %d 0 0 %d\n", busy + used * s, idle + 400 * s - used * s }' "$MACHINE_STAT" > "$MACHINE_STAT.next"
    cat "$MACHINE_STAT.next" >> "$MACHINE_STAT"
    exit 0
fi
[ ! -e "$FAKE_STOP" ] || echo late >> "$FAKE_SLEEPS"
echo "sleep $*" >> "$FAKE_SLEEPS"
EOF

cat > "$tmp/bin/cygpath" <<'EOF'
#!/bin/sh
[ "$*" = "-m -f -" ] || exit 1
input=$(cat)
[ -n "$input" ] || exit 0
if [ -n "$FAKE_CYGPATH_CUT" ] && [ "$(printf '%s\n' "$input" | wc -l)" -gt 1 ]; then
    printf '%s\n' "$input" | head -n 1
    exit 1
fi
printf '%s\n' "$input" | awk 'BEGIN { mount = ENVIRON["FAKE_MOUNT"] }
    $0 == "" { print "cygpath: can\047t convert empty path" > "/dev/stderr"; exit 1 }
    {
        gsub(/\\/, "/")
        if (mount != "" && index($0, mount "/") == 1) $0 = "M:/mount" substr($0, length(mount) + 1)
        if ($0 ~ /^\/[a-zA-Z]\//) $0 = toupper(substr($0, 2, 1)) ":" substr($0, 3)
        print
    }'
EOF

cat > "$tmp/bin/lscpu" <<'EOF'
#!/bin/sh
echo "# CORE,SOCKET"
awk -v n="${FAKE_CORES:-8}" 'BEGIN { for (i = 0; i < n; i++) printf "%d,0\n%d,0\n", i, i }'
EOF
cat > "$tmp/bin/powershell.exe" <<'EOF'
#!/bin/sh
echo "${FAKE_CORES:-8}"
EOF

chmod +x "$tmp/bin/go" "$tmp/bin/ps" "$tmp/bin/sleep" "$tmp/bin/cygpath" "$FAKE_TOOL" "$tmp/fastchess" \
    "$tmp/bin/lscpu" "$tmp/bin/powershell.exe"
printf '[Event "book"]\n' > "$tmp/book.pgn"
header='name\tccrl\terror\tsha256\tpath\toptions\n'
stone_row='Stone\t\t\t\t\tHash=128\n'
alpha_row="Alpha\t2000\t10\t$(printf '%064d' 1)\t/engines/alpha.exe\tHash=128\n"
beta_row="Beta One\t2100\t12\t$(printf '%064d' 2)\t/engines/Beta.exe\tHash=128\tThreads=1\n"
gamma_row="Gamma\t2300\t9\t$(printf '%064d' 3)\t/engines/gamma.exe\tHash=128\n"
printf "$header$stone_row$alpha_row$beta_row" > "$tmp/engines.tsv"
: > "$FAKE_PS"
PATH="$tmp/bin:$PATH"

git init -q -b main "$repo"
echo 50 > "$repo/bench-nodes"
mkdir -p "$repo/internal/bench"
touch "$repo/internal/bench/bench_test.go"
git -C "$repo" add bench-nodes internal && git -C "$repo" commit -q -m ancient
git -C "$repo" tag ancient
ancient_short=$(git -C "$repo" rev-parse --short=12 ancient)
echo 100 > "$repo/bench-nodes"
touch "$repo/internal/bench/benchmark-run"
mkdir -p "$repo/cmd/stone"
echo "committed profile of 100" > "$repo/cmd/stone/default.pgo"
git -C "$repo" add bench-nodes internal cmd && git -C "$repo" commit -q -m stone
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
    : > "$FAKE_SLEEPS"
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

digest() {
    (. "${script%/*}/worktree-build.sh" && sha256_of "$1")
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
profile="$run_dir/build/stone-$stone_short.pgo"
stone_build="go build -trimpath -pgo=$profile -o $run_dir/build/stone-$stone_short ./cmd/stone GOAMD64=v3"
profile_steps="go test -c -trimpath -o $run_dir/build/bench.test ./internal/bench GOAMD64=v3
bench.test -test.list ^BenchmarkRun\$
sleep 10
sleep 10
bench.test -test.run ^\$ -test.bench ^BenchmarkRun\$ -test.benchtime 20s -test.cpuprofile $run_dir/build/recording.pgo
$stone_build"
holds "Stone's profile is recorded at idle from 20 s of bench runs, then Stone is built from it for x86-64-v3" \
    '[ "$(grep -v "^go env " "$FAKE_LOG" | head -n 6)" = "$profile_steps" ]'
holds "the run keeps the profile of Stone's commit" '[ "$(cat "$profile")" = "profile of 100" ]'
holds "the Stone built is the one from that profile" \
    '[ "$(tail -n 1 "$run_dir/build/stone-$stone_short")" = "# built with profile of 100" ]'
holds "the recording and the bench test binary are not left behind" \
    '[ ! -e "$run_dir/build/recording.pgo" ] && [ ! -e "$run_dir/build/bench.test" ]'
holds "the profile's note records its bench runs, the load and the time" 'grep -Eqx \
    "stone-$stone_short\.pgo: 20 s of bench runs at 0\.00 busy cores, recorded [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:]{8}Z" \
    "$profile.txt"'
holds "the profile's note is printed" 'grep -Fq "PGO profile stone-$stone_short.pgo: 20 s of bench runs at 0.00 busy cores" \
    "$tmp/output"'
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
case $(uname -s) in
    Darwin)
        holds "identity.txt says the games were not pinned on macOS" \
            'grep -Fxq "placement unpinned" "$run_dir/alpha/identity.txt"'
        holds "on macOS the games are not pinned, since fastchess can't pin there" '! grep -Fxq -- -use-affinity "$FAKE_LOG"'
        placed="placement: unpinned, since fastchess can't pin on macos"
        ;;
    *)
        holds "identity.txt says the games were pinned" 'grep -Fxq "placement pinned" "$run_dir/alpha/identity.txt"'
        argument "each game is pinned to its own physical core" -use-affinity
        placed="placement: one game per physical core (fastchess -use-affinity), 7 of 8 cores"
        ;;
esac
speed="match NPS: Stone 2.50M over 1 moves (moves of at least 20000 nodes and 50 ms)"
holds "speed.txt records the placement and the engines' speed" \
    '[ "$(cat "$run_dir/alpha/speed.txt")" = "$placed
$speed" ]'
holds "each block's speed is printed" '[ "$(grep -Fxc "$speed" "$tmp/output")" -eq 2 ]'
holds "identity.txt names the files and Stone's row by SHA-256" \
    '[ "$(grep -Ec "^(stone|profile|stone-row|book|fastchess)-sha256 [0-9a-f]{64}$" "$run_dir/alpha/identity.txt")" -eq 5 ]'
holds "identity.txt holds no anchor's row" '! grep -q "^engines-sha256" "$run_dir/alpha/identity.txt"'
holds "each block keeps its own anchor's row" \
    '[ "$(cat "$run_dir/alpha/anchor.txt")" = "$(printf "$alpha_row")" ] &&
    [ "$(cat "$run_dir/beta-one/anchor.txt")" = "$(printf "$beta_row")" ]'
holds "identity.txt names the kept profile by its SHA-256 and its bench time" \
    'grep -Fxq "profile-sha256 $(digest "$profile")" "$run_dir/alpha/identity.txt" &&
    grep -Fxq "profile-seconds 20" "$run_dir/alpha/identity.txt"'
holds "block.txt records the start and end in UTC" '[ "$(grep -Ec \
    "^(start|end) [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$" "$run_dir/alpha/block.txt")" -eq 2 ]'
holds "block.txt records an idle machine at both checks" \
    '[ "$(grep -Ec "^at (start|end): idle$" "$run_dir/alpha/block.txt")" -eq 2 ]'
holds "block.txt samples the machine during the block" \
    'grep -Eq "^sample [0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z: idle$" "$run_dir/alpha/block.txt"'
holds "block.txt records fastchess's status last" '[ "$(tail -n 1 "$run_dir/alpha/block.txt")" = "fastchess exit 0" ]'
holds "no sample follows the block's end" '! sed -n "/^end /,\$p" "$run_dir/alpha/block.txt" | grep -q "^sample "'
holds "the estimate is saved" 'grep -Fxq PASS "$run_dir/estimate.txt"'
list=$(digest "$tmp/engines.tsv" | cut -c 1-12)
holds "the estimate is also kept under the engine list's SHA-256, with a copy of the list" \
    'cmp -s "$run_dir/estimate.txt" "$run_dir/estimates/$list.txt" && cmp -s "$tmp/engines.tsv" "$run_dir/estimates/$list.tsv"'

run 0 "a rerun skips valid blocks" "^gauntlet: block alpha is valid; skipped$" $(routine)
holds "a rerun plays no game" '[ "$(played)" -eq 0 ]'
holds "a rerun records no new profile" '! grep -q -- -test.cpuprofile "$FAKE_LOG"'
argument "a rerun rebuilds Stone from the kept profile" "$stone_build"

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
holds "a changed Stone gets its own profile and leaves the run's profile as it was" \
    '[ "$(cat "$run_dir/build/stone-$tool_short.pgo")" = "profile of 200" ] && [ "$(cat "$profile")" = "profile of 100" ]'
cp "$profile" "$tmp/kept.pgo"
echo "profile of something else" > "$profile"
run 2 "a changed profile is refused" "different identity" $(routine)
holds "a changed profile is named in the refusal" 'grep -q "^[<>] profile-sha256 " "$tmp/output"'
holds "a changed profile plays no game" '[ "$(played)" -eq 0 ]'
cp "$tmp/kept.pgo" "$profile"
PGO_SECONDS=5 run 2 "another PGO_SECONDS is refused when the run keeps a profile" \
    "records 20 s of bench runs, not 5 s of bench runs; resume the run as it started" $(routine)
holds "another PGO_SECONDS records no profile and plays no game" \
    '! grep -q -- -test.cpuprofile "$FAKE_LOG" && [ "$(played)" -eq 0 ] && [ "$(cat "$profile")" = "profile of 100" ]'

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
option "an exit block draws its openings with the gauntlet's seed" -srand 2700
holds "identity.txt names the exit size" 'grep -Fxq "size exit, 200 pairs per anchor" "$run_dir/alpha/identity.txt"'

start_list="$tmp/engines.tsv"
added_list="$tmp/added.tsv"
printf "$header$stone_row$alpha_row$beta_row$gamma_row" > "$added_list"
start=$(digest "$start_list" | cut -c 1-12)
added=$(digest "$added_list" | cut -c 1-12)
with_list() {
    echo "--size routine $tmp/fastchess $tmp/book.pgn $1 main~1 $run_dir"
}
fresh 0 "a run for adding an anchor" "^PASS$" $(routine)
run 0 "an anchor added to the list plays only its own block" "^PASS$" $(with_list "$added_list")
holds "the added anchor's block is the only one played" '[ "$(played)" -eq 1 ] && grep -Fxq "name=gamma" "$FAKE_LOG"'
holds "the earlier blocks are kept" 'grep -Fxq "gauntlet: block alpha is valid; skipped" "$tmp/output" &&
    grep -Fxq "gauntlet: block beta-one is valid; skipped" "$tmp/output"'
holds "the added anchor's block shares the run's identity and keeps its own row" \
    'cmp -s "$run_dir/alpha/identity.txt" "$run_dir/gamma/identity.txt" &&
    [ "$(cat "$run_dir/gamma/anchor.txt")" = "$(printf "$gamma_row")" ]'
holds "the estimate covers every block" 'grep -Fxq "CCRL Blitz estimate: 1850.0 over alpha beta-one gamma" "$run_dir/estimate.txt"'
holds "the starting list's estimate is kept beside the new one" \
    'grep -Fxq "CCRL Blitz estimate: 1850.0 over alpha beta-one" "$run_dir/estimates/$start.txt" &&
    cmp -s "$run_dir/estimate.txt" "$run_dir/estimates/$added.txt" && cmp -s "$added_list" "$run_dir/estimates/$added.tsv"'
printf "$header$stone_row$gamma_row$beta_row$alpha_row" > "$tmp/reordered.tsv"
run 0 "the anchors listed in another order keep their blocks" "^PASS$" $(with_list "$tmp/reordered.tsv")
holds "a list in another order plays no game" '[ "$(played)" -eq 0 ]'
printf "$header$stone_row$(printf "%s" "$alpha_row" | sed 's/2000/2001/')$beta_row$gamma_row" > "$tmp/rerated.tsv"
run 2 "a played anchor's changed row is refused" "block alpha was played with another row for its anchor" \
    $(with_list "$tmp/rerated.tsv")
holds "a changed row is shown and plays no game" 'grep -q "^> Alpha.2001" "$tmp/output" && [ "$(played)" -eq 0 ]'
printf "$header$stone_row$alpha_row$gamma_row" > "$tmp/dropped.tsv"
run 2 "a played anchor left out of the list is refused" \
    "block beta-one was played, but its anchor is not in the engine list" $(with_list "$tmp/dropped.tsv")
holds "a dropped anchor plays no game" '[ "$(played)" -eq 0 ]'
printf "$header$(printf "%s" "$stone_row" | sed 's/Hash=128/Hash=64/')$alpha_row$beta_row$gamma_row" > "$tmp/stone-row.tsv"
run 2 "a changed Stone row is refused" "block alpha was played with a different identity" \
    $(with_list "$tmp/stone-row.tsv")
holds "a changed Stone row is named in the refusal" 'grep -q "^[<>] stone-row-sha256 " "$tmp/output"'
rm "$run_dir/gamma/anchor.txt"
run 2 "a block without its anchor's row is refused" "block gamma was played with another row for its anchor" \
    $(with_list "$added_list")

PGO_SECONDS=5 fresh 0 "PGO_SECONDS sets the profile's bench time" "^PASS$" $(routine)
holds "the profile is recorded for PGO_SECONDS of bench runs" '[ "$(grep -c -- "-test.benchtime 5s" "$FAKE_LOG")" -eq 1 ]'
holds "identity.txt names PGO_SECONDS as the profile's bench time" 'grep -Fxq "profile-seconds 5" "$run_dir/alpha/identity.txt"'
PGO_SECONDS=0 fresh 2 "a PGO_SECONDS that is not a positive whole number is refused" \
    "Stone's PGO profile could not be recorded; no game was played" $(routine)
holds "a refused PGO_SECONDS is named" 'grep -Fq "PGO_SECONDS is \"0\"; it must be a positive whole number" "$tmp/output"'
fresh 2 "a Stone commit without BenchmarkRun is refused" "has no BenchmarkRun in internal/bench to profile" \
    --size routine "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" ancient "$run_dir"
holds "a Stone commit without BenchmarkRun is never built" '! grep -q "./cmd/stone" "$FAKE_LOG" && [ "$(played)" -eq 0 ]'
echo 120 > "$FAKE_LOADS"
fresh 2 "a machine busy before the profile plays no game" \
    "Stone's PGO profile could not be recorded; no game was played" $(routine)
holds "a busy machine is named and gets no profile and no build" 'grep -q "^machine: still busy after 600 s" "$tmp/output" &&
    [ ! -e "$profile" ] && ! grep -q "./cmd/stone" "$FAKE_LOG" && [ "$(played)" -eq 0 ]'
echo 0 > "$FAKE_LOADS"
rm -rf "$run_dir"
mkdir -p "$run_dir/build"
echo "cut short" > "$run_dir/build/recording.pgo"
echo "stone-$stone_short.pgo: 20 s of bench runs at 0.00 busy cores, recorded 2026-01-01T00:00:00Z" > "$profile.txt"
run 0 "a profile whose recording was cut short is recorded again" "^PASS$" $(routine)
holds "the profile recorded again replaces what was cut short" \
    '[ "$(cat "$profile")" = "profile of 100" ] && [ ! -e "$run_dir/build/recording.pgo" ] &&
    ! grep -q 2026-01-01 "$profile.txt"'

release_build="go build -trimpath -o $run_dir/build/stone-$stone_short ./cmd/stone GOAMD64=v3"
fresh 0 "a release gauntlet plays every block and passes" "^PASS$" --release $(routine)
argument "a release build of Stone passes no profile, so Go uses the committed one" "$release_build"
holds "the Stone built is the one from the committed profile" \
    '[ "$(tail -n 1 "$run_dir/build/stone-$stone_short")" = "# built with committed profile of 100" ]'
holds "a release gauntlet records no profile" '! grep -q -- -test.cpuprofile "$FAKE_LOG"'
holds "the run keeps a copy of the committed profile" '[ "$(cat "$profile")" = "committed profile of 100" ] &&
    [ ! -e "$run_dir/build/recording.pgo" ]'
holds "the profile's note names the committed profile" \
    '[ "$(cat "$profile.txt")" = "stone-$stone_short.pgo: the committed cmd/stone/default.pgo, as shipped" ]'
holds "the note is printed" 'grep -Fxq "PGO profile stone-$stone_short.pgo: the committed cmd/stone/default.pgo, as shipped" \
    "$tmp/output"'
holds "identity.txt names the committed profile by its SHA-256 and records profile-seconds committed" \
    'grep -Fxq "profile-sha256 $(digest "$profile")" "$run_dir/alpha/identity.txt" &&
    grep -Fxq "profile-seconds committed" "$run_dir/alpha/identity.txt"'
run 0 "a release run resumes with --release" "^gauntlet: block alpha is valid; skipped$" --size routine --release \
    "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" main~1 "$run_dir"
argument "a resumed release run rebuilds Stone as shipped" "$release_build"
run 2 "a release run resumed without --release is refused" \
    "records the committed cmd/stone/default.pgo, not 20 s of bench runs; resume the run as it started" $(routine)
holds "a refused change of mode records no profile, builds no Stone and plays no game" \
    '! grep -q -- -test.cpuprofile "$FAKE_LOG" && ! grep -q "./cmd/stone" "$FAKE_LOG" && [ "$(played)" -eq 0 ] &&
    [ "$(cat "$profile")" = "committed profile of 100" ]'
fresh 0 "a fresh run for the change of mode" "^PASS$" $(routine)
run 2 "a fresh run resumed with --release is refused" \
    "records 20 s of bench runs, not the committed cmd/stone/default.pgo; resume the run as it started" --release $(routine)
holds "a refused --release keeps the fresh profile, builds no Stone and plays no game" \
    '! grep -q "./cmd/stone" "$FAKE_LOG" && [ "$(played)" -eq 0 ] && [ "$(cat "$profile")" = "profile of 100" ]'
fresh 2 "a release gauntlet refuses a commit without a committed profile" \
    "$ancient_short has no committed cmd/stone/default.pgo, so it has no shipped build" --release --size routine \
    "$tmp/fastchess" "$tmp/book.pgn" "$tmp/engines.tsv" ancient "$run_dir"
holds "a commit without a committed profile is never built and plays no game" \
    '! grep -q "./cmd/stone" "$FAKE_LOG" && [ "$(played)" -eq 0 ] && grep -q "no game was played" "$tmp/output"'

own_stone="$run_dir/build/stone-$stone_short"
own_stone_left="the run's own Stone is still running \(stone: stone-$stone_short\): did Stone not exit on quit\?"

case $(uname -s) in
    Darwin) ;;
    *)
        export FAKE_CORES=6
        fresh 2 "more games than physical cores are refused" \
            "concurrency 7 needs a physical core per game, and there are 6; no game was played" $(routine)
        holds "a refused placement plays no game" '[ "$(played)" -eq 0 ]'
        unset FAKE_CORES

        bot=/opt/lichess-bot/runner
        FAKE_BOT_STARTS=$bot fresh 1 "a bot started after the run's placement stops its blocks" \
            "block alpha would be played unpinned \(unpinned, since the Lichess bot is running; games are pinned only \
with the bot stopped\), but this run's blocks are played pinned; block alpha and the rest were not started" $(routine)
        holds "a block whose placement changed plays no game" '[ "$(played)" -eq 0 ]'
        holds "a block whose placement changed still gets the estimate" 'grep -q "^FAIL$" "$tmp/output"'
        echo "$bot" > "$FAKE_PS"
        fresh 0 "a run started beside the bot plays its blocks" "^PASS$" $(routine)
        holds "blocks beside the bot are not pinned" '! grep -Fxq -- -use-affinity "$FAKE_LOG"'
        holds "blocks beside the bot are recorded as unpinned" \
            'grep -Fxq "placement unpinned" "$run_dir/alpha/identity.txt"'
        holds "speed.txt says why a block was not pinned" 'grep -Fxq "placement: unpinned, since the Lichess bot is \
running; games are pinned only with the bot stopped" "$run_dir/alpha/speed.txt"'
        : > "$FAKE_PS"
        run 2 "pinned blocks are never added to unpinned ones" "block alpha was played with a different identity" \
            $(routine)
        holds "a run that would mix placements plays no game" '[ "$(played)" -eq 0 ]'
        ;;
esac

echo stockfish.exe > "$FAKE_PS"
fresh 1 "a busy machine starts no block" "the machine is not idle \(engines: stockfish.exe\); block alpha and the rest" \
    $(routine)
holds "a busy machine plays no game" '[ "$(played)" -eq 0 ]'
holds "a busy machine still gets the estimate" 'grep -q "^FAIL$" "$tmp/output"'
printf 'python3\ngo\n' > "$FAKE_PS"
FAKE_NO_W=1 fresh 1 "plain process names are checked too" "the machine is not idle \(tools: go python3\)" $(routine)
printf '/usr/bin/python3 /opt/lichess-bot/lichess-bot.py\n/usr/lib/go/pkg/tool/linux_amd64/compile -o a.a\n' > "$FAKE_PS"
FAKE_NO_W=1 fresh 1 "plain commands are named by their program, not their arguments" \
    "the machine is not idle \(tools: compile python3\)" $(routine)
printf 'compile.exe\nlink.exe\n' > "$FAKE_PS"
fresh 1 "a Go build counts as busy" "the machine is not idle \(tools: compile.exe link.exe\)" $(routine)
echo "stockfish 17.exe" > "$FAKE_PS"
fresh 1 "a program name with a space is kept whole" "the machine is not idle \(engines: stockfish 17.exe\)" $(routine)
printf 'python.exe\nstockfish.exe\n' > "$FAKE_PS"
fresh 1 "engines and tools are named apart" "the machine is not idle \(engines: stockfish.exe; tools: python.exe\)" \
    $(routine)
echo alpha.exe > "$FAKE_PS"
fresh 1 "an anchor's binary counts as an engine" "the machine is not idle \(engines: alpha.exe\); block alpha and" \
    $(routine)
echo BETA.EXE > "$FAKE_PS"
fresh 1 "an anchor's binary counts as an engine in any case" "the machine is not idle \(engines: BETA.EXE\)" $(routine)
echo "$own_stone" > "$FAKE_PS"
fresh 1 "the run's own Stone left running is named as a possible Stone bug" \
    "$own_stone_left Block alpha and the rest were not started; if this happens again, fix Stone$" $(routine)
echo "/elsewhere/stone-$stone_short" > "$FAKE_PS"
fresh 1 "a Stone from another path counts as another engine" "the machine is not idle \(engines: stone-$stone_short\)" \
    $(routine)
unwatched="no processes were listed, so the machine could not be watched; block alpha and the rest were not started"
echo stockfish.exe > "$FAKE_PS"
FAKE_PS_EMPTY=1 fresh 1 "an empty process list starts no block" "$unwatched" $(routine)
holds "an empty process list plays no game" '[ "$(played)" -eq 0 ]'
FAKE_PS_FAIL=1 fresh 1 "a failed process listing starts no block" "$unwatched" $(routine)
FAKE_PS_FAIL=1 FAKE_NO_W=1 fresh 1 "a failed plain process listing starts no block" "$unwatched" $(routine)
FAKE_CYGPATH_CUT=1 fresh 1 "a process list cut short starts no block" "$unwatched" $(routine)
printf 'cutechess-cli.exe\nc-chess-cli\n' > "$FAKE_PS"
fresh 1 "other match runners count as engines" "the machine is not idle \(engines: c-chess-cli cutechess-cli.exe\)" \
    $(routine)
echo "/engines/new one/halogen" > "$FAKE_PS"
fresh 1 "any program in the anchors' folder counts as an engine" "the machine is not idle \(engines: halogen\)" \
    $(routine)
echo /engines/alpha.exe > "$FAKE_PS"
fresh 1 "the block's own anchor already running is named" \
    "block alpha's own anchor is already running \(anchor: alpha.exe\), left by an earlier block" $(routine)
: > "$FAKE_PS"
FAKE_BETA_DIR=/elsewhere fresh 2 "anchors without a common folder are refused" \
    "the anchors share no folder below the root" $(routine)
holds "anchors without a common folder play no game" '[ "$(played)" -eq 0 ]'
FAKE_ENGINES='C:\a' FAKE_BETA_DIR='C:\b' fresh 2 "anchors sharing only a drive are refused" \
    "the anchors share no folder below the root" $(routine)
printf 'gopls.exe\nCode.exe\nalphabet.exe\nlinker.exe\ngo_exe\nlatest.exe\n' > "$FAKE_PS"
fresh 0 "other programs do not count as busy" "^PASS$" $(routine)
holds "the process check prints no warning" '! grep -q "awk:" "$tmp/output"'
: > "$FAKE_PS"
FAKE_BUSY_AFTER=python.exe fresh 1 "a process that starts during a block stops the next" \
    "the machine is not idle \(tools: python.exe\); block beta-one and the rest" $(routine)
holds "block.txt records the busy process at the end" 'grep -Fxq "at start: idle" "$run_dir/alpha/block.txt" &&
    grep -Fxq "at end: tools: python.exe" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"
FAKE_BUSY_AFTER=alpha.exe fresh 1 "an anchor left running after its block stops the next" \
    "the machine is not idle \(engines: alpha.exe\); block beta-one and the rest" $(routine)
holds "block.txt records the anchor left running" 'grep -Fxq "at end: engines: alpha.exe" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"
FAKE_BUSY_AFTER=/engines/alpha.exe fresh 1 "the block's own anchor left running after it stops the next" \
    "the machine is not idle \(engines: alpha.exe\); block beta-one and the rest" $(routine)
holds "block.txt names the block's own anchor left running" \
    'grep -Fxq "at end: anchor: alpha.exe" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"
FAKE_BUSY_AFTER=$own_stone fresh 1 "the run's own Stone left running after its block stops the next" \
    "$own_stone_left Block beta-one and the rest" $(routine)
holds "block.txt records the run's own Stone left running" \
    'grep -Fxq "at end: stone: stone-$stone_short" "$run_dir/alpha/block.txt"'
: > "$FAKE_PS"

FAKE_DURING=stockfish.exe fresh 0 "an engine during a block does not stop the run" "^PASS$" $(routine)
holds "a sample records the engine that ran during the block" \
    'grep -Eq "^sample [^ ]+: engines: stockfish.exe$" "$run_dir/alpha/block.txt" &&
    grep -Fxq "at end: idle" "$run_dir/alpha/block.txt"'
holds "samples come every 60 one-second sleeps" 'awk "/^ps\$/ { if (n > 60) bad = 1; if (n == 60) full = 1; n = 0; next }
    \$0 == \"sleep 1\" { n++; next } \$0 == \"late\" { next } { bad = 1 } END { exit bad || !full }" "$FAKE_SLEEPS"'
holds "the sampler stops sleeping once the block has ended" '[ "$(grep -c "^late$" "$FAKE_SLEEPS")" -le 2 ]'
printf '{"event":"tournament_finished","reason":"interrupted"}\n' > "$run_dir/alpha/events.ndjson"
touch "$FAKE_STOP"
FAKE_DURING=stockfish.exe run 0 "a stop file left by a killed run is cleared" "^PASS$" $(routine)
holds "a stop file left by a killed run does not end the sampling" \
    'grep -Eq "^sample [^ ]+: engines: stockfish.exe$" "$run_dir/alpha/block.txt" &&
    [ "$(grep -c "^sample " "$run_dir/alpha/block.txt")" -ge 2 ]'
FAKE_BLIND=1 fresh 0 "an empty process list during a block does not stop the run" "^PASS$" $(routine)
holds "a sample records that no process was listed" \
    'grep -Eq "^sample [^ ]+: unwatched$" "$run_dir/alpha/block.txt" && grep -Fxq "at end: idle" "$run_dir/alpha/block.txt"'
FAKE_DURING=python.exe fresh 0 "a tool during a block does not stop the run" "^PASS$" $(routine)
holds "a sample records the tool that ran during the block" \
    'grep -Eq "^sample [^ ]+: tools: python.exe$" "$run_dir/alpha/block.txt"'
FAKE_DURING=$(printf '%s\n/engines/alpha.exe\n/engines/Beta.exe\nfastchess' "$own_stone") fresh 0 \
    "the block's own Stone, anchor and fastchess pass the samples" "^PASS$" $(routine)
holds "each block's samples name only the other block's anchor" \
    'grep "^sample " "$run_dir/alpha/block.txt" | grep -q ": engines: Beta.exe$" &&
    ! grep "^sample " "$run_dir/alpha/block.txt" | grep -Ev ": (idle|engines: Beta.exe)$" | grep -q . &&
    grep "^sample " "$run_dir/beta-one/block.txt" | grep -q ": engines: alpha.exe$" &&
    ! grep "^sample " "$run_dir/beta-one/block.txt" | grep -Ev ": (idle|engines: alpha.exe)$" | grep -q .'
FAKE_DURING=$(printf 'fastchess\nfastchess') fresh 0 "a second fastchess during a block" "^PASS$" $(routine)
holds "a sample records the second fastchess" 'grep -Eq "^sample [^ ]+: engines: fastchess$" "$run_dir/alpha/block.txt"'
FAKE_DURING=/engines/Beta.exe fresh 0 "another anchor during a block" "^PASS$" $(routine)
holds "a sample records the other anchor" 'grep -Eq "^sample [^ ]+: engines: Beta.exe$" "$run_dir/alpha/block.txt"'
cp "$tmp/fastchess" "$tmp/fastchess.exe"
FAKE_DURING=$tmp/fastchess fresh 0 "fastchess.exe listed without .exe during a block" "^PASS$" --size routine \
    "$tmp/fastchess.exe" "$tmp/book.pgn" "$tmp/engines.tsv" main~1 "$run_dir"
holds "the run's own fastchess listed without .exe passes the samples" \
    '[ "$(grep -c "^sample " "$run_dir/alpha/block.txt")" -ge 2 ] &&
    ! grep "^sample " "$run_dir/alpha/block.txt" | grep -v ": idle$" | grep -q .'
FAKE_ENGINES='C:\engines' FAKE_DURING=/c/engines/alpha fresh 0 "an anchor on a drive listed in POSIX form" "^PASS$" \
    $(routine)
holds "the block's own anchor in POSIX form passes its samples and counts in the others" \
    '! grep "^sample " "$run_dir/alpha/block.txt" | grep -v ": idle$" | grep -q . &&
    grep "^sample " "$run_dir/beta-one/block.txt" | grep -q ": engines: alpha$"'
FAKE_ENGINES=/c/engines FAKE_DURING='C:\engines\alpha.exe' fresh 0 "an anchor given in POSIX form" "^PASS$" \
    $(routine)
holds "the block's own anchor given in POSIX form passes its samples" \
    '[ "$(grep -c "^sample " "$run_dir/alpha/block.txt")" -ge 2 ] &&
    ! grep "^sample " "$run_dir/alpha/block.txt" | grep -v ": idle$" | grep -q .'
FAKE_MOUNT=$tmp FAKE_DURING=$(printf 'M:\\mount\\run\\build\\stone-%s.exe\n%s' "$stone_short" "$own_stone") fresh 0 \
    "the run's own Stone under a mount" "^PASS$" $(routine)
holds "the run's own Stone under a mount passes the samples in either form" \
    '[ "$(grep -c "^sample " "$run_dir/alpha/block.txt")" -ge 2 ] &&
    ! grep "^sample " "$run_dir/alpha/block.txt" | grep -v ": idle$" | grep -q .'
FAKE_DURING="/engines/new one/halogen" fresh 0 "a program in the anchors' folder during a block" "^PASS$" $(routine)
holds "a sample records the program in the anchors' folder" \
    'grep -Eq "^sample [^ ]+: engines: halogen$" "$run_dir/alpha/block.txt"'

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
    "$REAL_SLEEP" 1
    waited=$((waited + 1))
done
kill -INT -"$pid" 2> /dev/null
wait "$pid"
status=$?
holds "Ctrl-C stops the gauntlet after the block in play" '[ "$status" -eq 1 ] && [ "$(played)" -eq 1 ] &&
    [ ! -e "$run_dir/beta-one" ]'
holds "Ctrl-C still records the block's end" 'grep -q "^end " "$run_dir/alpha/block.txt"'
holds "Ctrl-C stops the sampler before the block's end" 'tail -n 1 "$run_dir/alpha/block.txt" | grep -q "^fastchess exit " &&
    ! sed -n "/^end /,\$p" "$run_dir/alpha/block.txt" | grep -q "^sample "'
holds "Ctrl-C still prints the estimate" 'grep -q "^FAIL block alpha$" "$tmp/output"'

rm -rf "$run_dir" "$tmp/started"
(cd "$repo" && FAKE_STARTED="$tmp/started" && export FAKE_STARTED &&
    exec perl -e 'setpgrp(0, 0); exec @ARGV or die' sh "$script" $(routine)) > "$tmp/output" 2>&1 &
pid=$!
waited=0
while [ ! -e "$tmp/started" ] && [ "$waited" -lt 120 ]; do
    "$REAL_SLEEP" 1
    waited=$((waited + 1))
done
kill -KILL "$pid" 2> /dev/null
wait "$pid"
"$REAL_SLEEP" 3
samples=$(grep -c "^sample " "$run_dir/alpha/block.txt")
"$REAL_SLEEP" 3
holds "the sampler stops when the gauntlet is killed" '[ "$(grep -c "^sample " "$run_dir/alpha/block.txt")" -eq "$samples" ]'
kill -KILL -"$pid" 2> /dev/null

rm -rf "$run_dir"
: > "$FAKE_LOG"
(cd "$repo" && sh "$script" --size routine ../fastchess ../book.pgn ../engines.tsv main~1 ../run) > "$tmp/output" 2>&1
holds "relative paths are accepted" 'grep -qx PASS "$tmp/output"'
holds "a relative run directory is made absolute" 'grep -Fxq -- "file=$run_dir/alpha/events.ndjson" "$FAKE_LOG"'

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
