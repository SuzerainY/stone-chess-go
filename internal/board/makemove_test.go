package board

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	castlingFEN      = "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	blackCastlingFEN = "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1"
	promotionFEN     = "8/4P1k1/8/8/8/8/8/4K3 w - - 5 50"
)

var makeCases = []struct {
	name, before, move, after string
}{
	{
		"a quiet move counts a halfmove",
		startFEN, "g1f3", "rnbqkbnr/pppppppp/8/8/8/5N2/PPPPPPPP/RNBQKB1R b KQkq - 1 1",
	},
	{
		"a double push no pawn can capture sets no en passant square",
		startFEN, "e2e4", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
	},
	{
		"a double push beside an enemy pawn sets the en passant square",
		"4k3/8/8/8/3p4/8/4P3/4K3 w - - 0 1", "e2e4", "4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1",
	},
	{
		"a double push whose only capturer is pinned sets no en passant square",
		"8/8/8/8/k2p3R/8/4P3/4K3 w - - 0 1", "e2e4", "8/8/8/8/k2pP2R/8/8/4K3 b - - 0 1",
	},
	{
		"a double push that gives check keeps the en passant capture that removes the checker",
		"8/8/8/4k3/2p5/8/3P4/4K3 w - - 0 1", "d2d4", "8/8/8/4k3/2pP4/8/8/4K3 b - d3 0 1",
	},
	{
		"a double push that discovers check sets no en passant square",
		"8/8/8/8/3p4/8/R3P2k/4K3 w - - 0 1", "e2e4", "8/8/8/8/3pP3/8/R6k/4K3 b - - 0 1",
	},
	{
		"a double push sets the en passant square when the first capturer tried is pinned",
		"8/8/5B2/8/3p1p2/2k5/4P3/7K w - - 0 1", "e2e4", "8/8/5B2/8/3pPp2/2k5/8/7K b - e3 0 1",
	},
	{
		"a pawn push resets the halfmove clock",
		"4k3/8/8/8/8/8/4P3/4K3 w - - 7 30", "e2e3", "4k3/8/8/8/8/4P3/8/4K3 b - - 0 30",
	},
	{
		"a capture resets the halfmove clock",
		"4k3/8/8/3p4/8/8/8/3QK3 w - - 12 40", "d1d5", "4k3/8/8/3Q4/8/8/8/4K3 b - - 0 40",
	},
	{
		"a Black move advances the fullmove number",
		"4k3/8/8/8/8/8/8/4K3 b - - 3 9", "e8d7", "8/3k4/8/8/8/8/8/4K3 w - - 4 10",
	},
	{
		"White captures en passant",
		"4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1", "d5e6", "4k3/8/4P3/8/8/8/8/4K3 b - - 0 1",
	},
	{
		"Black captures en passant",
		"4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1", "d4e3", "4k3/8/8/8/8/4p3/8/4K3 w - - 0 2",
	},
	{
		"promotion to a queen",
		promotionFEN, "e7e8q", "4Q3/6k1/8/8/8/8/8/4K3 b - - 0 50",
	},
	{
		"promotion to a rook",
		promotionFEN, "e7e8r", "4R3/6k1/8/8/8/8/8/4K3 b - - 0 50",
	},
	{
		"promotion to a bishop",
		promotionFEN, "e7e8b", "4B3/6k1/8/8/8/8/8/4K3 b - - 0 50",
	},
	{
		"promotion to a knight",
		promotionFEN, "e7e8n", "4N3/6k1/8/8/8/8/8/4K3 b - - 0 50",
	},
	{
		"a promotion that captures",
		"3r2k1/4P3/8/8/8/8/8/4K3 w - - 0 1", "e7d8q", "3Q2k1/8/8/8/8/8/8/4K3 b - - 0 1",
	},
	{
		"a promotion that captures the a1 rook removes White's queenside right",
		"4k3/8/8/8/8/8/1p6/R3K3 b Q - 0 1", "b2a1n", "4k3/8/8/8/8/8/8/n3K3 w - - 0 2",
	},
	{
		"White castles kingside",
		castlingFEN, "e1g1", "r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1",
	},
	{
		"White castles queenside",
		castlingFEN, "e1c1", "r3k2r/8/8/8/8/8/8/2KR3R b kq - 1 1",
	},
	{
		"Black castles kingside",
		blackCastlingFEN, "e8g8", "r4rk1/8/8/8/8/8/8/R3K2R w KQ - 1 2",
	},
	{
		"Black castles queenside",
		blackCastlingFEN, "e8c8", "2kr3r/8/8/8/8/8/8/R3K2R w KQ - 1 2",
	},
	{
		"a king move loses both rights",
		castlingFEN, "e1f1", "r3k2r/8/8/8/8/8/8/R4K1R b kq - 1 1",
	},
	{
		"moving the h1 rook loses the kingside right",
		castlingFEN, "h1g1", "r3k2r/8/8/8/8/8/8/R3K1R1 b Qkq - 1 1",
	},
	{
		"moving the a1 rook loses the queenside right",
		castlingFEN, "a1b1", "r3k2r/8/8/8/8/8/8/1R2K2R b Kkq - 1 1",
	},
	{
		"capturing the h8 rook clears Black's kingside right",
		castlingFEN, "h1h8", "r3k2R/8/8/8/8/8/8/R3K3 b Qq - 0 1",
	},
	{
		"capturing the a8 rook clears Black's queenside right",
		castlingFEN, "a1a8", "R3k2r/8/8/8/8/8/8/4K2R b Kk - 0 1",
	},
	{
		"capturing the h1 rook clears White's kingside right",
		blackCastlingFEN, "h8h1", "r3k3/8/8/8/8/8/8/R3K2r w Qq - 0 2",
	},
	{
		"capturing the a1 rook clears White's queenside right",
		blackCastlingFEN, "a8a1", "4k2r/8/8/8/8/8/8/r3K2R w Kk - 0 2",
	},
	{
		"the halfmove clock reaches its maximum",
		"4k3/8/8/8/8/8/8/4K3 w - - 65534 9", "e1d1", "4k3/8/8/8/8/8/8/3K4 b - - 65535 9",
	},
	{
		"the halfmove clock stays at its maximum",
		"4k3/8/8/8/8/8/8/4K3 w - - 65535 9", "e1d1", "4k3/8/8/8/8/8/8/3K4 b - - 65535 9",
	},
	{
		"a pawn move resets a saturated halfmove clock",
		"4k3/8/8/8/8/8/4P3/4K3 w - - 65535 9", "e2e4", "4k3/8/8/8/4P3/8/8/4K3 b - - 0 9",
	},
	{
		"the fullmove number stays at its maximum",
		"4k3/8/8/8/8/8/8/4K3 b - - 0 65535", "e8d8", "3k4/8/8/8/8/8/8/4K3 w - - 1 65535",
	},
	{
		"both clocks stay at their maximum",
		"4k3/8/8/8/8/8/8/4K3 b - - 65535 65535", "e8d8", "3k4/8/8/8/8/8/8/4K3 w - - 65535 65535",
	},
}

