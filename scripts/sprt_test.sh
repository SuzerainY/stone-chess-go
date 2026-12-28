#!/bin/sh
# Runs sprt.sh in a throwaway repository against a fake go, sleep, CPU times and fastchess, and checks its builds, fresh profiles, shipped builds, arguments, game caps, trailer and verdicts. Usage: sprt_test.sh

script="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/sprt.sh"
. "$(dirname "$script")/sprt-settings.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
repo="$tmp/repo"
FAKE_LOG="$tmp/log"
FAKE_TEST_BINARY="$tmp/fake-bench.test"
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
FAKE_PS="$tmp/processes"
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=test
GIT_AUTHOR_EMAIL=test@example.com
GIT_COMMITTER_NAME=test
GIT_COMMITTER_EMAIL=test@example.com
export FAKE_LOG FAKE_TEST_BINARY MACHINE_STAT FAKE_LOADS FAKE_PS GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL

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
        [ ! -f cmd/stone/default.pgo ] || pgo=default.pgo
        while [ $# -gt 0 ]; do
            case $1 in
                -o) out=$2 ;;
                -pgo=*) pgo=${1#-pgo=} pgo=${pgo##*/} ;;
            esac
            shift
        done
        printf '#!/bin/sh\necho "%s nodes 1000 nps"\n' "$(cat bench-nodes)" > "$out"
        [ -z "$pgo" ] || printf '# pgo %s\n' "$pgo" >> "$out"
        chmod +x "$out"
        exit "${FAKE_BUILD_STATUS:-0}"
        ;;
    version) sed -n 's/^# pgo /build -pgo=/p' "$3" | tr ' ' '\t' ;;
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

cat > "$tmp/bin/sleep" <<'EOF'
#!/bin/sh
awk -v used="$(cat "$FAKE_LOADS")" -v s="$1" '/^cpu / { busy = $2; idle = $5 }
    END { printf "cpu %d 0 0 %d\n", busy + used * s, idle + 400 * s - used * s }' "$MACHINE_STAT" > "$MACHINE_STAT.next"
cat "$MACHINE_STAT.next" >> "$MACHINE_STAT"
EOF
printf 'cpu 100 0 0 900\ncpu0 0\ncpu1 0\ncpu2 0\ncpu3 0\n' > "$MACHINE_STAT"
echo 0 > "$FAKE_LOADS"

