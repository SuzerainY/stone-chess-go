#!/bin/sh
# Plays the reference-engine gauntlet with fastchess, one block per anchor, keeping the valid blocks of anchors already played, and prints the CCRL Blitz estimate (CONTRIBUTING.md section 4). Usage: gauntlet.sh [--release] --size routine|exit [--only <slug>[,<slug>...]] <fastchess> <book.pgn> <engines.tsv> <stone-ref> <run-dir>

set -f

routine_pairs=125
exit_pairs=200
tc=75+0.6
concurrency=7
seed=2700
sample_seconds=60
tool_names='^(python[0-9.]*|go|golangci-lint|compile|link|.*\.test)$'
normalise='function norm(p) {
    p = tolower(p)
    sub(/\.exe$/, "", p)
    return p
}
function base(p) { sub(/.*\//, "", p); return p }'
scripts=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$scripts/worktree-build.sh"
. "$scripts/machine.sh"

usage() {
    echo "usage: gauntlet.sh [--release] --size routine|exit [--only <slug>[,<slug>...]] <fastchess> <book.pgn> <engines.tsv> <stone-ref> <run-dir>" >&2
    exit 2
}

refuse() {
    echo "gauntlet: $1" >&2
    exit 2
}

now() {
    date -u +%Y-%m-%dT%H:%M:%SZ
}

command_path() {
    sed -n 's/^cmd=//p' "$1" | native_paths
}

engine_folder() {
    awk "$normalise"'
        { dir = norm($0); sub(/\/[^\/]*$/, "", dir) }
        NR == 1 { common = dir }
        { while (index(dir "/", common "/") != 1) if (!sub(/\/[^\/]*$/, "", common)) break }
        END { print common }' "$run/build/anchor-paths.txt"
}

classify() {
    processes | MODE=$1 STONE=$stone_path ANCHOR=$2 FASTCHESS=$fastchess FOLDER=$folder ENGINES=$engine_names \
        TOOLS=$tool_names awk "$normalise"'
        BEGIN {
            mode = ENVIRON["MODE"]; stone = norm(ENVIRON["STONE"]); anchor = norm(ENVIRON["ANCHOR"])
            fastchess = base(norm(ENVIRON["FASTCHESS"])); folder = ENVIRON["FOLDER"] "/"
            engines = ENVIRON["ENGINES"]; tools = ENVIRON["TOOLS"]
        }
        NR == FNR { anchor_names[base(norm($0))] = 1; next }
        $0 != "" { listed = 1 }
        {
            path = norm($0); lower = base(path); name = $0; sub(/.*\//, "", name)
            if (path == stone) { if (mode == "check") print "stone", name; next }
            if (path == anchor) { if (mode == "check") print "anchor", name; next }
            if (mode == "sample" && lower == fastchess && !own_fastchess) { own_fastchess = 1; next }
            if ((lower in anchor_names) || lower ~ engines || index(path, folder) == 1) print "engines", name
            else if (lower ~ tools) print "tools", name
        }
        END { if (!listed) print "unwatched" }' "$run/build/anchor-paths.txt" -
}

observe() {
    classify "$@" | sort -u | awk '
        { names[$1] = names[$1] " " substr($0, length($1) + 2) }
        END {
            if ("unwatched" in names) { print "unwatched"; exit }
            n = split("stone anchor engines tools", order, " ")
            for (i = 1; i <= n; i++)
                if (order[i] in names) seen = seen (seen == "" ? "" : "; ") order[i] ":" names[order[i]]
            print (seen == "" ? "idle" : seen)
        }'
}

sampling() {
    [ ! -e "$stop" ] && kill -0 "$$" 2> /dev/null
}

sample_machine() {
    while :; do
        echo "sample $(now): $(observe sample "$2")" >> "$1"
        tick=0
        while [ "$tick" -lt "$sample_seconds" ] && sampling; do
            sleep 1
            tick=$((tick + 1))
        done
        sampling || return 0
    done
}

stop_sampling() {
    touch "$stop"
    wait "$1"
}

not_idle() {
    case $1 in
        unwatched) echo "gauntlet: no processes were listed, so the machine could not be watched; block $2 and the" \
            "rest were not started" ;;
        *stone:*) echo "gauntlet: the run's own Stone is still running ($1): did Stone not exit on quit?" \
            "Block $2 and the rest were not started; if this happens again, fix Stone" ;;
        *anchor:*) echo "gauntlet: block $2's own anchor is already running ($1), left by an earlier" \
            "block that did not exit on quit or by a killed run. Block $2 and the rest were not started" ;;
        *) echo "gauntlet: the machine is not idle ($1); block $2 and the rest were not started" ;;
    esac
}

