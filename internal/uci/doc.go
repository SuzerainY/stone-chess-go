// Package uci runs the Universal Chess Interface loop.
//
// This is the boundary of the engine: input is parsed and validated here and
// nowhere deeper. A line is split into tokens on any run of whitespace.
// Unknown commands are ignored, as the protocol requires.
//
// The engine holds the current position, starting at the start position, and
// "ucinewgame" resets it there and clears the transposition table. "position"
// builds a new position from "startpos" or "fen" and its fields, then plays
// each move in the list. A move must match the UCI text of a legal move
// exactly: castling is the king's move (e1g1) and promotions are lowercase
// (e7e8q), so uppercase promotions, king-takes-rook castling (e1h1) and 0000
// are rejected. Every client we run writes lowercase. The command is all or
// nothing: if the setup or any move is rejected, the previous position is kept
// and one "info string position rejected: <reason>" line is sent. Applying
// the moves up to the bad one, as some engines do, would search a position the
// GUI never meant.
// ParsePosition is that parser, taking the tokens after "position". It is
// exported for the random mover in cmd/randommover, so the test opponent
// accepts exactly the positions Stone accepts.
//
// "go" searches a copy of the position on its own goroutine while the loop
// keeps reading, so "isready" is answered at once and "stop" ends the search.
// One search runs at a time. Its arguments are wtime, btime, winc, binc,
// movestogo, movetime, depth and nodes, each followed by an integer, and
// infinite; anything else rejects the command with one "info string go
// rejected: <reason>" line and starts no search. Values are clamped rather
// than rejected: a negative increment, movestogo, movetime or node count is 0,
// the depth is 1 to search.MaxPly, and times saturate. A negative clock is
// kept, however negative, and search gives it its 1 ms: the first depth
// always completes, so the move is still searched, and an increment does not
// lengthen it. movetime takes precedence over a clock, a clock is used when
// either side's time is given, and otherwise the search is untimed. The
// time counts from the arrival of "go", read before anything else is done,
// and Move Overhead is taken from it as search describes.
//
// One "info depth <d> score cp <x>|mate <n> nodes <n> nps <n> time <ms> pv
// <moves>" line is sent per completed depth; nps counts whole milliseconds,
// and the pv is left out when the root has no legal move. When the search
// ends, "bestmove <move>" follows, "bestmove 0000" only when the root has no
// legal move. "go infinite" sends its bestmove only after "stop", even when
// the search reaches its depth limit first. "stop" without a search does
// nothing. The search has returned before its bestmove is sent, and its
// goroutine, the only one the engine starts, ends right after: Stone
// computes nothing while the opponent thinks, so it cannot take the
// opponent's CPU in a game.
//
// "ucinewgame", "setoption", "position", "go", "bench" and "quit" first stop
// any running search and wait for its bestmove, so a command never changes
// the position or the options under a search and the output never
// interleaves. The end of the input does the same, so Run returns only after
// the last bestmove. A client that skips "stop" and sends one of these during
// "go infinite", as a web page might, gets exactly one bestmove for the old
// search, before any output of the command, and must discard it. Stopping is
// race-free: the stop request is cleared before each search starts, so a
// "stop" right after "go" ends that search, and a "stop" after a search ended
// never reaches the next one.
//
// The options are spin options, each a row of one table that gives its name,
// default, range and setter, and is advertised in the reply to "uci":
//   - "setoption name Hash value <MB>" sizes the transposition table, 1 to
//     search.MaxHashMB and search.DefaultHashMB by default. A new size is a
//     new, empty table;
//   - "setoption name Move Overhead value <ms>" sets the Move Overhead, 0 to
//     5000 ms and 100 by default.
//
// A name matches without regard to case. Anything else is rejected with one
// "info string setoption rejected: <reason>" line and changes nothing.
//
// "bench [<MB>]" runs bench.Run with a table of that many MB, in the Hash
// option's range, or search.DefaultHashMB, the size of the fingerprint, and
// prints its "<nodes> nodes <nps> nps" line. A bad argument is rejected with
// one "info string bench failed: <reason>" line.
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
// send.
package uci