cat > "$tmp/fastchess" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" -- >> "$FAKE_LOG"
while [ $# -gt 0 ]; do
    case $1 in
        -events) events=${2#file=} ;;
    esac
    shift
done
{
    printf '{"event":"game_started","game":1,"white":"New","black":"Base","start_fen":"8/8/8/8/8/8/8/8 w - - 0 1"}\n'
    printf '{"event":"game_finished","game":1,"result":"1-0","termination":"%s","reason":"White mates"}\n' \
        "${FAKE_TERMINATION:-normal}"
    printf '{"event":"move","game":1,"engine":"New","time_ms":100,"nodes":250000}\n'
    printf '{"event":"move","game":1,"engine":"Base","time_ms":200,"nodes":300000}\n'
    printf '{"event":"game_started","game":2,"white":"Base","black":"New","start_fen":"8/8/8/8/8/8/8/8 w - - 0 1"}\n'
    printf '{"event":"game_finished","game":2,"result":"1/2-1/2","termination":"normal","reason":"Draw by 3-fold repetition"}\n'
    printf '{"event":"game_started","game":3,"white":"New","black":"Base","start_fen":"8/8/8/8/8/8/8/8 w - - 0 1"}\n'
    printf '{"event":"tournament_finished","reason":"%s","resumable":false}\n' "${FAKE_ENDING:-sprt_h1}"
} > "$events"
cat <<OUT
--------------------------------------------------
Results of New vs Base (8+0.08, NULL, NULL, 8moves_v3.pgn):
Elo: 12.40 +/- 6.10, nElo: ${FAKE_NELO:-18.20} +/- 8.90
LOS: 99.99 %, DrawRatio: 23.00 %, PairsRatio: 1.50
Games: ${FAKE_GAMES:-5240}, Wins: 2000, Losses: 1800, Draws: 1440, Points: 2720.0 (51.91 %)
Ptnml(0-2): [100, 500, 1200, 600, 220], WL/DD Ratio: 1.10
LLR: ${FAKE_LLR:-2.95} (100.3%) (-2.94, 2.94) [0.00, 10.00]
--------------------------------------------------
${FAKE_MESSAGE-SPRT ([0.00, 10.00]) completed - H1 was accepted}
OUT
exit "${FAKE_STATUS:-0}"
EOF

cat > "$tmp/bin/ps" <<'EOF'
#!/bin/sh
[ "$1" = -A ] && [ -z "$FAKE_PS_FAIL" ] || exit 1
calls=$(($(cat "$FAKE_PS.calls" 2> /dev/null || echo 0) + 1))
echo "$calls" > "$FAKE_PS.calls"
cat "$FAKE_PS"
[ -z "$FAKE_PS_LATE" ] || [ "$calls" -lt 2 ] || echo "$FAKE_PS_LATE"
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

chmod +x "$tmp/bin/go" "$tmp/bin/sleep" "$tmp/fastchess" "$tmp/bin/ps" "$tmp/bin/lscpu" "$tmp/bin/powershell.exe"
echo "/bin/sh sprt.sh" > "$FAKE_PS"
printf '[Event "book"]\n' > "$tmp/book.pgn"
PATH="$tmp/bin:$PATH"

git init -q -b main "$repo"
echo 50 > "$repo/bench-nodes"
mkdir -p "$repo/internal/bench"
touch "$repo/internal/bench/bench_test.go"
git -C "$repo" add bench-nodes internal && git -C "$repo" commit -q -m ancient
git -C "$repo" tag ancient
echo 100 > "$repo/bench-nodes"
touch "$repo/internal/bench/benchmark-run"
git -C "$repo" add bench-nodes internal && git -C "$repo" commit -q -m base
base_commit=$(git -C "$repo" rev-parse --short=12 HEAD)
echo 200 > "$repo/bench-nodes"
mkdir -p "$repo/cmd/stone"
echo "committed profile" > "$repo/cmd/stone/default.pgo"
git -C "$repo" add bench-nodes cmd && git -C "$repo" commit -q -m new
new_profile_blob=$(git -C "$repo" rev-parse --short=7 HEAD:cmd/stone/default.pgo)
new_commit=$(git -C "$repo" rev-parse --short=12 HEAD)

run() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    : > "$FAKE_LOG"
    rm -rf "$tmp/out" "$FAKE_PS.calls"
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
    if awk -v flag="$2" -v value="$3" 'previous == flag && $0 == value { found = 1 } { previous = $0 } END { exit !found }' "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no \"$2 $3\" in the arguments"
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

holds() {
    if eval "$2"; then
        echo "ok   $1"
    else
        echo "FAIL $1"
        failures=$((failures + 1))
    fi
}

digest() {
    (. "$(dirname "$script")/worktree-build.sh" && sha256_of "$1")
}

stc() {
    echo "stc gainer $tmp/fastchess $tmp/book.pgn main~1 $tmp/out"
}

run 2 "no arguments print usage" "usage"
run 2 "an unknown length prints usage" "usage" vltc gainer "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
run 2 "an unknown kind prints usage" "usage" stc elo "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
run 2 "a zero concurrency prints usage" "usage" $(stc) 0
case $(uname -s) in
    Darwin) ;;
    *)
        export FAKE_CORES=6
        run 2 "more games than physical cores are refused" "concurrency 7 needs a physical core per game, and there are 6" \
            $(stc)
        holds "a refused placement plays no game" '! grep -Fxq -- -concurrency "$FAKE_LOG"'
        FAKE_CORES=0
        run 2 "a machine whose cores can't be counted is refused" "the physical cores could not be counted" $(stc)
        unset FAKE_CORES
        ;;
esac
run 2 "a missing fastchess prints usage" "usage" stc gainer "$tmp/absent" "$tmp/book.pgn" main~1 "$tmp/out"
run 2 "a missing book prints usage" "usage" stc gainer "$tmp/fastchess" "$tmp/absent.pgn" main~1 "$tmp/out"
run 2 "an unknown base prints its name" "nosuchref names no commit" stc gainer "$tmp/fastchess" "$tmp/book.pgn" nosuchref "$tmp/out"

echo 300 > "$repo/bench-nodes"
run 2 "uncommitted changes are refused" "uncommitted changes" $(stc)
git -C "$repo" checkout -q bench-nodes

echo scratch > "$repo/untracked"
run 0 "a passing gainer SPRT at STC passes" "^sprt STC gainer: PASS$" $(stc)
rm "$repo/untracked"
holds "the trailer is printed in CONTRIBUTING's format" \
    'grep -Fxq "STC: +18.20 ± 8.90 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 5240 games, 8+0.08" "$tmp/output"'