func findMove(t testing.TB, p *Position, uci string) chess.Move {
	t.Helper()
	for _, m := range legalMoves(p) {
		if m.String() == uci {
			return m
		}
	}
	t.Fatalf("%s is not a legal move in %q", uci, p.FEN())
	return 0
}

func checkMakeUnmake(t *testing.T, p *Position, m chess.Move) {
	t.Helper()
	before := *p
	u := p.Make(m)
	checkInvariants(t, p)
	checkChanges(t, &before, m, p)
	if p.hash != p.computeHash() {
		t.Fatalf("%v from %q: hash %#016x, from scratch %#016x", m, before.FEN(), p.hash, p.computeHash())
	}
	p.Unmake(m, u)
	if *p != before {
		t.Fatalf("%v from %q: unmake gives %q", m, before.FEN(), p.FEN())
	}
}

func TestMakeWritesTheExpectedPosition(t *testing.T) {
	for _, c := range makeCases {
		p := mustParse(t, c.before)
		m := findMove(t, &p, c.move)
		checkMakeUnmake(t, &p, m)
		p.Make(m)
		if got, want := p.FEN(), c.after; got != want {
			t.Errorf("%s: %s from %q gives %q, want %q", c.name, c.move, c.before, got, want)
		}
		if want := mustParse(t, c.after).hash; p.hash != want {
			t.Errorf("%s: hash %#016x, parsing the result gives %#016x", c.name, p.hash, want)
		}
	}
}

func TestRookOffItsCornerAndBackKeepsTheRightLost(t *testing.T) {
	start := mustParse(t, castlingFEN)
	p := start
	var made []madeMove
	for _, uci := range []string{"a1a2", "a8a7", "a2a1", "a7a8"} {
		m := findMove(t, &p, uci)
		made = append(made, madeMove{m, p.Make(m)})
	}
	if got, want := p.FEN(), "r3k2r/8/8/8/8/8/8/R3K2R w Kk - 4 3"; got != want {
		t.Fatalf("a1a2 a8a7 a2a1 a7a8 gives %q, want %q", got, want)
	}
	if p.hash == start.hash {
		t.Fatal("the rights lost by the rooks do not change the hash")
	}
	for _, mm := range slices.Backward(made) {
		p.Unmake(mm.move, mm.undo)
	}
	if p != start {
		t.Fatalf("unmaking all four moves gives %q", p.FEN())
	}
}

