// Package openings makes and checks Stone's own opening book: short lines from
// the standard start in which every move is close to the best one by Stone's
// own search. Self-play for the net's training data starts from it, and it is
// published for anyone to use. It is a tool package: the engine never imports
// it. Our SPRTs and gauntlets never use the book, because our nets train from
// it.
//
// A line is drawn move by move. The line's length is drawn first, from the
// even lengths in lineLengths, so every line ends with White to move. The
// first weightedPlies plies come from scores computed once, before any draft:
// every legal move from the start, and every reply to each, is searched with
// Recipe.FirstPlyNodes nodes in a table of firstPlyHashMB. A move is then drawn
// with the weight Recipe.FirstPlyWindow less the centipawns it is behind the
// best, so the best is drawn most often and a move that far behind never is.
// The weights are integers, and the draw maps one random number onto their
// running total. From then on, one move is drawn, all equally likely, among
// the sound ones: those within Recipe.Margin centipawns of the best. With
// Recipe.CandidateNodes 0, every legal move is played and the position after it
// is searched with moveNodes nodes. Otherwise the moves are sampled: the
// position is searched with CandidateNodes nodes for its best move, and the
// position after the best with as many for its score. Moves are then drawn
// without replacement until one is sound, its position searched alike. The
// first sound move of a random order is a uniform draw among the sound moves,
// so the two ways differ only in what they search: every move shallowly, or a
// few deeply. The best move is always sound, so the drawing always ends.
//
// A drawn line enters the book only if its final position is Accepted: the
// game isn't over there, the side to move isn't in check, a search of
// Recipe.FinalNodes nodes scores within maxScore and its best move isn't a
// capture, and no earlier line ends in the same position. Positions are the
// same when their EPD is: the men, the side to move, the castling rights and
// an en passant square that can be used.
//
// The book is a pure function of the code and the Recipe. Draft n depends only
// on the seed and n: its random numbers come from chess.SplitMix, whose
// sequence no Go release can change, and every search starts from a cleared
// table and history, of a fixed size, under a node limit and never a clock. A
// cleared table behaves as an empty one, so a search's result doesn't depend
// on what its worker searched before. Drafts are judged in order of n, so
// neither the number of workers nor roundDrafts changes the result, and a
// shorter book is the start of a longer one.
//
// Format writes a book as three texts. UCI is the source: one line a row, its
// moves separated by spaces. PGN holds the same lines as unfinished games, and
// EPD their final positions, in the same order. ParseBook reads the UCI
// text back as each line's moves, for self-play to start games from.
//
// Check reads the UCI text as untrusted input. It replays every move, requires
// the PGN and EPD to be exactly what Format writes for those lines, judges
// every final position again with the final nodes it is given, which must be
// the book's own, and holds the spread of the first two plies to its limits:
// at least minMainFirstPercent of the lines start with one of mainFirstMoves,
// no first move starts more than maxFirstMovePercent, and at least
// minMainReplyPercent go on with one of mainReplies. Naming these moves
// sets a bar on the result; every move is still chosen by Stone's scores
// alone. It returns the figures published with the book, and an error that
// names every fault. A book that fails needs another recipe: no line is ever
// added or removed by hand.
package openings
