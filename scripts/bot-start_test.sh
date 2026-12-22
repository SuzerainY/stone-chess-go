#!/bin/sh
# Runs bot-start.sh against fake infisical, lichess-bot and Stone, and checks the lichess-bot template's settings. Usage: bot-start_test.sh

scripts="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
script="$scripts/bot-start.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
FAKE_LOG="$tmp/calls"
export FAKE_LOG

mkdir -p "$tmp/bin" "$tmp/lichess-bot/venv/bin" "$tmp/windows-bot/venv/Scripts"

cat > "$tmp/bin/infisical" <<'EOF'
#!/bin/sh
if [ "$1" = --version ]; then
    echo "infisical version 0.0.0-fake"
    exit 0
fi
printf 'infisical %s\n' "$@" >> "$FAKE_LOG"
SCRIPT_PID=$PPID
export SCRIPT_PID
while [ "$1" != -- ]; do
    shift
done
shift
LICHESS_BOT_TOKEN=fake-token "$@"
EOF

cat > "$tmp/lichess-bot/venv/bin/python" <<'EOF'
#!/bin/sh
printf 'python %s\n' "$@" >> "$FAKE_LOG"
echo "cwd $(pwd)" >> "$FAKE_LOG"
echo "token ${LICHESS_BOT_TOKEN:+set}" >> "$FAKE_LOG"
echo "console ${PYTHONIOENCODING:-unset}" >> "$FAKE_LOG"
[ -d lock ] && echo "lock held" >> "$FAKE_LOG"
if [ -n "$FAKE_INTERRUPT" ]; then
    kill -INT "$SCRIPT_PID"
    sleep 1
    echo "outlived the interrupt" >> "$FAKE_LOG"
fi
exit "${FAKE_BOT_STATUS:-0}"
EOF
cp "$tmp/lichess-bot/venv/bin/python" "$tmp/windows-bot/venv/Scripts/python.exe"

cat > "$tmp/stone" <<'EOF'
#!/bin/sh
echo "1234 nodes 5678 nps"
EOF

: > "$tmp/lichess-bot/lichess-bot.py"
: > "$tmp/windows-bot/lichess-bot.py"
chmod +x "$tmp/bin/infisical" "$tmp/lichess-bot/venv/bin/python" "$tmp/windows-bot/venv/Scripts/python.exe" "$tmp/stone"

mkdir "$tmp/cli"
: > "$tmp/cli/placeholder"
cat > "$tmp/cli/infisical.exe" <<EOF
#!/bin/sh
echo alternate >> "\$FAKE_LOG"
exec "$tmp/bin/infisical" "\$@"
EOF
chmod +x "$tmp/cli/placeholder" "$tmp/cli/infisical.exe"
PATH="$tmp/bin:$PATH"
run_dir="$tmp/lichess-bot/stone-chess"

run() {
    want="$1"
    name="$2"
    pattern="$3"
    shift 3
    : > "$FAKE_LOG"
    sh "$script" "$@" > "$tmp/output" 2>&1
    got=$?
    if [ "$got" -eq "$want" ] && grep -Eq -- "$pattern" "$tmp/output"; then
        echo "ok   $name"
    else
        echo "FAIL $name: exit $got, want $want with output matching: $pattern"
        sed 's/^/     /' "$tmp/output"
        failures=$((failures + 1))
    fi
}

called() {
    if grep -Fxq -- "$2" "$FAKE_LOG"; then
        echo "ok   $1"
    else
        echo "FAIL $1: no call line \"$2\""
        sed 's/^/     /' "$FAKE_LOG"
        failures=$((failures + 1))
    fi
}

sequence() {
    grep "^$2 " "$FAKE_LOG" | sed "s/^$2 //" > "$tmp/got-args"
    if diff - "$tmp/got-args" > "$tmp/args-diff"; then
        echo "ok   $1"
    else
        echo "FAIL $1 (< want, > got)"
        sed 's/^/     /' "$tmp/args-diff"
        failures=$((failures + 1))
    fi
}

