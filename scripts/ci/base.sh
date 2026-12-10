#!/bin/sh
# Prints the commit a CI event's changes are measured against: a pull request's merge ref's first parent, or a push's before commit. Usage: base.sh <event> [<before>]

event="$1"
before="$2"

no_base() {
    echo "$1" >&2
    exit 1
}

case "$event" in
    pull_request)
        git rev-parse -q --verify HEAD^2 > /dev/null || no_base "HEAD is not the pull request's merge commit."
        git rev-parse --verify HEAD^1
        ;;
    push) git rev-parse -q --verify "$before^{commit}" || no_base "The push's before commit '$before' is not in the repository." ;;
    *) no_base "A $event run has no base commit." ;;
esac
