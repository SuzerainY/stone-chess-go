// Package selfplay plays the self-play games the net's training positions
// come from, and reads and writes them. It is a tool package: the engine never
// imports it.
//
// Game n of a run starts from the standard position and OrdinaryPlies(n)
// plies, each drawn evenly from the legal moves in their sorted order. That
// count is drawn evenly from Recipe.RandomPlies, a PlyRange, by a source of
// its own seeded from the seed and n, so a range of one count leaves the
// game's draws as they were before ranges existed. A start is drawn again if
// the game is over there or at any ply before, or a search of
// Recipe.StartNodes nodes scores it beyond Recipe.StartMaxScore either way;
// Game.Starts counts the draws. From there every move is the best move of a
// search of at most Recipe.Nodes nodes, which starts no new depth after
// Recipe.SoftNodes nodes when that soft limit is set, and its score, from the
// mover's view, is kept. Games end only by the rules: checkmate, stalemate,
// threefold repetition, the fifty-move rule, or material with which no mate is
// possible, as board defines them. Nothing adjudicates a game by its score. A
// game that reaches Recipe.PlyCap plies, the random ones included, ends with
// the ending PlyCap and no result, and it is written like the others so its
// count is known.
//
// A run may instead have a book, Recipe.Book naming its UCI file by its
// SHA-256 and its count of lines, never with starts too. Recipe.BookStart
// then draws, from chess.NumberedSplitMix of the seed changed by a fixed
// salt and the game's number, whether game n starts from the book, 45 games
// in 85, and if so a line, drawn evenly, and MinBookPlies to MaxBookPlies
// random plies after it, each count equally often. Such a game plays its line
// and then its random plies, drawn and drawn again as the standard start's
// are, and Game.Prefix is the line's length and its random plies. The other
// games start from the standard position as above.
//
// A run may also have starts: move sequences from the standard position,
// which Recipe.Starts names by their file's SHA-256 and their count. Game n
// is then an attacking game when n/HalfBlock is odd, so the run alternates
// blocks of HalfBlock ordinary and attacking games, and an attacking game
// plays start StartIndex(n) exactly as given, with one start and no random
// plies or start search, then searches from there. The attacking games use
// each start once, in order. Game.Prefix is the plies before the first
// searched move: OrdinaryPlies(n) for an ordinary game, its start's length
// for an attacking one, so a game's scores line up with its moves without the
// starts.
//
// ParseStarts reads a starts file as v1.0.0's attack-starts command wrote
// it, as untrusted input: a head of four lines, naming the games run by its
// header's SHA-256, the node count of the search that scored the starts, the
// draw's seed and its count per pool, exactly as written, then one start a
// line: its pool, O or S, its game, its count of plies, its score, and that
// many UCI moves, legal in turn from the standard position. It gives the
// starts' moves in the file's order.
//
// A run without starts may branch: Recipe.BranchRates gives, for attacking
// and locked positions as startkinds.KindOf tells them, the branches per
// RateScale games. After an ordinary game is played, QualifyingPlies lists the
// positions of each kind it reached before plies FirstForkPly to LastForkPly.
// From chess.NumberedSplitMix of the seed changed by another salt and the
// game's number, each kind then branches once with its rate's chance, capped
// at one, and a second time only when its rate is above RateScale, with the
// chance of the excess. A branch takes a qualifying position drawn evenly from
// those of its kind left, and the next one left as its fallback, and neither
// is left to another branch, so two branches never share a position. It plays
// its parent's moves up to that position, then BranchPlies random plies,
// drawn and drawn again as a start's are, at most MaxBranchDraws times at
// each of its positions, and is dropped when neither gives a start; its
// Game.Starts counts the draws at both, so it tells which position was used.
// Then it searches as a game does. Game.Kind and Game.Fork, the ply at which
// it leaves its parent, name it, and Game.Prefix is Game.Fork plus
// BranchPlies. A branch keeps its parent's number, never branches itself and
// is played in its parent's job, so a run with branches is still a pure
// function of its Recipe.
//
// A run is a pure function of the code and the Recipe. Game n draws its
// random numbers from chess.NumberedSplitMix of the seed and n, its moves come
// from searches under a node limit, never a clock, and a game's searcher
// clears its table and history before every search, the start's and each
// move's. So a game doesn't depend on what its worker played before, and
// neither the number of workers nor the order in which games finish changes a
// chunk. And the search that picks a move is the one that scores it: a move
// and its score are what a fresh searcher finds in that position, with the
// game's earlier positions as its history, which is what a label needs.
//
// Games are kept in chunks of GamesPerChunk, chunk k holding games
// k·GamesPerChunk onward in order, each followed by its branches in the order
// they were planned, one line a game: the number, for a branch followed by its
// kind's letter, "a" for attacking or "l" for locked, and then its fork; the
// starts, the result, the ending, then the moves in UCI, a branch's from its
// fork on since those before are its parent's, each searched move followed by
// ":" and its score. A run with a soft node limit is a labelled run: each
// score is then followed by ":" and the depth its search completed, then "c"
// when a limit cut the search short, then "r" when the search's line ends in
// a draw on a position the game reached before the move: a score of 0 that
// the game's history gave, not the board. So later filters need no new games.
// ParseChunk reads a chunk as untrusted input: it replays every move, requires
// the ending and the result to be the ones the final position gives, refuses a
// move after the end, requires an ordinary game's first OrdinaryPlies(n)
// moves and no others to be unscored, an attacking game to have one start
// and its unscored moves first, a book game at least its random plies
// unscored first, and a branch to be one its parent's plan holds, after the
// branches before it, at one of its positions with the draws that position
// allows, and its random plies and no other moves unscored. It requires the
// text to be exactly what
// FormatChunk writes for the games it read.
//
// A Header records the Recipe with the engine's version, its bench count and
// EvaluationFingerprint, the SHA-256 of the net the search evaluates with, so
// the data names the code that made it. A run with
// a soft node limit adds a soft-nodes line, then a run with a book a line
// naming it, then a run with branches a line of its rates, then a run with
// starts a last line naming them; a header without one of them reads as a run
// without it, so headers written before soft limits existed still read. Its
// random-plies line is a count, such as 8, or a range, such as 6-9, and a
// range of one count is written as the count, so headers written before
// ranges existed still read, and read the same. HCEFingerprint names the
// hand-written evaluation, which the probes keep as their baseline: the
// SHA-256 of Evaluate's values over fingerprintPositions
// positions of a fixed random walk from the standard position, restarted
// every fingerprintWalk plies, with each move drawn from the sorted legal
// moves, so it changes when the evaluation does and not when move generation
// changes its order. That evaluation is frozen at v1.0.0's, and a test holds
// the fingerprint to the one v1.0.0's games recorded.
//
// Summary counts what the pilot and the long run report: results, endings,
// the share of starts rejected, overall and for each kind of start, where a
// branch's redraws count as its rejected starts, and for standard starts by
// their count of random plies, the length of the games, the games
// identical move for move to an earlier one, and the start mix: the games
// from the standard position, from the book, and attacking and locked. For
// each kind of branch it counts the ordinary games that qualify, the share q
// the pilot measures, and the rate that gives the kind its target share of
// all games, 10% attacking and 5% locked, with ordinary games 85%: RateScale
// times the target over 85% of q, rounded. It also counts the branches
// planned and written, so those dropped, and the redraws of those written. PGN writes games for reading,
// each searched move followed by its score from White's view in pawns, or #n
// for a mate in n moves.
package selfplay
