#!/bin/sh
# Prints the CI lane, docs or full, for the changes of a CI event (CONTRIBUTING.md section 9). Usage: lane.sh <event> [<before>]

event="$1"
before="$2"

full() {
    echo "$1" >&2
    echo full
    exit 0
}

in_docs_lane() {
    case "$1" in
        *.go | go.mod | */go.mod | go.sum | */go.sum | testdata/* | */testdata/*) return 1 ;;
        docs/* | .claude/*) return 0 ;;
        */*) return 1 ;;
        *.md) return 0 ;;
    esac
    return 1
}

changed=$(sh "$(dirname "$0")/changed-files.sh" "$event" "$before") || full "With no list of changed files, everything is checked."
[ -n "$changed" ] || full "No file changed."

while IFS= read -r path; do
    in_docs_lane "$path" || full "$path is outside the docs lane."
done << EOF
$changed
EOF

echo "Every changed file is documentation." >&2
echo docs
