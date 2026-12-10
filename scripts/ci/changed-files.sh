#!/bin/sh
# Prints the files a CI event changes, one per line, with a rename as its deletion and its addition. Usage: changed-files.sh <event> [<before>]

base=$(sh "$(dirname "$0")/base.sh" "$1" "$2") || exit 1
git diff --no-renames --name-only "$base" HEAD --
