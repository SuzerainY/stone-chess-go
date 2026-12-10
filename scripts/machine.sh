# Sourced by the speed scripts: names the platform, pins the shell and its children to one logical CPU, and describes the machine.

case $(uname -s) in
    Linux) platform=linux ;;
    Darwin) platform=macos ;;
    MINGW* | MSYS* | CYGWIN*) platform=windows ;;
    *) platform=other ;;
esac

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
