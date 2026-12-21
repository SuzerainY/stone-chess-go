// Package gamereview reviews Stone's Lichess games from the PGNs lichess-bot
// saves (roadmap P6 and P7), and the games of engine matches. It is a tool
// package: the engine never imports it. Scan is the bug scan from the PGNs
// alone; Batch adds a reference engine, the oracle. Neither reads the
// lichess-bot log yet. Match profiles the errors of every player in a match
// with the oracle; everything below up to "Matches" is about Scan and Batch.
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
// Privacy. Games are named by GameId only. Scan and Batch never read the White
// and Black tags, and file paths never reach an output or an error: a file is
// named by the game ID that ends lichess-bot's file name, or else by its
// position in the input. Match names players, which are engines, by those
// tags, and never names a path either. Stone's colour comes from the [%eval]
// comments lichess-bot writes in the variation after each of Stone's moves,
// never from a name. A game in which Stone made no move has no colour, and its
// Stone columns are empty. The opponent is "bot" when its title tag is BOT,
// else "human".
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
//
// The oracle. Batch runs Oracle.Jobs copies of the oracle, or one per game
// when there are fewer games, each with one thread and Oracle.Hash MiB, and
// the given options after those two. Games are handed out longest first,
// by plies, so the last one to start is short and the run does not end on
// one engine. A job takes the next game, sends "ucinewgame" and MultiPV 1,
// and searches every position of the game for Oracle.Nodes nodes, with the
// whole move history from the game's start in each "position" command, so
// the hash is kept within a game and the oracle sees repetitions; a match
// game's book positions are not searched. The same
// job then rechecks the game's moves below before it takes the next game. The final position is not searched when a
// rule ends play in it: checkmate scores -1000 with mate 0 for the side to
// move, and stalemate, threefold, fifty moves and insufficient material 0.
// The tables do not depend on how many jobs ran, because each job writes
// only its own games' results and the tables are built in game order after
// all jobs end. An oracle move that is not legal, or a search without an
// exact score, is an error; on any error the output directory is removed
// again. The oracle's name and path never reach an output.
//
// Rechecks. A Stone move that is not decided and loses 7 or more win% in
// the pass, 3 short of a mistake so that a deeper look can raise it too, is
// searched again from the position before it for Oracle.RecheckNodes nodes,
// after "ucinewgame", with MultiPV 2. The played move takes the score of the
// line it leads; when it leads neither, the oracle searches it alone with
// "go depth D nodes C searchmoves <move>", D being the depth line 1 reached
// and C twice Oracle.RecheckNodes, and must answer with that move. That
// search is capped when its last line reports fewer than D plies or at
// least C nodes; without the cap one such search took 40 times the recheck
// budget. The recheck win% loss is line 1's win% less the played move's, and
// it replaces the pass loss: the recheck decides the class in both
// directions, so a mistake can become a blunder and a blunder a mistake.
// When line 1's and the played move's scores are decided by the rule below,
// the loss counts as 0. A capped search is shallower and tends to miss a
// deep refutation, so it understates the loss: a capped recheck may raise
// the class at the usual thresholds, taking its own loss, but never lowers
// or reverses it, and one whose scores are decided changes nothing; the
// pass loss stands otherwise, and recheck_capped marks the row. Under a node
// limit, the depth reported for each line is the depth of the iteration it
// was last scored in, which can differ between MultiPV lines and can be an
// unfinished iteration. A move the pass flagged that ends under 10 is
// "reversed"; a move the pass did not flag that ends under 10 gets no flag.
// summary.tsv's recheck section counts the loss rechecks, the capped ones,
// the capped ones that raised a class and the capped share, and those whose
// class rose, fell or was reversed. If more than 15% are capped, the next
// batch raises the cap to 50M nodes once and accepts the share that
// remains. A "mate_contradiction" is searched again the same way with
// MultiPV 1, and only the oracle's score is replaced: the condition still
// uses Stone's in-game depth, so a longer mate beyond that depth clears it.
// Each recheck sends "ucinewgame" and its own MultiPV, so it never changes
// another game's pass. A line after the first may have no move.
//
// Batch columns. Every score is clamped like Stone's and taken from the
// mover's side. moves.tsv adds, for the position before the move, the
// oracle's score, depth, best move (UCI) and its first 8 PV plies (SAN), its
// score after the move, the cp loss, and the win% before, after and lost,
// each never below 0 for a loss and held in whole tenths: a check judges the
// win% loss to the one decimal it prints, so a loss of 19.96 shows 20.0 and
// is a blunder. Before, after and loss are each rounded, so the shown loss
// can differ by 0.1 from the shown before less the shown after. Win% is
// Lichess's server formula 50 + 50 * (2 / (1 + exp(-0.00368208 * cp)) - 1)
// on the clamped score, so a mate counts as ±1000. moves.tsv also gives
// each recheck below: the move (UCI), score and depth of its first and
// second lines, the played move's score and depth, whether its search was
// capped (1 or 0), and the recheck win% loss; and for a mate recheck, its
// score and depth. games.tsv adds the oracle's score after Stone's move 12
// and the first ply of the conversion and save runs below.
//
// Low clock. A Stone move is played in low clock when the clock at its start
// is under a tenth of the base time and, with an increment, also under 5
// increments: at 180+2 that is 10 s, because above it the increment alone
// still gives Stone a budget. It is context for judging a mistake, not a
// finding, so it is not a check. moves.tsv marks each Stone move 1 or 0 in
// low_clock, games.tsv gives the first such ply in low_clock_ply, and the
// summary gives, per time control, Stone's moves, how many were in low
// clock and their share, and the mistakes and blunders among them.
//
// Batch checks, all on Stone's moves and from Stone's side, where before and
// after are the oracle's scores around the move. A move is decided when
// both are above +400, or both below -400; the same side must be ahead, so
// +500 to -500 is not decided.
//   - "mistake" and "blunder": a win% loss of at least 10 or 20 on a move
//     that is not decided, judged by the recheck when there is one.
//   - "reversed": a mistake, blunder or mate contradiction of the pass that
//     the recheck cleared, with the pass's check as its value. It stays
//     listed so the recheck's effect can be read.
//   - "eval_blindness": Stone's own score at least 150 from the oracle's
//     before score on 3 or more Stone moves in a row that are not decided; a
//     run is flagged once, at its first move.
//   - "opening": the first Stone move at fullmove 12 or earlier after which
//     the oracle has Stone at -70 or worse.
//   - "no_progress": the first Stone move from a position the oracle has at
//     +300 or better with a halfmove clock of 40 or more.
//   - "conversion" and "save": the first run of 10 or more Stone moves from
//     positions at +300 or better in a game Stone drew or lost, or at -300 or
//     worse in a game Stone drew or won.
//   - "rule_draw": a game drawn by any rule, at the first Stone move of
//     draw_from_winning's window, with the oracle's score before it. Near the
//     end of a fifty-move draw the oracle also sees the limit coming and
//     scores about 0, so the window's start shows whether Stone was winning
//     when the run without captures or pawn moves began.
//   - "mate_contradiction": the oracle has Stone mating in N while Stone
//     searched to depth 2N-1 or more without reporting a mate, or being mated
//     in N while Stone searched to 2N or more, or Stone reports a mate and the
//     oracle has no mate for that side.
//
// Matches. Match reads the PGNs of an engine match, such as fastchess
// writes, and the same oracle reviews every move of both players after the
// book. Each game needs the tags White, Black and Result: White and Black
// name the players, must differ, and are the only identity used, so a match
// between any engines, or between levels of one engine, is profiled per
// player. The book is the plies whose comment is "book", which must come
// before every other ply; their positions are sent as history but not
// searched or profiled. Other comments, clocks and time controls are not
// read. A game is named by the place of its file among the inputs and its
// place in that file, as "2.17"; the files of a directory are taken in name
// order.
//
// The profile counts a move only when the oracle scores the position before it
// within ±400 cp for the mover, because errors in decided positions say little
// about strength. Its centipawn loss classes it a blunder from 200, a mistake
// from 100 and an inaccuracy from 50; classes are exclusive. A profiled move
// losing 140 or more, 60 short of a blunder, is rechecked as Batch rechecks,
// and an uncapped recheck decides its loss in either direction: line 1's score
// less the played move's, 0 when both are decided. A capped recheck keeps the
// pass's loss whatever it found, unlike Batch's, because raising from it alone
// would add more blunders to a level with more moves near the 200 line and
// skew comparisons of levels. Positions are bucketed by eval.Phase as in Scan.
// Match writes games.tsv (game, players, result, plies, book plies), moves.tsv
// (one row per reviewed move, with the oracle's scores, the pass and judged
// losses and the class) and summary.tsv, which gives each player, in order of
// first appearance: games, reviewed moves, profiled moves, the count of each
// class and its rate per 40 profiled moves, the rechecks and the capped ones;
// and the same per phase bucket, with the bucket's share of the player's
// blunders. Every table is built in game order after all jobs end, so the
// output does not depend on -jobs.
package gamereview