func TestMakeRecordsThePreviousHashInTheHistory(t *testing.T) {
	p := mustParse(t, startFEN)
	previous := p.hash
	p.Make(findMove(t, &p, "e2e4"))
	if p.history.plies != 1 || p.history.keys[0] != previous {
		t.Fatalf("history after one move: plies %d, first key %#016x, want 1 and %#016x",
			p.history.plies, p.history.keys[0], previous)
	}
}

type moveCoverage struct {
	kinds              [chess.NumMoveKinds]int
	promotionCaptures  int
	cornerRookCaptures int
}

func (c *moveCoverage) count(p *Position, m chess.Move) {
	c.kinds[m.Kind()]++
	if !p.IsCapture(m) {
		return
	}
	if m.Kind() == chess.Promotion {
		c.promotionCaptures++
	}
	if p.board[m.To()].Type() == chess.Rook && p.layout.lost[m.To()] != NoCastling {
		c.cornerRookCaptures++
	}
}

type madeMove struct {
	move chess.Move
	undo Undo
}

const (
	playoutSeed         = 0x6d616b65756e6d6b
	playoutsPerPosition = 6
	playoutPlies        = 300
)

var saturatedClockFENs = []string{
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 65535 65535",
	"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 65535 65535",
}

func playout(t *testing.T, p *Position, rng *chess.SplitMix, coverage *moveCoverage) {
	t.Helper()
	root := *p
	var made []madeMove
	for range playoutPlies {
		moves := legalMoves(p)
		if len(moves) == 0 {
			break
		}
		for _, m := range moves {
			coverage.count(p, m)
			checkMakeUnmake(t, p, m)
		}
		m := moves[rng.Next()%uint64(len(moves))]
		made = append(made, madeMove{m, p.Make(m)})
	}
	for _, mm := range slices.Backward(made) {
		p.Unmake(mm.move, mm.undo)
	}
	if *p != root {
		t.Fatalf("unmaking a %d-ply playout from %q gives %q", len(made), root.FEN(), p.FEN())
	}
}

func TestMakeThenUnmakeRestoresEveryPositionOfRandomPlayouts(t *testing.T) {
	rng := chess.SplitMix(playoutSeed)
	var coverage moveCoverage
	for _, fen := range slices.Concat(perftFENs, saturatedClockFENs) {
		for range playoutsPerPosition {
			p := mustParse(t, fen)
			playout(t, &p, &rng, &coverage)
		}
	}
	for kind, n := range coverage.kinds {
		if n == 0 {
			t.Errorf("no move of kind %d was checked", kind)
		}
	}
	if coverage.promotionCaptures == 0 || coverage.cornerRookCaptures == 0 {
		t.Errorf("coverage %+v lacks promotion captures or rook captures on a corner", coverage)
	}
}

func everyPerftMove(t testing.TB) ([]Position, [][]chess.Move) {
	positions := make([]Position, len(perftFENs))
	moves := make([][]chess.Move, len(perftFENs))
	for i, fen := range perftFENs {
		p, err := ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		positions[i], moves[i] = p, legalMoves(&p)
	}
	return positions, moves
}

func makeUnmakeAll(positions []Position, moves [][]chess.Move) {
	for i := range positions {
		for _, m := range moves[i] {
			u := positions[i].Make(m)
			positions[i].Unmake(m, u)
		}
	}
}

func TestMakeAndUnmakeDoNotAllocate(t *testing.T) {
	positions, moves := everyPerftMove(t)
	if allocs := testing.AllocsPerRun(100, func() { makeUnmakeAll(positions, moves) }); allocs != 0 {
		t.Fatalf("make and unmake allocate %v times per run", allocs)
	}
}

func BenchmarkMakeUnmake(b *testing.B) {
	positions, moves := everyPerftMove(b)
	total := 0
	for _, ms := range moves {
		total += len(ms)
	}
	for b.Loop() {
		makeUnmakeAll(positions, moves)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*total), "ns/move")
}

func TestUndoFitsInSixteenBytes(t *testing.T) {
	const want = 16
	if got := reflect.TypeFor[Undo]().Size(); got != want {
		t.Fatalf("Undo is %d bytes, want %d", got, want)
	}
}

func TestSaturatingAddStopsAtTheClockMaximum(t *testing.T) {
	cases := []struct{ clock, n, want uint16 }{
		{0, 0, 0},
		{0, 1, 1},
		{7, 0, 7},
		{math.MaxUint16 - 1, 1, math.MaxUint16},
		{math.MaxUint16, 1, math.MaxUint16},
		{math.MaxUint16, 0, math.MaxUint16},
	}
	for _, c := range cases {
		if got := saturatingAdd(c.clock, c.n); got != c.want {
			t.Errorf("saturatingAdd(%d, %d) = %d, want %d", c.clock, c.n, got, c.want)
		}
	}
}
