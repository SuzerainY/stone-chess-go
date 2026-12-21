// Gamereview reviews Stone's Lichess games from the PGNs lichess-bot saves.
//
// "gamereview scan -out <new dir> [-since <RFC 3339 time>] [-game <id>]
// <pgn file or directory>..." reads every .pgn file named or found in a named
// directory, keeps the games started at or after -since and, with -game, only
// that Lichess game, and writes games.tsv, moves.tsv, flags.tsv and
// summary.tsv into the new directory, which must not exist yet. It prints one
// line with the number of games.
//
// "gamereview batch -oracle <engine path> [-nodes 1000000]
// [-recheck-nodes 10000000] [-hash 256] [-jobs 1] [-option Name=Value]...
// -out <new dir> [-since ...] [-game ...] <pgn file or directory>..." does
// the same with the reference engine's scores and checks added: -nodes per
// position, -recheck-nodes for each recheck of a flagged move, -hash MiB for
// each of -jobs engine processes, and each -option passed to the engine.
// Batch owns Threads (1 per engine), Hash and MultiPV, so -option refuses
// them in any case. Interrupting it stops the engines.
//
// "gamereview match -oracle <engine path> [the oracle flags of batch]
// -out <new dir> <pgn file or directory>..." reviews engine-match games,
// such as fastchess writes, with the same oracle and writes each player's
// error profile, the players named by the White and Black tags, as
// games.tsv, moves.tsv and summary.tsv. It has no -since or -game.
// Everything else is in internal/gamereview.
package main
