// Package gamereview reviews Stone's Lichess games from the PGNs lichess-bot
// saves (roadmap P6 and P7). It is a tool package: the engine never imports
// it. This version holds the bug scan from the PGNs alone, with no
// lichess-bot log and no reference engine.
//
// Input. Scan reads the .pgn files it is given, and those directly inside the
// directories it is given, with notation.ParseGames. Every game must carry
// the tags GameId, UTCDate, UTCTime, TimeControl (base+increment in seconds),
// Result and Termination, and every move a [%clk h:mm:ss] comment; anything
// else is an error naming the game. Games started before Selection.Since, or
// other than Selection.Game when it is set, are left out before they are
// replayed. A game ID chosen twice is an error, and so is a selection with no
// game.
//
// Privacy. Games are named by GameId only. The White and Black tags are never
// read, and file paths never reach an output or an error: a file is named by
// the game ID that ends lichess-bot's file name, or else by its position in
// the input. Stone's colour comes from the [%eval] comments lichess-bot
// writes in the variation after each of Stone's moves, never from a name. A
// game in which Stone made no move has no colour, and its Stone columns are
// empty. The opponent is "bot" when its title tag is BOT, else "human".
//
// Scores. A lichess-bot eval is in pawns from White's side. Every score
// written is in centipawns from the side that made the move, clamped to
// ±1000, with a mate counted as ±1000 (the Lichess win-percentage
// convention); the _mate column keeps the signed mate distance.
//
// Clocks. Lichess's [%clk] is the mover's clock after the move, increment
// included, at 1 s resolution. The clock before a move is the mover's clock
// after its previous move, or the base time for its first one, because a
// side's clock runs only on its own turn. Lag and think time need the
// lichess-bot log and are not written yet.
//
// The end of a game comes from replaying it. A decisive result is "mate"
// when the side to move is checkmated. A draw lists every rule its final
// position meets, comma-separated in the order "stalemate", "threefold",
// "fifty", "insufficient", because each points to a different fault.
// Threefold is the final position occurring a third time, compared by its
// FEN without the clocks; fifty is a halfmove clock of 100 or more;
// insufficient is board's insufficient material on the final FEN with its
// clocks reset. Otherwise the Termination tag decides:
// "Normal" is "resign" or "agreement", "Time forfeit" "timeout", and
// "Abandoned", "Rules infraction" and "Unterminated" "abandoned",
// "infraction" and "unterminated". A Result of "*" is "unfinished", and any
// other Termination is "other".
//
// Checks. "termination" flags a game that ended by timeout, abandonment,
// infraction, without termination, unfinished or otherwise, unless Stone
// won it. "depth_collapse" flags a Stone move searched to depth 4 or less
// with more than 10 s on its clock, except when it had one legal move or
// reported a mate, because Stone's timed search stops early in both cases.
// "draw_from_winning" flags a game drawn by any rule above in which Stone's
// eval was +150 or better on at least 3 of its moves in the window before
// the draw, at the first of them. The window starts at the earlier of
// Stone's 10th-to-last move and the first position after the last capture
// or pawn move: a Stone that sees a fifty-move or repetition draw coming
// evaluates its last moves as 0, so its last eval cannot show the lost win.
//
// Output. Scan writes four tab-separated files with a header row into a new
// directory: games.tsv, one row per game; moves.tsv, one row per ply;
// flags.tsv, one row per hit; summary.tsv, in long form (section, group,
// metric, value). Games are in order of start time, then ID. Stone's rating
// after a rated game is its rating plus RatingDiff, or else the rating Stone
// took into its next selected rated game of the same speed; a casual game
// has none. The summary holds:
//   - the score overall, by colour, rated or casual, time control and
//     opponent type, with wins, draws, losses and the opponents' mean
//     rating, and from 10 games Elo with its 95% margin, left out when the
//     margin reaches a score of 0 or 1;
//   - Stone's latest rating in each speed;
//   - ends by type;
//   - Stone's depth by eval.Phase bucket (17-24, 9-16, 0-8) and time
//     control, as a nearest-rank median and 10th percentile, leaving out the
//     moves depth_collapse leaves out;
//   - Stone's mean and lowest clock after its moves 20, 40 and 60, with the
//     number of games that reached them;
//   - the same result rows for each opening key, Stone's colour and the
//     first 6 plies in SAN, and for its 2-ply rollup;
//   - each check's count per 100 Stone moves.
package gamereview
