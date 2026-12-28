# Sourced by the speed and match scripts: names the platform, pins the shell and its children to one logical CPU, places a match's games one per physical core, describes the machine, lists the engines and the Lichess bot running, and waits for the machine to be idle.

case $(uname -s) in
    Linux) platform=linux ;;
    Darwin) platform=macos ;;
    MINGW* | MSYS* | CYGWIN*) platform=windows ;;
    *) platform=other ;;
esac
proc_stat=${MACHINE_STAT:-/proc/stat}
idle_limit_cores=0.5
idle_sample_seconds=10
idle_samples_needed=2
idle_wait_seconds=600
engine_names='^(fastchess|cutechess-cli|c-chess-cli|stockfish.*|stone.*|gamereview.*)$'
bot_name=lichess-bot

pin_to_core() {
    case $platform in
        linux)
            taskset -cp "$1" $$ > /dev/null && echo "logical CPU $1 (taskset)" && return
            ;;
        windows)
            powershell.exe -NoProfile -Command \
                "(Get-Process -Id $(cat /proc/$$/winpid)).ProcessorAffinity = $((1 << $1))" < /dev/null \
                && echo "logical CPU $1 (ProcessorAffinity)" && return
            ;;
        macos | other) ;;
    esac
    echo "not pinned"
}

is_positive() {
    case $1 in '' | 0* | *[!0-9]*) return 1 ;; esac
}

physical_cores() {
    pc_count=$(reported_cores) && is_positive "$pc_count" && echo "$pc_count"
}

reported_cores() {
    case $platform in
        linux) lscpu -p=CORE,SOCKET | awk '!/^#/ && !seen[$0]++ { n++ } END { if (n) print n; else exit 1 }' ;;
        windows)
            powershell.exe -NoProfile -Command \
                "(Get-CimInstance Win32_Processor | Measure-Object -Property NumberOfCores -Sum).Sum" < /dev/null |
                tr -d '\r'
            ;;
        macos | other) return 1 ;;
    esac
}

place_games() {
    placement_mode=unpinned placement_flag=
    case $platform in
        linux | windows) ;;
        macos | other)
            placement="unpinned, since fastchess can't pin on $platform"
            return
            ;;
    esac
    if [ "$2" != stopped ]; then
        placement="unpinned, since the Lichess bot is $2; games are pinned only with the bot stopped"
        return
    fi
    pg_cores=$(physical_cores) || {
        placement="the physical cores could not be counted, so the games can't be pinned"
        return 1
    }
    if [ "$1" -gt "$pg_cores" ]; then
        placement="concurrency $1 needs a physical core per game, and there are $pg_cores"
        return 1
    fi
    placement_mode=pinned placement_flag=-use-affinity
    placement="one game per physical core (fastchess -use-affinity), $1 of $pg_cores cores"
}

cpu_name() {
    case $platform in
        linux) sed -n 's/^model name[[:space:]]*: //p' /proc/cpuinfo | head -n 1 ;;
        macos) sysctl -n machdep.cpu.brand_string ;;
        windows) powershell.exe -NoProfile -Command "(Get-CimInstance Win32_Processor).Name" < /dev/null | tr -d '\r' ;;
        other) uname -m ;;
    esac
}

os_build() {
    case $platform in
        linux | other) uname -sr ;;
        macos) echo "macOS $(sw_vers -productVersion)" ;;
        windows) cmd //c ver | tr -d '\r' | sed '/^$/d' ;;
    esac
}

power_plan() {
    case $platform in
        linux) cat "/sys/devices/system/cpu/cpu$1/cpufreq/scaling_governor" 2> /dev/null || echo unknown ;;
        windows) powercfg //getactivescheme | tr -d '\r' | sed -n 's/.*(\(.*\)).*/\1/p' ;;
        macos | other) echo unknown ;;
    esac
}

