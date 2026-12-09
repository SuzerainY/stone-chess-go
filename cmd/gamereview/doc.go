// Gamereview reviews Stone's Lichess games from the PGNs lichess-bot saves.
//
// "gamereview scan -out <new dir> [-since <RFC 3339 time>] [-game <id>]
// <pgn file or directory>..." reads every .pgn file named or found in a named
// directory, keeps the games started at or after -since and, with -game, only
// that Lichess game, and writes games.tsv, moves.tsv, flags.tsv and
// summary.tsv into the new directory, which must not exist yet. It prints one
// line with the number of games. Everything else is in internal/gamereview.
package main
