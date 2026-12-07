// Package uci runs the Universal Chess Interface loop.
//
// This is the boundary of the engine: input is parsed and validated here and
// nowhere deeper. A line is split into tokens on any run of whitespace.
// Unknown commands are ignored, as the protocol requires. Until the engine
// can search (roadmap Phase 2), "go" answers the null move.
//
// The engine holds the current position, starting at the start position, and
// "ucinewgame" resets it there. "position" builds a new position from
// "startpos" or "fen" and its fields, then plays each move in the list. A
// move must match the UCI text of a legal move exactly: castling is the
// king's move (e1g1) and promotions are lowercase (e7e8q), so uppercase
// promotions, king-takes-rook castling (e1h1) and 0000 are rejected. Every
// client we run writes lowercase. The command is all or nothing: if the setup
// or any move is rejected, the previous position is kept and one "info string
// position rejected: <reason>" line is sent. Applying the moves up to the bad
// one, as some engines do, would search a position the GUI never meant.
// ParsePosition is that parser, taking the tokens after "position". It is
// exported for the random mover in cmd/randommover, so the test opponent
// accepts exactly the positions Stone accepts.
//
// "go perft <depth> [leaves]" prints Stockfish's divide format for the current
// position: one "<move>: <nodes>" line per legal root move, sorted by move
// text so the output does not depend on the generator's order, then a blank
// line and "Nodes searched: <total>". "Time: <ms> ms" and "NPS: <nodes per
// second>" follow, timing the count alone. The total is board.Perft at that
// depth, or board.PerftMakeLeaves with "leaves" (its leaf-key sum is dropped),
// so depth 0 counts 1 and lists no moves. The depth is 0 to 255; anything else
// is rejected with one info string. It sends no bestmove and blocks the loop
// until it finishes: it is a debugging and measuring command that GUIs do not
// send, and the engine has no search thread before Phase 2.
package uci