cpu_times() {
    awk '/^cpu / { busy = 0; total = 0; for (i = 2; i <= NF && i <= 9; i++) total += $i
            idle = $5 + (NF >= 6 ? $6 : 0); busy = total - idle }
        /^cpu[0-9]/ { cpus++ }
        END { if (total > 0 && cpus > 0) print busy, total, cpus; else exit 1 }' "$proc_stat"
}

busy_cores() {
    if [ -r "$proc_stat" ]; then
        mc_before=$(cpu_times) && sleep "$1" && mc_after=$(cpu_times) || return 1
        echo "$mc_before $mc_after" | awk '$5 > $2 { printf "%.2f\n", $6 * ($4 - $1) / ($5 - $2); ok = 1 } END { exit !ok }'
        return
    fi
    case $platform in
        macos)
            top -l 2 -s "$1" -n 0 | awk -v cpus="$(sysctl -n hw.logicalcpu)" '
                /^CPU usage:/ { idle = $7; sub(/%/, "", idle); seen++ }
                END { if (seen == 2) printf "%.2f\n", cpus * (100 - idle) / 100; else exit 1 }'
            ;;
        linux | windows | other) return 1 ;;
    esac
}

below() {
    awk -v a="$1" -v b="$2" 'BEGIN { exit !(a < b) }'
}

processes() {
    if ps -W > /dev/null 2>&1; then
        listing=$(ps -W) && printf '%s\n' "$listing" |
            awk '{ sub(/\r$/, "") } NF { path = $NF; if (match($0, /[A-Za-z]:[\\\/]/)) path = substr($0, RSTART)
                else if (match($0, / \//)) path = substr($0, RSTART + 1)
                print path }' | native_paths
    else
        listing=$(ps -A -o args=) && printf '%s\n' "$listing" | awk '{ print $1 }'
    fi
}

native_paths() {
    if command -v cygpath > /dev/null 2>&1; then
        paths=$(cygpath -m -f -) && printf '%s\n' "$paths"
    else
        sed 's#\\#/#g'
    fi
}

process_lines() {
    if ps -W > /dev/null 2>&1; then
        ps -W
    else
        ps -A -o args=
    fi
}

bot_state() {
    mc_lines=$(process_lines) && [ -n "$mc_lines" ] || {
        echo unknown
        return 1
    }
    if printf '%s\n' "$mc_lines" | BOT=$bot_name awk 'index(tolower($0), ENVIRON["BOT"]) { found = 1 } END { exit !found }'; then
        echo running
    else
        echo stopped
    fi
}

running_engines() {
    mc_paths=$(processes) && [ -n "$mc_paths" ] && mc_bot=$(bot_state) || return 1
    {
        printf '%s\n' "$mc_paths" | ENGINES=$engine_names awk '
            { name = tolower($0); sub(/.*\//, "", name); sub(/\.exe$/, "", name) }
            name ~ ENVIRON["ENGINES"] { print name }'
        [ "$mc_bot" = stopped ] || echo "$bot_name"
    } | sort -u | awk '{ printf "%s%s", (NR > 1 ? " " : ""), $0 } END { if (NR) print "" }'
}

wait_until_idle() {
    mc_quiet=0
    mc_waited=0
    while [ "$mc_waited" -lt "$idle_wait_seconds" ]; do
        idle_busy_cores=$(busy_cores "$idle_sample_seconds") || {
            echo "machine: the busy CPU time could not be measured" >&2
            return 1
        }
        mc_waited=$((mc_waited + idle_sample_seconds))
        mc_quiet=$((mc_quiet + 1))
        below "$idle_busy_cores" "$idle_limit_cores" || mc_quiet=0
        [ "$mc_quiet" -lt "$idle_samples_needed" ] || return 0
    done
    echo "machine: still busy after $idle_wait_seconds s, $idle_busy_cores cores in use at the last sample;" \
        "wait for the machine to be idle, under $idle_limit_cores of a core in use, and run it again" >&2
    return 1
}
