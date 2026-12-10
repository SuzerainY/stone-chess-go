// Package search owns the search: iterative-deepening negamax alpha-beta
// with a quiescence search, over a board.Position, scored by eval.Evaluate.
//
// A Searcher is built once and reused. It holds one move list to generate
// into, the ordered moves of every ply and the principal-variation tables,
// so a search allocates nothing. Search makes and unmakes moves in the
// caller's position and leaves it exactly as it was. It reports each
// completed depth through the function given to NewSearcher; Info.PV is a
// view into the Searcher's table, valid only during that call. search knows
// nothing of UCI or of the clock.
//
// Every node below the root, quiescence nodes included, runs the checks in
// the order of docs/roadmap.md, Phase 2: the ply limit (MaxPly, where the
// position is evaluated), then board's IsDraw, then the moves. A main-search
// node at depth 0 is a quiescence node. A side with no legal move in the
// main search is mated, scoring -Mate plus the ply, or stalemated, scoring
// Draw. The root is never asked IsDraw, so it always returns a searched move
// when one exists; Result.Best is the zero move only when the root has no
// legal move. Mate scores count from the root, so a shorter mate scores
// higher, and MateIn turns one into moves for UCI.
//
// Quiescence searches board's GenerateNoisy moves: captures, promoting only
// to a queen, and quiet queen promotions. The side to move may stand pat on
// its evaluation. In check there is no stand-pat: every legal evasion is
// searched, underpromotions included, and a side with none is mated, so a
// mate in N is found at depth 2N-1. Stalemate is not detected in
// quiescence. Its depth is bounded by the material on the board, and MaxPly
// still guards it. Quiescence asks the whole of IsDraw, not only the
// insufficient-material rule: after a capture the repetition scan reaches
// back no plies, so the fifty-move and repetition checks cost about 1% of
// search time, within measurement noise, and checks through quiet evasions
// are scored by the same rules as the main search.
//
// Moves are searched in the roadmap's order: the previous iteration's
// principal-variation move along that variation; captures by MVV-LVA (most
// valuable victim, then least valuable attacker), with captures that promote
// to a queen first; quiet queen promotions; quiet moves; underpromotions,
// capturing or not, last. En passant is a pawn taking a pawn. The key is a
// sum of two table lookups, one by victim and attacker and one by move kind
// and promotion, so ordering has no branch per class. A castling move is the
// king taking its own rook on the board, so its kind key cancels the king
// takes rook capture key and it orders as a quiet move. Any later rule that
// asks whether a move is a capture uses board's IsCapture, never the
// piece on the target. Each move's key, its
// generation index and the move are packed into one integer, and the
// largest is picked lazily before each move is searched, so a cut-off pays
// only for the moves it searched, and moves with equal keys keep the order
// of generation. Of moves that score the same, the first searched is kept.
//
// The variation is kept in a triangular table: when a move raises alpha,
// the child's line is copied up behind it. Quiescence nodes add nothing to
// it.
//
// Search deepens one ply at a time up to Limits.Depth, at most MaxPly.
// Depth 1 always completes. From depth 2 on, a node limit is checked at
// every node, so a node limit is exact, and the stop request and the hard
// time limit every 1024 nodes. An interrupted iteration is discarded, and
// the result is the last completed depth. Stop may be called from another
// goroutine at any time. The request stays until ClearStop, so it ends the
// running search and every later one. The caller clears it before starting a
// search, while none runs: a stop sent just after the search is started is
// then never lost, and one sent just after a search ends never reaches the
// next. Search itself never clears it, because only the caller knows when a
// search has begun.
//
// Limits.Time is a TimeControl. Its zero value is Untimed, for go depth,
// nodes and infinite: such a search never reads the clock. Clock and
// MoveTime searches get a soft and a hard limit, set once per search by the
// formulas of docs/roadmap.md, Phase 2:
//   - Move Overhead is subtracted from the clock or the movetime, leaving at
//     least 1 ms, so even a non-positive clock gets a move;
//   - for a clock, soft = left / moves left + 3/4 of the increment - Move
//     Overhead, at least 1 ms, where the moves left are movestogo capped at
//     50, or 30 to 50 from eval.Phase; hard = min(3 soft, 2/5 left), and soft
//     is capped at hard. Taking the overhead from every move's share and
//     expecting at least 30 more moves keep a game without increment from
//     flagging in a long ending, even when every move reaches the hard limit;
//   - for a movetime, both limits are the movetime less the overhead.
//
// The arithmetic saturates instead of overflowing, so a huge clock or
// increment still ends at two fifths of the clock. The increment, movestogo
// and Move Overhead are never negative: uci validates them. Elapsed time is
// counted from TimeControl.Start, the arrival of go, read through the clock
// function given to NewSearcher, so tests drive time without sleeping. A
// timed search starts a new depth only before half the soft limit has
// passed, and moves at once after a completed depth when the root has one
// legal move or the score proves a mate for either side. Without pruning a
// proven mate score is exact, so more search cannot change the move.
//
// MaxPly is 128 so that 100 plies of game history plus the deepest search
// fit in board's history ring; a test checks the sum.
package search
