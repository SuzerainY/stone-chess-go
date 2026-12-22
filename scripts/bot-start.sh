#!/bin/sh
# Starts lichess-bot with Stone and the Lichess token from Infisical (README, "Playing on Lichess"). Usage: [INFISICAL=<cli>] bot-start.sh <lichess-bot-dir> <stone> <bench-nodes> <infisical-project-id>

set -f

template="$(dirname -- "$0")/bot-config.yml"
run_name=stone-chess
engine_name=stone.exe
infisical=${INFISICAL:-infisical}

usage() {
    echo "usage: bot-start.sh <lichess-bot-dir> <stone> <bench-nodes> <infisical-project-id>" >&2
    exit 2
}

venv_python() {
    for candidate in "$1/venv/bin/python" "$1/venv/Scripts/python.exe"; do
        [ -x "$candidate" ] && echo "$candidate" && return 0
    done
    return 1
}

bench_nodes() {
    "$1" bench | awk '/ nodes / { n = $1 } END { print n }'
}

infisical_runs() {
    "$infisical" --version 2> /dev/null | grep -q '^infisical version '
}

[ $# -eq 4 ] || usage
lichess_bot=$1
stone=$2
bench=$3
project=$4

case $bench in
    '' | *[!0-9]*) usage ;;
esac
[ -n "$project" ] && [ -f "$lichess_bot/lichess-bot.py" ] && [ -x "$stone" ] && [ -f "$template" ] || usage
lichess_bot=$(CDPATH= cd -- "$lichess_bot" && pwd) || exit 2
python=$(venv_python "$lichess_bot") || usage
if ! infisical_runs; then
    echo "bot-start: '$infisical --version' does not run; set INFISICAL to the Infisical CLI (README)" >&2
    exit 1
fi

run="$lichess_bot/$run_name"
mkdir -p "$run/engine" || exit 1
if ! mkdir "$run/lock" 2> /dev/null; then
    echo "bot-start: $run/lock exists: a bot is running, or one crashed. Remove it only if none runs." >&2
    exit 1
fi
trap 'rmdir "$run/lock"' EXIT
trap ':' INT

cp "$stone" "$run/engine/$engine_name" && cp "$template" "$run/config.yml" || exit 1
nodes=$(bench_nodes "$run/engine/$engine_name")
if [ "$nodes" != "$bench" ]; then
    echo "bot-start: the engine's bench is '$nodes' nodes, want $bench; not starting" >&2
    exit 1
fi

cd "$run" || exit 1
echo "bot-start: bench $nodes; running in $run. Ctrl-C once finishes the game in progress, then stops."
PYTHONIOENCODING=utf-8 "$infisical" run --projectId "$project" --env prod --silent -- \
    "$python" "$lichess_bot/lichess-bot.py" --config config.yml --logfile lichess-bot.log
