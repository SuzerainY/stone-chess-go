package board

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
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
	positions int
	kinds     [chess.NumMoveKinds]int
}

func crossCheckPlayout(t *testing.T, p *Position, rng *chess.SplitMix, stats *crossCheckStats) {
	t.Helper()
	for range crossCheckPlies {
		got, want := generated(p), slices.Sorted(slices.Values(legalMoves(p)))
		if !slices.Equal(got, want) {
			t.Fatalf("%q: generated %v, oracle %v", p.FEN(), got, want)
		}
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
