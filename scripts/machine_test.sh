#!/bin/sh
# Sources machine.sh with a fake CPU time file, sleep, top, ps, lscpu and powershell, and checks how it measures busy cores, counts physical cores, places a match's games, waits for an idle machine and finds running engines and the Lichess bot. Usage: machine_test.sh

helpers="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)/machine.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0
MACHINE_STAT="$tmp/stat"
FAKE_LOADS="$tmp/loads"
FAKE_LOG="$tmp/log"
FAKE_PS="$tmp/processes"
export MACHINE_STAT FAKE_LOADS FAKE_LOG FAKE_PS

mkdir -p "$tmp/bin" "$tmp/mac"
cat > "$tmp/bin/sleep" <<'EOF'
#!/bin/sh
echo "sleep $1" >> "$FAKE_LOG"
centicores=$(head -n 1 "$FAKE_LOADS")
if [ "$(wc -l < "$FAKE_LOADS")" -gt 1 ]; then
    tail -n +2 "$FAKE_LOADS" > "$FAKE_LOADS.next" && mv "$FAKE_LOADS.next" "$FAKE_LOADS"
fi
awk -v used="$centicores" -v s="$1" '/^cpu / { busy = $2; idle = $5 }
    END { printf "cpu %d 0 0 %d\n", busy + used * s, idle + 400 * s - used * s }' "$MACHINE_STAT" > "$MACHINE_STAT.next"
cat "$MACHINE_STAT.next" >> "$MACHINE_STAT"
EOF
cat > "$tmp/mac/uname" <<'EOF'
#!/bin/sh
echo Darwin
EOF
cat > "$tmp/mac/top" <<'EOF'
#!/bin/sh
echo "top $*" >> "$FAKE_LOG"
echo "CPU usage: 50.0% user, 30.0% sys, 20.0% idle"
echo "CPU usage: 15.0% user, 10.0% sys, 75.0% idle"
EOF
cat > "$tmp/mac/sysctl" <<'EOF'
#!/bin/sh
echo 8
EOF
cat > "$tmp/bin/ps" <<'EOF'
#!/bin/sh
[ -z "$FAKE_PS_FAIL" ] || exit 1
if [ "$1" = -W ]; then
    [ -n "$FAKE_PS_W" ] || exit 1
    printf '      PID    PPID    PGID     WINPID   TTY         UID    STIME COMMAND\r\n'
    while IFS= read -r line; do
        printf '     1234       0       0       5678  ?              0 10:00:00 %s\r\n' "$line"
    done < "$FAKE_PS"
    exit 0
fi
cat "$FAKE_PS"
EOF
cat > "$tmp/bin/cygpath" <<'EOF'
#!/bin/sh
sed 's#\\#/#g'
EOF
chmod +x "$tmp/bin/sleep" "$tmp/bin/ps" "$tmp/bin/cygpath" "$tmp/mac/uname" "$tmp/mac/top" "$tmp/mac/sysctl"
PATH="$tmp/bin:$PATH"

check() {
    if [ "$2" = "$3" ]; then
        echo "ok   $1"
    else
        echo "FAIL $1: got \"$2\", want \"$3\""
        failures=$((failures + 1))
    fi
}

machine() {
    printf '%s\n' "$1" > "$MACHINE_STAT"
    printf 'cpu%s 0 0 0 0\n' 0 1 2 3 >> "$MACHINE_STAT"
    printf '%s\n' $2 > "$FAKE_LOADS"
    : > "$FAKE_LOG"
}

sleeps() {
    grep -c '^sleep ' "$FAKE_LOG"
}

machine "cpu 100 0 0 900" 80
check "busy cores are the busy share of the CPU time, times the CPUs" "$(. "$helpers" && busy_cores 10)" 0.80
check "the sample lasts the seconds asked for" "$(cat "$FAKE_LOG")" "sleep 10"

machine "cpu 100 0 0 900" 0
check "an idle machine has no busy cores" "$(. "$helpers" && busy_cores 10)" 0.00