holds "the base's bench count follows the trailer" \
    '[ "$(awk '\''/^STC: / { getline; print; exit }'\'' "$tmp/output")" = "Base bench: 100" ]'
holds "HEAD is built and benched, with its binary's SHA-256 and its profile" 'grep -Fxq "new $new_commit bench 200 \
sha256 $(digest "$tmp/out/stone-new"), fresh PGO profile stone-new.pgo, 20 s of bench runs at 0.00 busy cores" \
"$tmp/output"'
holds "the base is built and benched, with its binary's SHA-256 and its profile" 'grep -Fxq "base $base_commit bench 100 \
sha256 $(digest "$tmp/out/stone-base"), fresh PGO profile stone-base.pgo, 20 s of bench runs at 0.00 busy cores" \
"$tmp/output"'
holds "the Lichess bot's state is recorded before the games" 'grep -Fxq "lichess-bot at the start: stopped" "$tmp/output"'
holds "the Lichess bot's state is recorded after the games" 'grep -Fxq "lichess-bot at the end: stopped" "$tmp/output"'
holds "the build lines are kept" 'grep -q "^new $new_commit bench 200 sha256 " "$tmp/out/builds.txt"'
argument "HEAD is built for x86-64-v3 from its own fresh profile" \
    "go build -trimpath -pgo=$tmp/out/stone-new.pgo -o $tmp/out/stone-new ./cmd/stone GOAMD64=v3"
argument "the base is built for x86-64-v3 from its own fresh profile" \
    "go build -trimpath -pgo=$tmp/out/stone-base.pgo -o $tmp/out/stone-base ./cmd/stone GOAMD64=v3"
holds "HEAD's profile is kept, recorded from HEAD" '[ "$(cat "$tmp/out/stone-new.pgo")" = "profile of 200" ]'
holds "the base's profile is kept, recorded from the base" '[ "$(cat "$tmp/out/stone-base.pgo")" = "profile of 100" ]'
holds "both profiles are recorded before the games start" '[ "$(awk '\''/-test.cpuprofile/ { last = NR }
    $0 == "-engine" && !first { first = NR } END { print (last < first) + 0 }'\'' "$FAKE_LOG")" = 1 ]'
holds "the build worktrees are removed" '[ "$(git -C "$repo" worktree list | wc -l)" -eq 1 ]'
argument "HEAD's build plays as New" "cmd=$tmp/out/stone-new"
argument "the base build plays as Base" "cmd=$tmp/out/stone-base"
argument "STC is 8+0.08" "tc=8+0.08"
argument "both engines play STC with a 16 MB hash" "option.Hash=16"
option "the SPRT starts with elo0" -sprt elo0=0
argument "a gainer's elo1 is 10" "elo1=10"
argument "alpha is 0.05" "alpha=0.05"
argument "beta is 0.05" "beta=0.05"
argument "the model is normalized" "model=normalized"
option "pentanomial statistics are reported" -report penta=true
option "each opening is played with both colours" -games 2
option "an STC run is capped at the STC game cap, in pairs" -rounds $((sprt_stc_max_games / 2))
holds "the cap is printed with the settings" 'grep -q "^STC gainer: .*, at most $sprt_stc_max_games games$" "$tmp/output"'
option "the default concurrency is 7" -concurrency 7
case $(uname -s) in
    Darwin)
        holds "on macOS the games are not pinned, since fastchess can't pin there" '! grep -Fxq -- -use-affinity "$FAKE_LOG" &&
            grep -Fxq "placement: unpinned, since fastchess can'"'"'t pin on macos" "$tmp/output"'
        ;;
    *)
        argument "each game is pinned to its own physical core" -use-affinity
        holds "the placement is printed" \
            'grep -Fxq "placement: one game per physical core (fastchess -use-affinity), 7 of 8 cores" "$tmp/output"'
        ;;
esac
holds "both engines' speed is printed after the games" 'grep -Fxq "match NPS: Base 1.50M over 1 moves, New 2.50M over 1 moves \
(moves of at least 20000 nodes and 50 ms)" "$tmp/output"'
argument "the book is a PGN" "format=pgn"
argument "book lines are picked at random" "order=random"
argument "every game is saved" "file=$tmp/out/sprt.pgn"

run 0 "a release gainer SPRT at LTC passes" "^sprt LTC gainer: PASS$" --release ltc gainer "$tmp/fastchess" \
    "$tmp/book.pgn" main~1 "$tmp/out"
