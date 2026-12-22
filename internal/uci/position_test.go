package uci

import (
	"os"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	startFEN       = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	rejectedPrefix = "info string position rejected: "
	knightShuffle  = " g1f3 g8f6 f3g1 f6g8"
	shuffleRounds  = 75
)

type engineOutput struct {
	*Engine

	out *syncBuffer
}

func newEngine() engineOutput {
	var out syncBuffer
	return engineOutput{New(strings.NewReader(""), &out), &out}
}

func (e engineOutput) lines() []string {
	return strings.Split(strings.TrimSuffix(e.out.String(), "\n"), "\n")
}

var positionCases = []struct {
	name, command, fen string
}{
	{"start position", "position startpos", startFEN},
	{"empty move list", "position startpos moves", startFEN},
	{
		"moves from the start position", "position startpos moves e2e4 e7e5",
		"rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2",
	},
	{"six-field fen", "position fen 4k3/8/8/8/8/8/8/4K2R w K - 7 40", "4k3/8/8/8/8/8/8/4K2R w K - 7 40"},
	{
		"a high halfmove clock as written", "position fen 4k3/8/8/3K4/4P3/8/8/8 w - - 60 1",
		"4k3/8/8/3K4/4P3/8/8/8 w - - 60 1",
	},
	{
		"a quiet move counts on from the clock as written",
		"position fen 1K1k4/1P6/8/8/8/8/r7/2R5 w - - 70 1 moves c1c4", "1K1k4/1P6/8/8/2R5/8/r7/8 b - - 71 1",
	},
	{
		"four-field fen then moves", "position fen r3k2r/8/8/8/8/8/8/R3K2R w KQkq - moves e1g1 e8c8",
		"2kr3r/8/8/8/8/8/8/R4RK1 w - - 2 2",
	},
	{
		"en passant", "position startpos moves e2e4 a7a6 e4e5 d7d5 e5d6",
		"rnbqkbnr/1pp1pppp/p2P4/8/8/8/PPPP1PPP/RNBQKBNR b KQkq - 0 3",
	},
	{"underpromotion", "position fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1 moves a7a8n", "N3k3/8/8/8/8/8/8/4K3 b - - 0 1"},
	{"queen promotion", "position fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1 moves a7a8q", "Q3k3/8/8/8/8/8/8/4K3 b - - 0 1"},
	{
		"en passant square in the fen then the capture", "position fen 4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1 moves d4e3",
		"4k3/8/8/8/8/4p3/8/4K3 w - - 0 2",
	},
	{
		"trailing carriage return", "position startpos moves e2e4\r",
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
	},
	{
		"tabs and repeated spaces", "position\tstartpos  moves \t e2e4  ",
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
	},
}

func TestPositionSetsTheBoard(t *testing.T) {
	for _, c := range positionCases {
		t.Run(c.name, func(t *testing.T) {
			e := newEngine()
			e.handle(c.command)
			if got := e.pos.FEN(); got != c.fen || e.out.Len() != 0 {
				t.Fatalf("FEN = %q with output %q, want %q and no output", got, e.out.String(), c.fen)
			}
		})
	}
}

func TestEngineStartsAtTheStartPosition(t *testing.T) {
	if got := newEngine().pos; got != board.StartPosition() {
		t.Fatalf("position = %q, want the start position", got.FEN())
	}
}

func TestNewGameResetsToTheStartPosition(t *testing.T) {
	e := newEngine()
	e.handle("position startpos moves e2e4")
	e.handle("ucinewgame")
	if e.pos != board.StartPosition() {
		t.Fatalf("position after ucinewgame = %q, want the start position", e.pos.FEN())
	}
}

var rejectedCases = []struct {
	name, command, reason string
}{
	{"no arguments", "position", `setup ""`},
	{"unknown setup", "position somewhere", `setup "somewhere"`},
	{"move without the moves keyword", "position startpos e2e4", `setup "startpos e2e4"`},
	{"fen without fields", "position fen", "wrong number of fields"},
	{"fen without kings", "position fen 8/8/8/8/8/8/8/8 w - - 0 1", "illegal position"},
	{"unparsable move", "position startpos moves e2e4 e7e5 g1f3 xyz", `move 4 "xyz"`},
	{"illegal move", "position startpos moves e2e5", `move 1 "e2e5"`},
	{"move by the side not to move", "position startpos moves e7e5", `move 1 "e7e5"`},
	{"null move", "position startpos moves e2e4 0000", `move 2 "0000"`},
	{"uppercase promotion", "position fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1 moves a7a8Q", `move 1 "a7a8Q"`},
	{"castling as king takes rook", "position fen r3k2r/8/8/8/8/8/8/R3K2R w KQkq - moves e1h1", `move 1 "e1h1"`},
	{"second moves keyword", "position startpos moves e2e4 moves e7e5", `move 2 "moves"`},
}

