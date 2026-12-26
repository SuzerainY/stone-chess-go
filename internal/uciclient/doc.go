// Package uciclient runs another UCI engine as a child process and talks to
// it, for the testing tools: the game review's reference engine, or a Stone
// binary replayed on a position. The engine never imports it. Package uci
// stays the only parser of Stone's own input; this package parses the output
// of the engine it runs, and that output is its boundary.
//
// Start launches the program and completes the handshake: it sends "uci",
// keeps the "id name" line and the advertised options, and returns once
// "uciok" arrives. HasOption tells whether the engine advertised an option,
// comparing names without regard to case as UCI does. SetOption refuses an
// option the engine did not advertise, comparing names the same way, and sends
// nothing for it. It also refuses, and sends nothing for, a spin value that
// is not an integer from the advertised min to max, and every value of a
// spin option advertised without integer min and max. A test harness such
// as fastchess drops such a value with only a warning and the engine plays
// on at its default, so the tools check values with SetOption before a run.
// Values of the other option types are sent as given. SetOption and NewGame
// end with "isready" and wait for "readyok", so the engine has applied them
// before the next command.
//
// Search sends "position fen" with the moves played from that position,
// then "go nodes", "go depth" or both, and reads until "bestmove". The full
// move history is sent, not only the last position, so the engine sees
// repetitions and the fifty-move count. A Limit is built only by Nodes,
// Depth or DepthAndNodes. The last sends both, and the engine stops at
// whichever it reaches first, so a fixed-depth search has a bounded cost;
// the depth and nodes in Result.Lines say which one stopped it. A node cap
// belongs only to a depth limit, since a nodes limit is its own cap, and a
// cap of 0 sends none. SearchMoves narrows a Limit to the given root moves
// with "searchmoves", so a played move can be scored on the same root as the
// best ones. Of the "info" lines, Search keeps the last one with an exact
// score for each multipv index; lines with a lower or upper bound, or
// without a score, are not kept. Result.Lines[i] holds multipv i+1 and ends
// at the first index the engine never scored. The best move is kept as the
// engine wrote it, "0000" and "(none)" included.
//
// The info parser is a table from each key to the number of values it
// takes; "pv", "string", "refutation" and "currline" take the rest of the
// line. Unknown keys are skipped one token at a time, as UCI asks. A known
// key with a missing or malformed value is a protocol error. A multipv index
// must be 1 to 256, more than the 218 legal moves any position can have.
// "wdl" takes three counts, the engine's win, draw and loss chances per mille
// from the side to move's view, kept in Line.WDL with Line.HasWDL set, since
// an engine shows them only when asked, as Stockfish does with UCI_ShowWDL.
//
// An Engine is either healthy or closed. Every call takes a context that
// bounds how long it waits for the engine. When the context ends, the engine
// exits, writes a line longer than 1 MiB or breaks the protocol, the process
// is killed, that call returns the cause, and every later call returns
// ErrClosed wrapping it. Every such error wraps one of ErrNoAnswer,
// ErrExited or ErrProtocol. ErrExited carries the exit status and the last
// 4 KiB the engine wrote to stderr. Close sends "quit", waits for the
// process to exit until its context ends, then kills it; calling it again
// does nothing. Close never closes the engine's input pipe: os/exec's Wait
// closes it once the process exits, which can happen the moment the engine
// reads "quit", so a close of our own would race with Wait's and fail on a
// pipe already closed. An engine that ignores "quit" is killed either way.
// An Engine is used by one goroutine at a time. One more goroutine per
// Engine reads the engine's output; it ends when the process does, which
// every path to closed waits for. Only a process that is still running 5 s
// after its kill outlives it, and that is reported as an error.
package uciclient