option "a release gainer starts with elo0 at 0" -sprt elo0=0
argument "a release gainer's elo1 is 5" "elo1=5"
option "a release SPRT has no game cap" -rounds 50000
argument "a release build of HEAD passes no profile, so Go uses its committed one" \
    "go build -trimpath -o $tmp/out/stone-new ./cmd/stone GOAMD64=v3"
argument "a release build of the base passes no profile either" \
    "go build -trimpath -o $tmp/out/stone-base ./cmd/stone GOAMD64=v3"
holds "a release SPRT records no profile" '! grep -q -- -test.cpuprofile "$FAKE_LOG" && [ ! -e "$tmp/out/stone-new.pgo" ]'
holds "HEAD's release build is named as shipped, with the blob of its committed profile" 'grep -Fxq "new $new_commit \
bench 200 sha256 $(digest "$tmp/out/stone-new"), as shipped, PGO default.pgo@$new_profile_blob" "$tmp/output"'
holds "a base that shipped without a profile is named as shipped with PGO off" 'grep -Fxq "base $base_commit \
bench 100 sha256 $(digest "$tmp/out/stone-base"), as shipped, PGO off" "$tmp/output"'
FAKE_NELO=-1.20 run 0 "a release non-regression SPRT passes" "^sprt STC nonreg: PASS$" --release stc nonreg \
    "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
option "a release non-regression SPRT starts with elo0 at -5" -sprt elo0=-5
argument "a release non-regression SPRT's elo1 is 0" "elo1=0"
argument "a release non-regression SPRT builds HEAD as shipped" \
    "go build -trimpath -o $tmp/out/stone-new ./cmd/stone GOAMD64=v3"
run 2 "--release after the length prints usage" "usage" stc --release gainer "$tmp/fastchess" "$tmp/book.pgn" \
    main~1 "$tmp/out"
run 0 "a release base without BenchmarkRun is accepted, since nothing is profiled" "^sprt STC gainer: PASS$" \
    --release stc gainer "$tmp/fastchess" "$tmp/book.pgn" ancient "$tmp/out"

FAKE_NELO=-1.20 run 0 "a passing non-regression SPRT at LTC passes" "^sprt LTC nonreg: PASS$" \
    ltc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out" 3
holds "a negative Elo keeps its sign" 'grep -q "^LTC: -1.20 ± 8.90 nElo, .*, 40+0.4$" "$tmp/output"'
argument "LTC is 40+0.4" "tc=40+0.4"
argument "both engines play LTC with a 64 MB hash" "option.Hash=64"
option "a non-regression SPRT starts with elo0 at -10" -sprt elo0=-10
argument "a non-regression SPRT's elo1 is 0" "elo1=0"
option "an LTC run is capped at the LTC game cap, in pairs" -rounds $((sprt_ltc_max_games / 2))
option "the concurrency argument is passed on" -concurrency 3
run 2 "a change's LTC gainer is refused, because its LTC is the guard" "run ltc nonreg" \
    ltc gainer "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"

export FAKE_ENDING=sprt_h0 FAKE_MESSAGE="SPRT ([0.00, 10.00]) completed - H0 was accepted"
run 1 "an accepted H0 fails" "^FAIL H0 was accepted$" $(stc)
holds "a failed SPRT still prints its trailer" 'grep -q "^STC: +18.20 ± 8.90 nElo" "$tmp/output"'
export FAKE_ENDING=completed FAKE_MESSAGE="Tournament finished"
run 1 "a run without a decision fails" "^FAIL the SPRT reached no decision$" $(stc)
export FAKE_MESSAGE="Finished match" FAKE_GAMES=$sprt_stc_max_games FAKE_LLR=0.85
run 0 "a gainer at the cap with an LLR above 0 passes" "^PASS at the cap of $sprt_stc_max_games games, with LLR 0.85 above 0$" \
    $(stc)
holds "a gainer that passed at the cap says so in its verdict" 'grep -qx "sprt STC gainer: PASS" "$tmp/output"'
holds "a gainer that passed at the cap prints its trailer" \
    'grep -Fxq "STC: +18.20 ± 8.90 nElo, LLR 0.85 (-2.94, 2.94) [0.00, 10.00], $sprt_stc_max_games games, 8+0.08" "$tmp/output"'
FAKE_LLR=0.00 run 1 "a gainer at the cap with an LLR of 0 is rejected" \
    "^FAIL not passed by the cap of $sprt_stc_max_games games, so rejected$" $(stc)
FAKE_LLR=-0.40 run 1 "a gainer at the cap with a negative LLR is rejected" \
    "^FAIL not passed by the cap of $sprt_stc_max_games games, so rejected$" $(stc)
