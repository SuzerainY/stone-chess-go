// Package regression runs the regression position suite (roadmap P6):
// positions from Stone's own games where it made a real error, each with the
// move to find or the move to avoid. The solve rate is information only. It
// is never a gate, and nothing is tuned against it. It is a tool package: the
// engine never imports it, and it runs Stone only as a separate process,
// through uciclient, so a result belongs to the binary that was run, with the
// options Stone plays with by default.
//
// The suite is an EPD file, testdata/suite.epd: one entry per line, blank
// lines skipped. A line holds the first four FEN fields, then operations, each
// an opcode, its operands and a closing ";". Every entry has exactly these:
// "bm" or "am" with one or more moves in SAN, "id" with a quoted string,
// "tag" with one of open, tac, ks, pos, pass, end and fifty, "hmvc" with the
// halfmove clock and "fmvn" with the fullmove number. Comments "c0" to "c9",
// each a quoted string, are optional and not read. An opcode appears at most
// once, and bm and am never together. The clocks are required because an
// entry may turn on the fifty-move rule. ParseSuite validates everything once:
// board.ParseFEN judges the position and clocks, notation.ParseSAN each move,
// so a listed move is always legal. A move listed twice, an empty id, an id
// holding a tab (the report is tab-separated) and an id used twice are
// errors, and every error names its line.
//
// A bm entry is solved when Stone plays a listed move; an am entry when it
// plays any other. An entry settled by a tablebase is solved only when the
// move keeps the tablebase result at the entry's halfmove clock, and the data
// says so with an am list of every move that throws the result: nothing is
// probed at run time.
//
// Run starts the engine and, for each entry in order, sends "ucinewgame",
// then "position fen" and "go nodes 5000000", the fixed budget that makes a
// run deterministic: on one thread the engine searches the same tree on any
// machine, so the same binary always gives the same results, and two runs'
// reports can be compared line by line. A bestmove that is not a legal move
// is an error, never a result. Each result keeps the depth reached: the depth
// of the last scored info line before the bestmove. A search with no scored
// line is an error, because the depth explains a result: a fixed node budget
// reaches different depths as the engine changes. WriteReport writes one
// tab-separated row per entry (id, tag, kind, the listed moves, the move
// played, solved or failed, the depth), the depth last so the earlier columns
// keep their places, and then the summary line, "Suite: <solved>/<entries>
// (<tag> <solved>/<n>, ...), depth <min>-<max>, median <median>", with the
// tags in the order above and only those the suite uses, and the lower middle
// depth as the median of an even count.
package regression