fresh_mode() {
    profile_source=$wb_profile_length
    profile_seconds=$wb_profile_seconds
    build_profile=$stone_profile
}

release_mode() {
    profile_source="the committed cmd/stone/default.pgo"
    profile_seconds=committed
    build_profile=
}

fresh_profile() {
    profile_ref "$stone_commit" "$run/build/src-profile" "$run/build/recording.pgo" &&
        echo "$(basename -- "$stone_profile"): $profile_source at $idle_busy_cores busy cores, recorded $(now)" \
            > "$profile_note"
}

release_profile() {
    git cat-file -e "$stone_commit:cmd/stone/default.pgo" 2> /dev/null || {
        echo "gauntlet: $(git rev-parse --short=12 "$stone_commit") has no committed cmd/stone/default.pgo," \
            "so it has no shipped build" >&2
        return 1
    }
    git show "$stone_commit:cmd/stone/default.pgo" > "$run/build/recording.pgo" &&
        echo "$(basename -- "$stone_profile"): $profile_source, as shipped" > "$profile_note"
}

recorded_source() {
    awk '{ sub(/^[^:]*: /, ""); sub(/( at |, ).*/, ""); print; exit }' "$profile_note" 2> /dev/null
}

keep_stone_profile() {
    recorded=$(recorded_source)
    resume="resume the run as it started, with or without --release and with its PGO_SECONDS"
    [ "$recorded" = "$profile_source" ] ||
        refuse "$profile_note records ${recorded:-no profile}, not $profile_source; $resume"
}

record_stone_profile() {
    if [ -f "$stone_profile" ]; then
        keep_stone_profile
        return
    fi
    "${mode}_profile" && mv "$run/build/recording.pgo" "$stone_profile"
}

identity() {
    printf 'stone %s\nbench %s\nstone-sha256 %s\nprofile-sha256 %s\nprofile-seconds %s\n' \
        "$stone_commit" "$bench" "$(sha256_of "$stone")" "$(sha256_of "$stone_profile")" "$profile_seconds"
    printf 'stone-row-sha256 %s\nbook-sha256 %s\nfastchess-sha256 %s\n' \
        "$(row 2 | sha256_of -)" "$(sha256_of "$book")" "$(sha256_of "$fastchess")"
    printf 'size %s, %s pairs per anchor\ntc %s\nconcurrency %s\nplacement %s\nseed %s\n' \
        "$size" "$pairs" "$tc" "$concurrency" "$placement_mode" "$seed"
}

row() {
    sed -n "${1}p" "$engines" | tr -d '\r'
}

anchor_row() {
    row "$(($(grep -nFx "$1" "$run/slugs.txt" | cut -d : -f 1) + 2))"
}

played_slugs() {
    find "$run" -mindepth 2 -maxdepth 2 -name identity.txt ! -path "$run/build/*" | sed 's#/identity.txt$##; s#.*/##' |
        sort
}

check_identities() {
    for slug in $(played_slugs); do
        if ! cmp -s "$run/$slug/identity.txt" "$run/build/identity.txt"; then
            echo "gauntlet: block $slug was played with a different identity; a run cannot change after it starts:" >&2
            diff "$run/$slug/identity.txt" "$run/build/identity.txt" >&2
            exit 2
        fi
        grep -Fxq "$slug" "$run/slugs.txt" ||
            refuse "block $slug was played, but its anchor is not in the engine list; a played anchor stays in the list"
        if ! anchor_row "$slug" | cmp -s "$run/$slug/anchor.txt" -; then
            echo "gauntlet: block $slug was played with another row for its anchor; a played anchor's row cannot" \
                "change:" >&2
            anchor_row "$slug" | diff "$run/$slug/anchor.txt" - >&2
            exit 2
        fi
    done
}