FAKE_NELO=-1.20 run 1 "an STC non-regression SPRT at the cap is rejected whatever its LLR" \
    "^FAIL not passed by the cap of $sprt_stc_max_games games, so rejected$" \
    stc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
FAKE_GAMES=$sprt_ltc_max_games run 0 "an LTC guard at its cap with an LLR above 0 passes" \
    "^PASS at the cap of $sprt_ltc_max_games games, with LLR 0.85 above 0$" \
    ltc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
holds "an LTC guard that passed at the cap says so in its verdict" 'grep -qx "sprt LTC nonreg: PASS" "$tmp/output"'
FAKE_GAMES=$sprt_ltc_max_games FAKE_LLR=0.00 run 1 "an LTC guard at its cap with an LLR of 0 is rejected" \
    "^FAIL not passed by the cap of $sprt_ltc_max_games games, so rejected$" \
    ltc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
FAKE_GAMES=$sprt_ltc_max_games FAKE_LLR=-0.40 run 1 "an LTC guard at its cap with a negative LLR is rejected" \
    "^FAIL not passed by the cap of $sprt_ltc_max_games games, so rejected$" \
    ltc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
FAKE_GAMES=$((sprt_ltc_max_games - 2)) run 1 "an LTC guard stopped short of its cap reached no decision" \
    "^FAIL the SPRT reached no decision$" ltc nonreg "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
FAKE_GAMES=$((sprt_stc_max_games - 2)) run 1 "a gainer stopped short of the cap reached no decision" \
    "^FAIL the SPRT reached no decision$" $(stc)
run 1 "a release SPRT has no cap to pass at" "^FAIL the SPRT reached no decision$" \
    --release stc gainer "$tmp/fastchess" "$tmp/book.pgn" main~1 "$tmp/out"
unset FAKE_ENDING FAKE_MESSAGE FAKE_GAMES FAKE_LLR

FAKE_TERMINATION=time_forfeit run 1 "a time loss fails even when H1 is accepted" "^FAIL crash, illegal move or time loss" $(stc)
FAKE_STATUS=1 run 1 "a failed fastchess fails" "^FAIL fastchess exited with status 1" $(stc)
FAKE_BUILD_STATUS=1 run 2 "a failed build is refused" "the build failed" $(stc)
run 2 "a base without BenchmarkRun is refused" "has no BenchmarkRun in internal/bench to profile" \
    stc gainer "$tmp/fastchess" "$tmp/book.pgn" ancient "$tmp/out"
echo 120 > "$FAKE_LOADS"
run 2 "a machine that stays busy is refused" "machine: still busy after 600 s" $(stc)
holds "a busy machine plays no game" '! grep -qx -- -engine "$FAKE_LOG"'
echo 0 > "$FAKE_LOADS"

run 0 "relative paths are accepted" "^sprt STC gainer: PASS$" stc gainer ../fastchess ../book.pgn main~1 ../out
argument "a relative book path is made absolute" "file=$tmp/book.pgn"
argument "a relative output directory is made absolute" "file=$tmp/out/sprt.pgn"

echo "python3 lichess-bot.py -v" > "$FAKE_PS"
export FAKE_CORES=6
run 0 "with the bot running, the games are played unpinned, however many cores there are" "^sprt STC gainer: PASS$" \
    $(stc)
holds "games beside the bot are not pinned" '! grep -Fxq -- -use-affinity "$FAKE_LOG"'
case $(uname -s) in
    Darwin) ;;
    *) holds "the placement says the games are unpinned because the bot is running" 'grep -Fxq "placement: unpinned, \
since the Lichess bot is running; games are pinned only with the bot stopped" "$tmp/output"' ;;
esac
unset FAKE_CORES
echo "/bin/sh sprt.sh" > "$FAKE_PS"
FAKE_PS_LATE="python3 lichess-bot.py -v" run 0 "a bot started during the games still passes" "^sprt STC gainer: PASS$" $(stc)
holds "a bot started during the games is stopped at the start" 'grep -Fxq "lichess-bot at the start: stopped" "$tmp/output"'
holds "a bot started during the games is running at the end" 'grep -Fxq "lichess-bot at the end: running" "$tmp/output"'
FAKE_PS_FAIL=1 run 0 "an unlisted process table still passes" "^sprt STC gainer: PASS$" $(stc)
holds "an unlisted process table records the bot as unknown" 'grep -Fxq "lichess-bot at the end: unknown" "$tmp/output"'

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
