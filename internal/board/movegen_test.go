package board

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var moveCountCases = []struct {
	name, fen string
	moves     int
}{
	{"double check allows only king moves", "k7/8/8/8/8/3n4/8/r3K2R w K - 0 1", 2},
	{"en passant captures the checking pawn", "8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1", 9},
	{"a double push blocks a rank check", "8/8/8/8/r6K/8/4P3/k7 w - - 0 1", 5},
	{"two en passant capturers, one pinned on its file", "3k4/8/8/8/3pPp2/8/8/3RK3 b - e3 0 1", 8},
	{"an en passant capturer pinned along the capture diagonal", "8/8/8/6k1/4Pp2/8/8/2B1K3 b - e3 0 1", 7},
	{"two en passant capturers, one pinned on a diagonal", "8/8/5B2/8/3pPp2/2k5/8/7K b - e3 0 1", 9},
	{"a pinned pawn promotes by capturing its pinner", "4k2b/6P1/8/8/8/8/8/K7 w - - 0 1", 7},
	{"queenside castling with b1 attacked", "1r2k3/8/8/8/8/8/8/R3K2R w KQ - 0 1", 26},
	{"the 218-move position", "R6R/3Q4/1Q4Q1/4Q3/2Q4Q/Q4Q2/pp1Q4/kBNN1KB1 w - - 0 1", 218},
	{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", 0},
	{"checkmate", "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", 0},
}

func generated(p *Position) []chess.Move {
	var list MoveList
	p.GenerateLegal(&list)
	return slices.Sorted(slices.Values(list.Moves()))
}

func TestGenerateLegalCountsTheEdgeCases(t *testing.T) {
	for _, c := range moveCountCases {
		p := mustParse(t, c.fen)
		if got := generated(&p); len(got) != c.moves {
			t.Errorf("%s: %q has %d moves %v, want %d", c.name, c.fen, len(got), got, c.moves)
		}
	}
}

var pinCases = []struct {
	name, fen string
	color     chess.Color
	pinned    chess.Bitboard
}{
	{"a rook pins the knight on its file", "4r1k1/8/8/8/4N3/8/8/4K3 w - - 0 1", chess.White, chess.E4.Bitboard()},
	{"an enemy piece between means no pin", "4r1k1/8/4p3/8/4N3/8/8/4K3 w - - 0 1", chess.White, 0},
	{"two own pieces between means no pin", "4r1k1/8/8/4B3/4N3/8/8/4K3 w - - 0 1", chess.White, 0},
	{"a bishop pins on a diagonal", "6k1/8/8/b7/8/2N5/8/4K3 w - - 0 1", chess.White, chess.C3.Bitboard()},
	{"a rook on a diagonal pins nothing", "6k1/8/8/r7/8/2N5/8/4K3 w - - 0 1", chess.White, 0},
	{"pins against Black's king", "4k3/8/4n3/8/8/8/8/4R1K1 w - - 0 1", chess.Black, chess.E6.Bitboard()},
}

func TestPinnedFindsOnlySoleBlockers(t *testing.T) {
	for _, c := range pinCases {
		p := mustParse(t, c.fen)
		if got := p.pinned(c.color); got != c.pinned {
			t.Errorf("%s: pinned %#x, want %#x", c.name, got, c.pinned)
		}
	}
}

const (
	crossCheckSeed     = 0x6d6f766567656e21
	crossCheckPlayouts = 16
	crossCheckPlies    = 200
)

type crossCheckStats struct {
	positions  int
	kinds      [chess.NumMoveKinds]int
	noisyKinds [chess.NumMoveKinds]int
}

func crossCheckPlayout(t *testing.T, p *Position, rng *chess.SplitMix, stats *crossCheckStats) {
	t.Helper()
	for range crossCheckPlies {
		got, want := generated(p), slices.Sorted(slices.Values(legalMoves(p)))
		if !slices.Equal(got, want) {
			t.Fatalf("%q: generated %v, oracle %v", p.FEN(), got, want)
		}
		crossCheckNoisy(t, p, got, stats)
		crossCheckQuiet(t, p, got)
		if len(got) == 0 {
			return
		}
		stats.positions++
		for _, m := range got {
			stats.kinds[m.Kind()]++
		}
		p.Make(got[rng.Next()%uint64(len(got))])
	}
}

func crossCheckStarts() []string {
	starts := append([]string(nil), perftFENs...)
	for _, c := range moveCountCases {
		starts = append(starts, c.fen)
	}
	return starts
}

func TestGenerateLegalMatchesTheOracleOnRandomPlayouts(t *testing.T) {
	rng := chess.SplitMix(crossCheckSeed)
	var stats crossCheckStats
	for _, fen := range crossCheckStarts() {
		for range crossCheckPlayouts {
			p := mustParse(t, fen)
			crossCheckPlayout(t, &p, &rng, &stats)
		}
	}
	if noisy := stats.noisyKinds; noisy[chess.Normal]*noisy[chess.Promotion]*noisy[chess.EnPassant] == 0 {
		t.Fatalf("cross-check missed a noisy move kind: %v", noisy)
	}
	if slices.Contains(stats.kinds[:], 0) {
		t.Fatalf("cross-check over %d positions missed a move kind: %v", stats.positions, stats.kinds)
	}
	t.Logf("cross-check: %d positions, moves by kind %v", stats.positions, stats.kinds)
}

func TestGenerateLegalDoesNotAllocate(t *testing.T) {
	positions, _ := everyPerftMove(t)
	var list MoveList
	allocs := testing.AllocsPerRun(100, func() {
		for i := range positions {
			positions[i].GenerateLegal(&list)
		}
	})
	if allocs != 0 {
		t.Fatalf("GenerateLegal allocates %v times per run", allocs)
	}
}

func BenchmarkGenerateLegal(b *testing.B) {
	positions, _ := everyPerftMove(b)
	var list MoveList
	for b.Loop() {
		for i := range positions {
			positions[i].GenerateLegal(&list)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(positions)), "ns/position")
}

func isNoisy(p *Position, m chess.Move) bool {
	if m.Kind() == chess.Promotion {
		return m.Promotion() == chess.Queen
	}
	return p.IsCapture(m)
}

func crossCheckNoisy(t *testing.T, p *Position, legal []chess.Move, stats *crossCheckStats) {
	t.Helper()
	var list MoveList
	p.GenerateNoisy(&list)
	got := slices.Sorted(slices.Values(list.Moves()))
	want := slices.DeleteFunc(slices.Clone(legal), func(m chess.Move) bool { return !isNoisy(p, m) })
	if !slices.Equal(got, want) {
		t.Fatalf("%q: noisy moves %v, want the legal captures and queen promotions %v", p.FEN(), got, want)
	}
	for _, m := range got {
		stats.noisyKinds[m.Kind()]++
	}
}

func TestGenerateNoisyKeepsOnlyCapturesAndQueenPromotions(t *testing.T) {
	tests := []struct {
		name, fen string
		want      []string
	}{
		{"a quiet push promotes to a queen only", "8/4P3/8/8/8/8/k7/4K3 w - - 0 1", []string{"e7e8q"}},
		{"a capture promotes to a queen only", "3r4/4P3/8/8/8/8/k7/4K3 w - - 0 1", []string{"e7d8q", "e7e8q"}},
		{"castling and quiet moves are left out", "4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1", nil},
		{"en passant is a capture", "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", []string{"e5d6"}},
		{"in check only captures that evade", "4k3/8/8/p7/8/3n4/8/R3K3 w - - 0 1", nil},
		{"the king captures an unguarded checker", "4k3/8/8/8/8/8/3q4/4K3 w - - 0 1", []string{"e1d2"}},
	}
	for _, tt := range tests {
		p := mustParse(t, tt.fen)
		var list MoveList
		p.GenerateNoisy(&list)
		got := make([]string, 0, list.Len())
		for _, m := range list.Moves() {
			got = append(got, m.String())
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: noisy moves %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestNoisyAndQuietMovesSplitTheLegalMovesWhereCastlingIsLegal(t *testing.T) {
	for _, fen := range []string{
		castlingFEN,
		blackCastlingFEN,
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"1r2k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
		"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	} {
		p := mustParse(t, fen)
		legal := slices.Sorted(slices.Values(legalMoves(&p)))
		if !slices.ContainsFunc(legal, func(m chess.Move) bool { return m.Kind() == chess.Castling }) {
			t.Fatalf("%q: no legal castling move to check", fen)
		}
		var list MoveList
		p.GenerateNoisy(&list)
		noisy := slices.Sorted(slices.Values(list.Moves()))
		quiet := slices.DeleteFunc(slices.Clone(legal), func(m chess.Move) bool { return slices.Contains(noisy, m) })
		if slices.ContainsFunc(noisy, func(m chess.Move) bool { return m.Kind() == chess.Castling }) {
			t.Errorf("%q: noisy moves %v include castling", fen, noisy)
		}
		if got := slices.Sorted(slices.Values(slices.Concat(noisy, quiet))); !slices.Equal(got, legal) {
			t.Errorf("%q: noisy %v and quiet %v do not make the legal moves %v", fen, noisy, quiet, legal)
		}
	}
}

func TestGenerateNoisyDoesNotAllocate(t *testing.T) {
	positions, _ := everyPerftMove(t)
	var list MoveList
	allocs := testing.AllocsPerRun(100, func() {
		for i := range positions {
			positions[i].GenerateNoisy(&list)
		}
	})
	if allocs != 0 {
		t.Fatalf("GenerateNoisy allocates %v times per run", allocs)
	}
}

func BenchmarkGenerateNoisy(b *testing.B) {
	positions, _ := everyPerftMove(b)
	var list MoveList
	for b.Loop() {
		for i := range positions {
			positions[i].GenerateNoisy(&list)
		}
	}
}

func crossCheckQuiet(t *testing.T, p *Position, legal []chess.Move) {
	t.Helper()
	var noisy, quiet MoveList
	p.GenerateNoisy(&noisy)
	p.GenerateQuiet(&quiet)
	got := slices.Sorted(slices.Values(slices.Concat(noisy.Moves(), quiet.Moves())))
	if !slices.Equal(got, legal) {
		t.Fatalf("%q: noisy %v and quiet %v do not make the legal moves %v",
			p.FEN(), noisy.Moves(), quiet.Moves(), legal)
	}
	for _, m := range legal {
		if !p.IsLegal(m) {
			t.Fatalf("%q: IsLegal(%v) = false for a legal move", p.FEN(), m)
		}
	}
}

func TestGenerateQuietKeepsTheMovesGenerateNoisyLeaves(t *testing.T) {
	tests := []struct {
		name, fen string
		want      []string
	}{
		{"a push underpromotes", "8/4P3/8/8/8/8/k7/4K3 w - - 0 1", []string{
			"e1d1", "e1d2", "e1e2", "e1f1", "e1f2", "e7e8b", "e7e8n", "e7e8r",
		}},
		{"a capture underpromotes", "3rk3/4P3/8/8/8/8/8/K7 w - - 0 1", []string{
			"a1a2", "a1b1", "a1b2", "e7d8b", "e7d8n", "e7d8r",
		}},
		{"castling is quiet", "4k3/8/8/8/8/8/P7/R3K3 w Q - 0 1", []string{
			"a1b1", "a1c1", "a1d1", "a2a3", "a2a4", "e1c1", "e1d1", "e1d2", "e1e2", "e1f1", "e1f2",
		}},
		{"captures and en passant are left out", "4k3/8/5n2/3pP3/8/8/8/4K3 w - d6 0 1", []string{
			"e1d1", "e1d2", "e1e2", "e1f1", "e1f2", "e5e6",
		}},
		{"in check only quiet evasions", "4k3/8/8/8/8/8/3q4/R3K3 w - - 0 1", []string{"e1f1"}},
		{"in double check only king steps", "4k3/8/8/8/8/5n2/8/4K2r w - - 0 1", []string{"e1e2", "e1f2"}},
	}
	for _, tt := range tests {
		p := mustParse(t, tt.fen)
		var list MoveList
		p.GenerateQuiet(&list)
		got := make([]string, 0, list.Len())
		for _, m := range list.Moves() {
			got = append(got, m.String())
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: quiet moves %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestGenerateQuietDoesNotAllocate(t *testing.T) {
	positions, _ := everyPerftMove(t)
	var list MoveList
	allocs := testing.AllocsPerRun(100, func() {
		for i := range positions {
			positions[i].GenerateQuiet(&list)
		}
	})
	if allocs != 0 {
		t.Fatalf("GenerateQuiet allocates %v times per run", allocs)
	}
}

func BenchmarkGenerateQuiet(b *testing.B) {
	positions, _ := everyPerftMove(b)
	var list MoveList
	for b.Loop() {
		for i := range positions {
			positions[i].GenerateQuiet(&list)
		}
	}
}