printf 'cpu 10 0 10 400 30 0 0 0 50 0\ncpu0 0\ncpu1 0\n' > "$MACHINE_STAT"
check "iowait counts as idle and guest time is not counted twice" \
    "$(. "$helpers" && sleep() { printf 'cpu 20 0 10 500 130 0 0 0 90 0\n' >> "$MACHINE_STAT"; } && busy_cores 1)" 0.10

printf 'cpu 1 0 0 1\ncpu0 0\n' > "$MACHINE_STAT"
check "a sample in which no time passed is not a measurement" \
    "$(. "$helpers" && sleep() { :; } && busy_cores 1 || echo failed)" failed

check "a machine with neither CPU times nor top can't be measured" \
    "$(MACHINE_STAT="$tmp/absent" && . "$helpers" && platform=linux && busy_cores 10 || echo failed)" failed

: > "$FAKE_LOG"
check "macOS reads the second sample of top, times the logical CPUs" \
    "$(PATH="$tmp/mac:$PATH" MACHINE_STAT="$tmp/absent" && . "$helpers" && busy_cores 10)" 2.00
check "top samples over the seconds asked for" "$(cat "$FAKE_LOG")" "top -l 2 -s 10 -n 0"

machine "cpu 100 0 0 900" 0
check "an idle machine is ready after two samples" "$(. "$helpers" && wait_until_idle && echo "$idle_busy_cores")" 0.00
check "each sample lasts 10 seconds" "$(sort -u "$FAKE_LOG")" "sleep 10"
check "two samples are taken" "$(sleeps)" 2

machine "cpu 100 0 0 900" "300 20 300 49 10"
check "a busy sample starts the count again" "$(. "$helpers" && wait_until_idle && echo "$idle_busy_cores")" 0.10
check "the wait ends at the second idle sample in a row" "$(sleeps)" 5

machine "cpu 100 0 0 900" 50
check "half a core in use is busy" "$(. "$helpers" && wait_until_idle 2> /dev/null || echo busy)" busy

machine "cpu 100 0 0 900" 120
check "a machine that stays busy is refused" "$(. "$helpers" && wait_until_idle 2>&1 > /dev/null)" \
    "machine: still busy after 600 s, 1.20 cores in use at the last sample; wait for the machine to be idle, under 0.5 of a core in use, and run it again"
check "the wait gives up after 10 minutes" "$(sleeps)" 60

check "a machine that can't be measured is refused" \
    "$(MACHINE_STAT="$tmp/absent" && . "$helpers" && platform=linux && wait_until_idle 2>&1 || echo refused)" \
    "machine: the busy CPU time could not be measured
refused"

listing() {
    printf '%s\n' "$@" > "$FAKE_PS"
}

listing "/usr/bin/bash" "/usr/bin/python3 /opt/lichess-bot/lichess-bot.py -v"
check "a bot found by its command line is running" "$(. "$helpers" && bot_state)" running
listing "/usr/bin/bash" "/usr/bin/python3 /opt/tools/other.py"
check "no bot in the listing is stopped" "$(. "$helpers" && bot_state)" stopped
check "a listing that fails leaves the bot unknown" "$(export FAKE_PS_FAIL=1 && . "$helpers" && bot_state || echo failed)" \
    "unknown
failed"
listing 'D:\Bots\LiChess-Bot\venv\Scripts\python.exe'
check "a bot found by its Windows path is running, in any case" "$(export FAKE_PS_W=1 && . "$helpers" && bot_state)" running

listing "/usr/bin/bash" "/opt/fastchess -engine cmd=stone" "/srv/out/stone-new bench" "/usr/bin/stockfish"
check "engines are named by their programs, sorted" "$(. "$helpers" && running_engines)" "fastchess stockfish stone-new"
listing "/usr/bin/bash" "/usr/bin/python3 lichess-bot.py" "/srv/engines/stone"
check "the bot is named beside its engine" "$(. "$helpers" && running_engines)" "lichess-bot stone"
listing 'C:\Engines\Stockfish.exe' 'C:\Windows\explorer.exe'
check "Windows programs are named without their case or extension" \
    "$(export FAKE_PS_W=1 && . "$helpers" && running_engines)" stockfish
