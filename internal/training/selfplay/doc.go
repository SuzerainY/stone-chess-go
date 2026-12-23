// Package selfplay plays the self-play games the Texel tuner's positions come
// from, and reads and writes them. It is a tool package: the engine never
// imports it.
//
// Game n of a run starts from the standard position and Recipe.RandomPlies
// plies, each drawn evenly from the legal moves in their sorted order. A start
// is drawn again if the game is over there, or a search of Recipe.StartNodes
// nodes scores it beyond Recipe.StartMaxScore either way; Game.Starts counts
// the draws. From there every move is the best move of a search of at most
// Recipe.Nodes nodes, which starts no new depth after Recipe.SoftNodes nodes
// when that soft limit is set, and its score, from the mover's view, is kept.
// Games
// end only by the rules: checkmate, stalemate, threefold repetition, the
// fifty-move rule, or material with which no mate is possible, as board
// defines them. Nothing adjudicates a game by its score. A game that reaches
// Recipe.PlyCap plies, the random ones included, ends with the ending PlyCap
// and no result, and it is written like the others so its count is known.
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
// searched move: Recipe.RandomPlies for an ordinary game, its start's length
// for an attacking one, so a game's scores line up with its moves without the
// starts.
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
// k·GamesPerChunk onward in order, one line a game: the number, the starts,
// the result, the ending, then the moves in UCI, each searched move followed
// by ":" and its score. A run with a soft node limit is a labelled run: each
// score is then followed by ":" and the depth its search completed, then "c"
// when a limit cut the search short, then "r" when the search's line ends in
// a draw on a position the game reached before the move: a score of 0 that
// the game's history gave, not the board. So later filters need no new games.
// ParseChunk reads a chunk as untrusted input: it replays every move, requires
// the ending and the result to be the ones the final position gives, refuses a
// move after the end, requires an ordinary game's first Recipe.RandomPlies
// moves and no others to be unscored, an attacking game to have one start
// and its unscored moves first, and a book game at least its random plies
// unscored first, and requires the text to be exactly what
// FormatChunk writes for the games it read.
//
// A Header records the Recipe with the engine's version, its bench count and
// EvaluationFingerprint, so the data names the code that made it. A run with
// a soft node limit adds a soft-nodes line, then a run with a book a line
// naming it, then a run with starts a last line naming them; a header without
// one of them reads as a run without it, so headers written before soft
// limits existed still read. The
// fingerprint is the SHA-256 of Evaluate's values over fingerprintPositions
// positions of a fixed random walk from the standard position, restarted
// every fingerprintWalk plies, with each move drawn from the sorted legal
// moves, so it changes when the evaluation does and not when move generation
// changes its order.
//
// Summary counts what the pilot and the long run report: results, endings,
// the share of starts rejected, the length of the games, and the games
// identical move for move to an earlier one. PGN writes games for reading,
// each searched move followed by its score from White's view in pawns, or #n
// for a mate in n moves.
package selfplay