selected_slugs() {
    if [ -z "$only_given" ]; then
        cat "$run/slugs.txt"
        return
    fi
    echo "$only" | tr ',' '\n' | grep -v '^$' | awk '!seen[$0]++'
}

check_selection() {
    [ -n "$(selected_slugs)" ] || usage
    for slug in $(selected_slugs); do
        grep -Fxq "$slug" "$run/slugs.txt" ||
            refuse "--only names $slug, which is not an anchor; the anchors are: $(tr '\n' ' ' < "$run/slugs.txt")"
    done
}

state_of() {
    awk -v slug="$1" '$1 == slug { print $2 }' "$run/build/blocks.txt"
}

refuse_stone_faults() {
    faulted=$(awk '$2 == "stone-fault" { print $1 }' "$run/build/blocks.txt" | tr '\n' ' ' | sed 's/ $//')
    [ -z "$faulted" ] && return
    "$tool" estimate "$engines" "$run"
    refuse "Stone faulted in block(s) $faulted: fix Stone and start a new run directory; this run cannot be replayed"
}

play() {
    block=$1
    dir="$run/$block"
    if [ -e "$dir" ]; then
        mkdir -p "$run/replaced" && mv "$dir" "$run/replaced/$block-$(date -u +%Y%m%dT%H%M%SZ)" || return 1
    fi
    mkdir -p "$dir" && cp "$run/build/identity.txt" "$dir/identity.txt" && anchor_row "$block" > "$dir/anchor.txt" ||
        return 1
    anchor_path=$(command_path "$run/args/anchor-$block.args")
    printf 'start %s\nat start: %s\n' "$(now)" "$(observe check "$anchor_path")" > "$dir/block.txt"
    echo "placement: $placement" > "$dir/speed.txt"
    rm -f "$stop"
    sample_machine "$dir/block.txt" "$anchor_path" &
    sampler=$!
    set --
    for file in "$run/args/stone.args" "$run/args/anchor-$block.args"; do
        while IFS= read -r arg; do
            set -- "$@" "$arg"
        done < "$file"
    done
    {
        "$fastchess" "$@" -each proto=uci tc="$tc" -openings file="$book" format=pgn order=random -srand "$seed" \
            -games 2 -rounds "$pairs" -concurrency "$concurrency" $placement_flag -recover \
            -pgnout file="$dir/games.pgn" append=false -events file="$dir/events.ndjson" \
            -config outname="$dir/config.json" -log file="$dir/fastchess.log" level=warn append=false
        echo $? > "$dir/fastchess-status"
    } 2>&1 | tee "$dir/fastchess.txt"
    stop_sampling "$sampler"
    printf 'end %s\nat end: %s\nfastchess exit %s\n' "$(now)" "$(observe check "$anchor_path")" \
        "$(cat "$dir/fastchess-status")" >> "$dir/block.txt"
    sh "$scripts/match-nps.sh" "$dir/events.ndjson" >> "$dir/speed.txt"
    cat "$dir/speed.txt"
}

placed_as_run() {
    if ! place_games "$concurrency" "$(bot_state)"; then
        echo "gauntlet: $placement; block $1 and the rest were not started"
        return 1
    fi
    [ "$placement_mode" = "$run_placement" ] && return
    echo "gauntlet: block $1 would be played $placement_mode ($placement), but this run's blocks are played" \
        "$run_placement; block $1 and the rest were not started"
    return 1
}

