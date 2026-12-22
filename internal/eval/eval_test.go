package eval

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

var referenceScores = []struct {
	name string
	fen  string
	want int
}{
	{"S1", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 12},
	{"S2", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq - 0 1", 12},
	{"S3", "r1bqk2r/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQK2R w KQkq - 6 5", 12},
	{"S4", "4k3/pp3ppp/8/8/8/8/PP3PPP/4K3 w - - 0 1", 0},
	{"S5", "3r2k1/5ppp/8/8/8/8/5PPP/3R2K1 b - - 0 1", 2},
	{"F1", "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4", 3},
	{"F1 mirrored", "rnbqk2r/pppp1ppp/5n2/2b1p3/4P3/2N2N2/PPPP1PPP/R1BQKB1R b KQkq - 4 4", 3},
	{"F2", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 78},
	{"F2 mirrored", "r3k2r/pppbbppp/2n2q1P/1P2p3/3pn3/BN2PNP1/P1PPQPB1/R3K2R b KQkq - 0 1", 78},
	{"F3", "rnbqkbnr/ppp1p1pp/8/3pPp2/8/8/PPPP1PPP/RNBQKBNR w KQkq f6 0 3", 40},
	{"F3 mirrored", "rnbqkbnr/pppp1ppp/8/8/3PpP2/8/PPP1P1PP/RNBQKBNR b KQkq f3 0 3", 40},
	{"F4", "8/5k2/8/2P5/8/8/5K2/8 w - - 0 1", 163},
	{"F4 mirrored", "8/5k2/8/8/2p5/8/5K2/8 b - - 0 1", 163},
	{"F5", "7k/8/5K2/8/8/8/8/1R6 w - - 0 1", 842},
	{"F5 mirrored", "1r6/8/8/8/8/5k2/8/7K b - - 0 1", 842},
	{"F6", "7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", 1098},
	{"F6 mirrored", "2b1kn2/8/8/8/8/8/8/7K b - - 0 1", 1098},
	{"F7", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", 54},
	{"F7 mirrored", "r3k3/8/8/8/2B5/8/8/4K3 b - - 0 1", 54},
	{"F8", "r1bqkbnr/1pp2ppp/p1p5/4p3/4P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 0 5", -64},
	{"F8 mirrored", "rnbqk2r/pppp1ppp/5n2/4p3/4P3/P1P5/1PP2PPP/R1BQKBNR b KQkq - 0 5", -64},
	{"T1", "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R b KQkq - 4 4", 21},
	{"O1A", "r1bqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 251},
	{"O1B", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 12},
	{"O2A", "4k3/1P6/8/8/8/8/8/4K3 w - - 0 1", 298},
	{"O2B", "4k3/8/8/8/8/8/1P6/4K3 w - - 0 1", 96},
	{"O3A", "k7/8/8/8/8/8/7Q/4K3 w - - 0 1", 1227},
	{"O3B", "8/8/8/3k4/8/8/7Q/4K3 w - - 0 1", 1155},
	{"O4A", "4k3/8/4K3/8/8/8/8/R7 w - - 0 1", 793},
	{"O4B", "4k3/8/8/8/8/8/8/R3K3 w - - 0 1", 747},
	{"O5A", "7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", 1098},
	{"O5B", "k7/8/8/8/8/8/8/2B1KN2 w - - 0 1", 810},
	{"O6A", "r1bq1rk1/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQ1RK1 w - - 8 6", 12},
	{"O6B", "r1bq1rk1/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQK2R w KQ - 8 6", -48},
	{"O7A", "rnbqkbnr/pppppppp/8/8/8/2N5/PPPPPPPP/R1BQKBNR b KQkq - 1 1", -41},
	{"O7B", "rnbqkbnr/pppppppp/8/8/8/N7/PPPPPPPP/R1BQKBNR b KQkq - 1 1", -4},
	{"O8A", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1", -65},
	{"O8B", "rnbqkbnr/pppppppp/8/8/P7/8/1PPPPPPP/RNBQKBNR b KQkq - 0 1", -10},
	{"O9A", "4k3/8/8/2b5/8/8/4P3/R3K3 w - - 0 1", 301},
	{"O9B", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", 54},
	{"O10A", "8/pp3ppp/4k3/8/3K4/8/PP3PPP/8 w - - 0 1", 8},
	{"O10B", "8/pp3ppp/4k3/8/8/8/PP3PPP/7K w - - 0 1", -76},
}

func TestEvaluateMatchesTheReferenceSpec(t *testing.T) {
	for _, tt := range referenceScores {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := Evaluate(&p); got != tt.want {
				t.Errorf("Evaluate(%q) = %d, want %d", tt.fen, got, tt.want)
			}
		})
	}
}

func TestMirroredPositionsScoreTheSameForTheSideToMove(t *testing.T) {
	fens := append([]string{}, testFENs...)
	for _, tt := range referenceScores {
		fens = append(fens, tt.fen)
	}
	for _, fen := range fens {
		p, mirrored := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		if got, want := Evaluate(&mirrored), Evaluate(&p); got != want {
			t.Errorf("Evaluate(%q) = %d, but its mirror scores %d", fen, want, got)
		}
	}
}

var sideToggles = []struct{ whiteToMove, blackToMove string }{
	{
		"r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4",
		"r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R b KQkq - 4 4",
	},
	{
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R b KQkq - 0 1",
	},
	{"7k/8/5K2/8/8/8/8/1R6 w - - 0 1", "7k/8/5K2/8/8/8/8/1R6 b - - 0 1"},
	{"7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", "7k/8/8/8/8/8/8/2B1KN2 b - - 0 1"},
	{"4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1", "4k3/8/8/2b5/8/8/8/R3K3 b - - 0 1"},
	{"3r2k1/5ppp/8/8/8/8/5PPP/3R2K1 w - - 0 1", "3r2k1/5ppp/8/8/8/8/5PPP/3R2K1 b - - 0 1"},
}

func TestSwitchingTheSideToMoveSumsToTwiceTheTempo(t *testing.T) {
	for _, tt := range sideToggles {
		white, black := mustParse(t, tt.whiteToMove), mustParse(t, tt.blackToMove)
		if got, want := Evaluate(&white)+Evaluate(&black), 2*tempo(Phase(&white)); got != want {
			t.Errorf("%q scores %d for White and %d for Black, summing to %d, want %d",
				tt.whiteToMove, Evaluate(&white), Evaluate(&black), got, want)
		}
	}
}

var betterForWhite = []struct{ name, better, worse string }{
	{
		"an extra knight (O1)",
		"r1bqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	},
	{"an advanced passed pawn (O2)", "4k3/1P6/8/8/8/8/8/4K3 w - - 0 1", "4k3/8/8/8/8/8/1P6/4K3 w - - 0 1"},
	{"the bare king in the corner (O3)", "k7/8/8/8/8/8/7Q/4K3 w - - 0 1", "8/8/8/3k4/8/8/7Q/4K3 w - - 0 1"},
	{"the attacking king closer (O4)", "4k3/8/4K3/8/8/8/8/R7 w - - 0 1", "4k3/8/8/8/8/8/8/R3K3 w - - 0 1"},
	{"the bishop's corner in KBNK (O5)", "7k/8/8/8/8/8/8/2B1KN2 w - - 0 1", "k7/8/8/8/8/8/8/2B1KN2 w - - 0 1"},
	{
		"a castled king (O6)",
		"r1bq1rk1/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQ1RK1 w - - 8 6",
		"r1bq1rk1/pppp1ppp/2n2n2/2b1p3/2B1P3/2N2N2/PPPP1PPP/R1BQK2R w KQ - 8 6",
	},
	{
		"a centralised knight (O7)",
		"rnbqkbnr/pppppppp/8/8/8/2N5/PPPPPPPP/R1BQKBNR b KQkq - 1 1",
		"rnbqkbnr/pppppppp/8/8/8/N7/PPPPPPPP/R1BQKBNR b KQkq - 1 1",
	},
	{
		"a centre pawn advanced (O8)",
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1",
		"rnbqkbnr/pppppppp/8/8/P7/8/1PPPPPPP/RNBQKBNR b KQkq - 0 1",
	},
	{
		"a pawn left with the rook against bishop (O9)",
		"4k3/8/8/2b5/8/8/4P3/R3K3 w - - 0 1", "4k3/8/8/2b5/8/8/8/R3K3 w - - 0 1",
	},
	{
		"a centralised king in the pawn ending (O10)",
		"8/pp3ppp/4k3/8/3K4/8/PP3PPP/8 w - - 0 1", "8/pp3ppp/4k3/8/8/8/PP3PPP/7K w - - 0 1",
	},
}

func whiteRelativeEvaluation(t *testing.T, fen string) int {
	t.Helper()
	p := mustParse(t, fen)
	return Evaluate(&p) * whiteSign[p.Side()]
}

func TestOrderingPairsScoreTheBetterPositionHigherForWhite(t *testing.T) {
	for _, tt := range betterForWhite {
		t.Run(tt.name, func(t *testing.T) {
			better, worse := whiteRelativeEvaluation(t, tt.better), whiteRelativeEvaluation(t, tt.worse)
			if better <= worse {
				t.Fatalf("%q scores %d for White, not above %q at %d", tt.better, better, tt.worse, worse)
			}
		})
	}
}

func TestEvaluateAllocatesNothing(t *testing.T) {
	for _, tt := range referenceScores {
		p := mustParse(t, tt.fen)
		if allocs := testing.AllocsPerRun(100, func() { Evaluate(&p) }); allocs != 0 {
			t.Fatalf("Evaluate(%q) allocates %v times", tt.fen, allocs)
		}
	}
}

func positionsTwoPliesDeep(b testing.TB) []board.Position {
	var out []board.Position
	var first, second board.MoveList
	for _, fen := range testFENs {
		p := mustParse(b, fen)
		p.GenerateLegal(&first)
		for _, m := range first.Moves() {
			u := p.Make(m)
			p.GenerateLegal(&second)
			for _, reply := range second.Moves() {
				ur := p.Make(reply)
				out = append(out, p)
				p.Unmake(reply, ur)
			}
			p.Unmake(m, u)
		}
	}
	return out
}

func BenchmarkEvaluate(b *testing.B) {
	positions := positionsTwoPliesDeep(b)
	for b.Loop() {
		for i := range positions {
			Evaluate(&positions[i])
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(positions)), "ns/eval")
	b.ReportMetric(float64(len(positions)), "positions")
}

func TestEvaluateIgnoresTheHalfmoveClock(t *testing.T) {
	for _, c := range referenceScores {
		fields := strings.Fields(c.fen)
		at := func(clock string) int {
			fields[4] = clock
			p := mustParse(t, strings.Join(fields, " "))
			return Evaluate(&p)
		}
		fresh := at("0")
		for _, clock := range []string{"1", "41", "60", "99", "100", "65535"} {
			if got := at(clock); got != fresh {
				t.Errorf("%s at clock %s evaluates to %d, at clock 0 to %d", c.name, clock, got, fresh)
			}
		}
	}
}