holds() {
    name="$1"
    shift
    if "$@"; then
        echo "ok   $name"
    else
        echo "FAIL $name"
        failures=$((failures + 1))
    fi
}

flatten() {
    awk '
        /^[ ]*(#|$)/ { next }
        {
            match($0, /^ */)
            depth = RLENGTH / 2
            line = substr($0, RLENGTH + 1)
            if (line ~ /^- /) { print path[depth - 1] "[]=" substr(line, 3); next }
            key = line
            sub(/:.*/, "", key)
            path[depth] = depth ? path[depth - 1] "." key : key
            value = substr(line, length(key) + 2)
            sub(/^ /, "", value)
            if (value != "") print path[depth] "=" value
        }
    ' "$1"
}

cat > "$tmp/want-config" <<'EOF'
token=""
url="https://lichess.org/"
engine.dir="engine"
engine.name="stone.exe"
engine.working_dir=""
engine.protocol="uci"
engine.ponder=false
engine.polyglot.enabled=false
engine.draw_or_resign.resign_enabled=false
engine.draw_or_resign.resign_for_egtb_minus_two=false
engine.draw_or_resign.offer_draw_enabled=false
engine.draw_or_resign.offer_draw_for_egtb_zero=false
engine.online_moves.chessdb_book.enabled=false
engine.online_moves.lichess_cloud_analysis.enabled=false
engine.online_moves.lichess_opening_explorer.enabled=false
engine.online_moves.online_egtb.enabled=false
engine.lichess_bot_tbs.syzygy.enabled=false
engine.lichess_bot_tbs.gaviota.enabled=false
engine.uci_options.Move Overhead=300
engine.silence_stderr=false
abort_time=30
fake_think_time=false
rate_limiting_delay=0
move_overhead=0
max_takebacks_accepted=0
quit_after_all_games_finish=true
pgn_directory="games"
pgn_file_grouping="game"
correspondence.ponder=false
challenge.concurrency=1
challenge.games_reserved_for_humans=0
challenge.sort_by="best"
challenge.preference="none"
challenge.accept_bot=true
challenge.only_bot=false
challenge.recent_bot_challenge_age=86400
challenge.max_recent_bot_challenges=1
challenge.min_base=180
challenge.max_base=900
challenge.min_increment=0
challenge.max_increment=10
challenge.variants[]=standard
challenge.time_controls[]=blitz
challenge.time_controls[]=rapid
challenge.modes[]=casual
challenge.modes[]=rated
matchmaking.allow_matchmaking=true
matchmaking.allow_during_games=false
matchmaking.challenge_timeout=5
matchmaking.challenge_variant="standard"
matchmaking.challenge_mode="rated"
matchmaking.challenge_initial_time[]=180
matchmaking.challenge_increment[]=2
matchmaking.opponent_min_rating=1500
matchmaking.opponent_max_rating=2000
matchmaking.opponent_rating_difference=250
matchmaking.rating_preference="none"
matchmaking.challenge_filter="coarse"
matchmaking.overrides.blitz_5_3.challenge_initial_time[]=300
matchmaking.overrides.blitz_5_3.challenge_increment[]=3
matchmaking.overrides.rapid_10_5.challenge_initial_time[]=600
matchmaking.overrides.rapid_10_5.challenge_increment[]=5
EOF

flatten "$scripts/bot-config.yml" > "$tmp/got-config"
if diff "$tmp/want-config" "$tmp/got-config" > "$tmp/config-diff"; then
    echo "ok   the template holds exactly the roadmap's settings"
else
    echo "FAIL the template differs from the roadmap's settings (< want, > got)"
    sed 's/^/     /' "$tmp/config-diff"
    failures=$((failures + 1))
fi

run 2 "no arguments print usage" "usage"
run 2 "a non-numeric bench prints usage" "usage" "$tmp/lichess-bot" "$tmp/stone" 12a4 project
run 2 "an empty project prints usage" "usage" "$tmp/lichess-bot" "$tmp/stone" 1234 ""
run 2 "a directory without lichess-bot.py prints usage" "usage" "$tmp" "$tmp/stone" 1234 project
run 2 "a missing engine prints usage" "usage" "$tmp/lichess-bot" "$tmp/absent" 1234 project

run 1 "a different bench refuses to start" "bench is '1234' nodes, want 1235; not starting" \
    "$tmp/lichess-bot" "$tmp/stone" 1235 project
holds "lichess-bot is not started on a bench mismatch" test ! -s "$FAKE_LOG"
holds "a refused start releases the lock" test ! -d "$run_dir/lock"

run 0 "a matching bench starts lichess-bot" "bench 1234" "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
sequence "infisical runs the venv's python on lichess-bot with the prod secrets of the project" infisical <<EOF
run
--projectId
project-id
--env
prod
--silent
--
$tmp/lichess-bot/venv/bin/python
$tmp/lichess-bot/lichess-bot.py
--config
config.yml
--logfile
lichess-bot.log
EOF
sequence "lichess-bot gets its script, the copied config and the log file" python <<EOF
$tmp/lichess-bot/lichess-bot.py
--config
config.yml
--logfile
lichess-bot.log
EOF
called "lichess-bot runs in the run directory" "cwd $run_dir"
called "the token reaches lichess-bot through infisical" "token set"
called "lichess-bot writes its console in UTF-8" "console utf-8"
called "the lock is held while lichess-bot runs" "lock held"
holds "the config is the template" cmp -s "$scripts/bot-config.yml" "$run_dir/config.yml"
holds "the engine is copied beside the config" cmp -s "$tmp/stone" "$run_dir/engine/stone.exe"
holds "the lock is released after lichess-bot exits" test ! -d "$run_dir/lock"
holds "the token is never written to the run directory" test -z "$(grep -rl fake-token "$run_dir")"

mkdir "$run_dir/lock"
run 1 "a held lock refuses a second bot" "lock exists" "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
holds "a second bot does not start lichess-bot" test ! -s "$FAKE_LOG"
holds "a second bot leaves the first bot's lock" test -d "$run_dir/lock"
rmdir "$run_dir/lock"

PYTHONIOENCODING=cp1252 run 0 "a caller's console encoding still starts lichess-bot" "bench 1234" \
    "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
called "lichess-bot writes its console in UTF-8 whatever the caller's setting" "console utf-8"

FAKE_BOT_STATUS=3 run 3 "lichess-bot's exit status is returned" "bench 1234" "$tmp/lichess-bot" "$tmp/stone" 1234 project-id

FAKE_INTERRUPT=1 run 0 "an interrupt lets lichess-bot finish" "bench 1234" "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
called "lichess-bot outlives the interrupt" "outlived the interrupt"
holds "the lock is released after an interrupted bot exits" test ! -d "$run_dir/lock"

export INFISICAL="$tmp/cli/placeholder"
run 1 "an Infisical CLI that does not run refuses to start" "placeholder --version' does not run" \
    "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
holds "lichess-bot is not started without a working Infisical CLI" test ! -s "$FAKE_LOG"
holds "no lock is taken without a working Infisical CLI" test ! -d "$run_dir/lock"
export INFISICAL="$tmp/cli/infisical.exe"
run 0 "INFISICAL names the Infisical CLI" "bench 1234" "$tmp/lichess-bot" "$tmp/stone" 1234 project-id
called "the named CLI runs lichess-bot" "alternate"
unset INFISICAL

run 0 "a Windows venv's python is used" "bench 1234" "$tmp/windows-bot" "$tmp/stone" 1234 project-id
called "the Windows python is passed to infisical" "infisical $tmp/windows-bot/venv/Scripts/python.exe"

: > "$FAKE_LOG"
(cd "$tmp" && sh "$script" lichess-bot stone 1234 project-id) > "$tmp/output" 2>&1
holds "relative paths are made absolute" grep -Fxq "python $tmp/lichess-bot/lichess-bot.py" "$FAKE_LOG"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