play_selected() {
    for slug in $(selected_slugs); do
        if [ "$(state_of "$slug")" = valid ]; then
            echo "gauntlet: block $slug is valid; skipped"
            continue
        fi
        seen=$(observe check "$(command_path "$run/args/anchor-$slug.args")")
        if [ "$seen" != idle ]; then
            not_idle "$seen" "$slug"
            return
        fi
        placed_as_run "$slug" || return
        echo "gauntlet: playing block $slug, $pairs pairs at $tc"
        play "$slug" || refuse "could not set up block $slug"
        [ -z "$interrupted" ] || return
    done
}

size=
only=
only_given=
mode=fresh
while [ $# -gt 0 ]; do
    case $1 in
        --release) mode=release; shift ;;
        --size) [ $# -ge 2 ] || usage; size=$2; shift 2 ;;
        --only) [ $# -ge 2 ] || usage; only=$2; only_given=1; shift 2 ;;
        -*) usage ;;
        *) break ;;
    esac
done
[ $# -eq 5 ] || usage
case $size in
    routine) pairs=$routine_pairs ;;
    exit) pairs=$exit_pairs ;;
    *) usage ;;
esac
fastchess=$1
book=$2
engines=$3
ref=$4
run=$5
[ -x "$fastchess" ] && [ -f "$book" ] && [ -f "$engines" ] || usage

git rev-parse --show-toplevel > /dev/null 2>&1 || refuse "run it inside the repository"
stone_commit=$(git rev-parse --verify --quiet "$ref^{commit}") || refuse "$ref names no commit"
tool_commit=$(git rev-parse --verify HEAD) || refuse "HEAD names no commit"
mkdir -p "$run/build" || exit 2
fastchess=$(absolute "$fastchess") && book=$(absolute "$book") && engines=$(absolute "$engines") &&
    run=$(absolute_dir "$run") || exit 2
exe=$(go env GOEXE) || refuse "go is not on PATH"
stone="$run/build/stone-$(git rev-parse --short=12 "$stone_commit")$exe"
stone_profile="$run/build/stone-$(git rev-parse --short=12 "$stone_commit").pgo"
profile_note="$stone_profile.txt"
"${mode}_mode"
tool="$run/build/gauntlet-$(git rev-parse --short=12 "$tool_commit")$exe"

record_stone_profile || refuse "Stone's PGO profile could not be recorded; no game was played"
build_ref_with_profile "$stone_commit" ./cmd/stone "$stone" "$run/build/src-stone" "$build_profile" ||
    refuse "the Stone build failed"
build_ref "$tool_commit" ./cmd/gauntlet "$tool" "$run/build/src-gauntlet" || refuse "the gauntlet tool build failed"
bench=$(bench_nodes "$stone")
echo "stone $(git rev-parse --short=12 "$stone_commit") bench $bench"
echo "PGO profile $(cat "$profile_note")"

"$tool" prepare "$engines" "$stone" "$run/args" > "$run/slugs.txt" || refuse "gauntlet prepare failed; no game was played"
for slug in $(cat "$run/slugs.txt"); do
    command_path "$run/args/anchor-$slug.args"
done > "$run/build/anchor-paths.txt"
folder=$(engine_folder)
case $folder in
    */?*) ;;
    *) refuse "the anchors share no folder below the root; keep them in one folder, where any engine counts as busy" ;;
esac
stone_path=$(command_path "$run/args/stone.args")
stop="$run/build/sampler.stop"
check_selection
place_games "$concurrency" "$(bot_state)" || refuse "$placement; no game was played"
run_placement=$placement_mode
identity > "$run/build/identity.txt"
check_identities
"$tool" blocks "$engines" "$run" > "$run/build/blocks.txt" || refuse "gauntlet blocks failed"
refuse_stone_faults

interrupted=
trap 'interrupted=1' INT
play_selected
trap - INT

list=$(sha256_of "$engines" | cut -c 1-12)
mkdir -p "$run/estimates" && cp "$engines" "$run/estimates/$list.tsv" || refuse "could not keep a copy of the engine list"
"$tool" estimate "$engines" "$run" | tee "$run/estimates/$list.txt"
cp "$run/estimates/$list.txt" "$run/estimate.txt"
grep -qx PASS "$run/estimate.txt"
