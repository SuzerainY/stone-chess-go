#!/bin/sh
# Downloads the pinned 8moves_v3 opening book (CC0), checks its SHA-256 and unzips it. Usage: fetch-book.sh <dir>

commit=37751b08db745aa02babfa74056dd1168b9da803
sha256=7e1e9dd118b4bb97d8a8b5b8a790c86e21f8509d59a27d2883767d94477be02e
url=https://raw.githubusercontent.com/official-stockfish/books/$commit/8moves_v3.pgn.zip

if [ $# -ne 1 ]; then
    echo "usage: fetch-book.sh <dir>" >&2
    exit 2
fi
dir=$1

hash_of() {
    if command -v sha256sum > /dev/null; then
        sha256sum "$1"
    else
        shasum -a 256 "$1"
    fi | cut -d ' ' -f 1
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
zip="$tmp/8moves_v3.pgn.zip"

curl -fsSL --retry 3 -o "$zip" "$url" || { echo "fetch-book: download failed: $url" >&2; exit 1; }
got=$(hash_of "$zip")
if [ "$got" != "$sha256" ]; then
    echo "fetch-book: SHA-256 is $got, want $sha256; refusing the download" >&2
    exit 1
fi
mkdir -p "$dir" && unzip -o -q "$zip" -d "$dir" || { echo "fetch-book: unzip into $dir failed" >&2; exit 1; }
echo "$dir/8moves_v3.pgn"