listing "/usr/bin/bash" "/usr/bin/vim stone.go"
check "a quiet machine names nothing" "$(. "$helpers" && running_engines && echo listed)" listed
check "a listing that fails names nothing and fails" \
    "$(export FAKE_PS_FAIL=1 && . "$helpers" && running_engines || echo failed)" failed

FAKE_TOPOLOGY="$tmp/topology"
export FAKE_TOPOLOGY
cat > "$tmp/bin/lscpu" <<'EOF'
#!/bin/sh
[ "$1" = -p=CORE,SOCKET ] && [ -s "$FAKE_TOPOLOGY" ] || exit 1
echo "# The following is the parsable format"
cat "$FAKE_TOPOLOGY"
EOF
cat > "$tmp/bin/powershell.exe" <<'EOF'
#!/bin/sh
case $* in *Win32_Processor*) printf '%s\r\n' "$FAKE_CORES" ;; esac
EOF
chmod +x "$tmp/bin/lscpu" "$tmp/bin/powershell.exe"

topology() {
    printf '%s\n' "$@" > "$FAKE_TOPOLOGY"
}

topology 0,0 1,0 2,0 3,0 0,0 1,0 2,0 3,0
check "Linux counts a physical core once for both its logical CPUs" \
    "$(. "$helpers" && platform=linux && physical_cores)" 4
topology 0,0 1,0 0,1 1,1
check "Linux counts cores with the same number on two sockets apart" \
    "$(. "$helpers" && platform=linux && physical_cores)" 4
: > "$FAKE_TOPOLOGY"
check "Linux without lscpu can't count its cores" \
    "$(. "$helpers" && platform=linux && physical_cores || echo failed)" failed

export FAKE_CORES=8
check "Windows counts the physical cores of every processor" \
    "$(. "$helpers" && platform=windows && physical_cores)" 8
check "Windows can't count cores it isn't told" \
    "$(export FAKE_CORES= && . "$helpers" && platform=windows && physical_cores || echo failed)" failed
check "a count of no cores is no count" \
    "$(export FAKE_CORES=0 && . "$helpers" && platform=windows && physical_cores || echo failed)" failed
check "macOS doesn't count its cores, since its games aren't pinned" \
    "$(. "$helpers" && platform=macos && physical_cores || echo failed)" failed

placed() {
    . "$helpers" && platform=$1 && place_games "$2" "$3"
    echo "$? $placement_mode $placement_flag: $placement"
}

check "games with the bot stopped are pinned, and may fill every core" "$(placed windows 8 stopped)" \
    "0 pinned -use-affinity: one game per physical core (fastchess -use-affinity), 8 of 8 cores"
check "more games than physical cores are refused" "$(placed windows 9 stopped)" \
    "1 unpinned : concurrency 9 needs a physical core per game, and there are 8"
check "games beside a running bot are not pinned" "$(placed windows 6 running)" \
    "0 unpinned : unpinned, since the Lichess bot is running; games are pinned only with the bot stopped"
check "games beside a bot in an unknown state are not pinned" "$(placed windows 6 unknown)" \
    "0 unpinned : unpinned, since the Lichess bot is unknown; games are pinned only with the bot stopped"
check "games beside a running bot are not limited by the cores" "$(placed windows 9 running | cut -c1-10)" "0 unpinned"
check "macOS plays unpinned, since fastchess can't pin there" "$(placed macos 7 stopped)" \
    "0 unpinned : unpinned, since fastchess can't pin on macos"
check "pinning is refused when the cores can't be counted" "$(export FAKE_CORES= && placed windows 1 stopped)" \
    "1 unpinned : the physical cores could not be counted, so the games can't be pinned"
topology 0,0 1,0 0,0 1,0
check "Linux games with the bot stopped are pinned" "$(placed linux 2 stopped)" \
    "0 pinned -use-affinity: one game per physical core (fastchess -use-affinity), 2 of 2 cores"

if [ "$failures" -ne 0 ]; then
    echo "$failures case(s) failed"
    exit 1
fi
