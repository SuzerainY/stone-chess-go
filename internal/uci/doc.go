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
package uci