func TestRejectedPositionKeepsPrevious(t *testing.T) {
	for _, c := range rejectedCases {
		t.Run(c.name, func(t *testing.T) {
			e := newEngine()
			e.handle("position startpos moves d2d4")
			previous := e.pos
			e.handle(c.command)
			if e.pos != previous {
				t.Errorf("position = %q, want the previous %q", e.pos.FEN(), previous.FEN())
			}
			got := e.lines()
			if len(got) != 1 || !strings.HasPrefix(got[0], rejectedPrefix) || !strings.Contains(got[0], c.reason) {
				t.Errorf("output %q, want one %q line containing %q", got, rejectedPrefix, c.reason)
			}
		})
	}
}

func TestPositionPlaysPastTheKeyRingWrap(t *testing.T) {
	e := newEngine()
	e.handle("position startpos moves" + strings.Repeat(knightShuffle, shuffleRounds))
	const want = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 300 151"
	if got := e.pos.FEN(); got != want {
		t.Fatalf("FEN = %q, want %q", got, want)
	}
	if got := e.pos.Perft(3); got != 8902 {
		t.Fatalf("Perft(3) = %d, want 8902", got)
	}
}

var longGameSpecialMoves = []struct {
	ply  int
	text string
	kind chess.MoveKind
}{
	{22, "e8c8", chess.Castling},
	{37, "e1g1", chess.Castling},
	{68, "f4e3", chess.EnPassant},
	{76, "f2e1n", chess.Promotion},
	{127, "d7d8b", chess.Promotion},
	{258, "a2a1b", chess.Promotion},
	{262, "c2c1r", chess.Promotion},
}

func readLongGame(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/long_game.txt")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

func TestLongGameHasEverySpecialMove(t *testing.T) {
	moves := readLongGame(t)
	p := board.StartPosition()
	kinds := make([]chess.MoveKind, len(moves)+1)
	for i, text := range moves {
		m, err := legalMove(&p, text)
		if err != nil {
			t.Fatalf("ply %d: %v", i+1, err)
		}
		kinds[i+1] = m.Kind()
		p.Make(m)
	}
	for _, s := range longGameSpecialMoves {
		if moves[s.ply-1] != s.text || kinds[s.ply] != s.kind {
			t.Errorf("ply %d = %s of kind %d, want %s of kind %d", s.ply, moves[s.ply-1], kinds[s.ply], s.text, s.kind)
		}
	}
}

func TestPositionPlaysALongGameWithEverySpecialMove(t *testing.T) {
	moves := readLongGame(t)
	e := newEngine()
	e.handle("position startpos moves " + strings.Join(moves, " "))
	const want = "5k2/6r1/2n3P1/1R5p/8/3K4/3b4/4r3 w - - 13 151"
	if got := e.pos.FEN(); len(moves) != 300 || got != want {
		t.Fatalf("%d plies to FEN %q, want 300 plies to %q", len(moves), got, want)
	}
	if got := e.pos.Perft(4); got != 328469 {
		t.Fatalf("Perft(4) = %d, want 328469", got)
	}
}

var positionSeeds = []string{
	"startpos",
	"startpos moves",
	"startpos moves e2e4 e7e5 g1f3",
	"fen r3k2r/8/8/8/8/8/8/R3K2R w KQkq - moves e1g1 e8c8",
	"fen 4k3/P7/8/8/8/8/8/4K3 w - - 0 1 moves a7a8n",
	"fen 4k3/8/8/8/8/8/8/4K3 b - - 0 65535 moves e8d8",
	"startpos moves e2e4 a7a6 e4e5 d7d5 e5d6",
	"fen 8/8/8/8/8/8/8/8 w - - 0 1",
	"startpos moves e2e4 0000",
	"",
}

func FuzzPositionCommand(f *testing.F) {
	for _, s := range positionSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, args string) {
		e := newEngine()
		e.handle("position startpos moves d2d4")
		previous := e.pos
		e.handle("position " + args)
		if e.out.Len() != 0 {
			checkRejected(t, e, &previous)
			return
		}
		checkRoundTrip(t, &e.pos)
	})
}

func checkRejected(t *testing.T, e engineOutput, previous *board.Position) {
	t.Helper()
	if got := e.lines(); len(got) != 1 || !strings.HasPrefix(got[0], rejectedPrefix) {
		t.Fatalf("output %q, want one %q line", got, rejectedPrefix)
	}
	if e.pos != *previous {
		t.Fatalf("rejected command changed the position to %q", e.pos.FEN())
	}
}

func checkRoundTrip(t *testing.T, p *board.Position) {
	t.Helper()
	fen := p.FEN()
	q, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatalf("ParseFEN(%q): %v", fen, err)
	}
	if got := q.FEN(); got != fen {
		t.Fatalf("FEN %q reads back as %q", fen, got)
	}
}
