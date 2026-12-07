// Package search owns the search: iterative-deepening negamax alpha-beta
// over a board.Position, scored by eval.Evaluate.
//
// A Searcher is built once and reused. It holds a move list per ply and the
// principal-variation tables, so a search allocates nothing. Search makes
// and unmakes moves in the caller's position and leaves it exactly as it
// was. It reports each completed depth through the function given to
// NewSearcher; Info.PV is a view into the Searcher's table, valid only
// during that call. search knows nothing of UCI or of the clock.
//
// Every node below the root runs the checks in the order of
// docs/roadmap.md, Phase 2: the ply limit (MaxPly, where the position is
// evaluated), then board's IsDraw, then the depth, then the moves. A side
// with no legal move is mated, scoring -Mate plus the ply, or stalemated,
// scoring Draw. The root is never asked IsDraw, so it always returns a
// searched move when one exists; Result.Best is the zero move only when the
// root has no legal move. Mate scores count from the root, so a shorter
// mate scores higher, and MateIn turns one into moves for UCI.
//
// The previous iteration's principal variation is searched first at each
// ply along it. Of moves that score the same, the first searched is kept.
// The variation itself is kept in a triangular table: when a move raises
// alpha, the child's line is copied up behind it.
//
// Depth 1 always completes. From depth 2 on, a node limit is checked at
// every node, so a node limit is exact, and the stop request every 1024
// nodes. An interrupted iteration is discarded, and the result is the last
// completed depth. Stop may be called from another goroutine; it ends the
// running search, or the next one if none is running, and Search clears the
// request when it returns.
//
// MaxPly is 128 so that 100 plies of game history plus the deepest search
// fit in board's history ring; a test checks the sum.
package search
