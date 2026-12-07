package board

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

type drawCase struct {
	name  string
	fen   string
	moves string
	ply   int
	want  bool
}

const knightShuffle = "g1f3 g8f6 f3g1 f6g8"

const (
	kingsLap      = " e1f1 e8f8 f1e1 f8e8"
	enPassantFEN  = "4k3/8/8/8/3p4/8/4P3/4K2N w - - 0 1"
	kingKnightLap = " e8d8 h1g3 d8e8 g3h1"
)

var insufficientMaterialCases = []drawCase{
	{"king against king", "8/8/8/4k3/8/8/8/4K3 w - - 0 1", "", 1, true},
	{"king and knight against king", "8/8/8/4k3/8/8/8/4KN2 w - - 0 1", "", 1, true},
	{"king against king and knight", "8/8/8/4k3/8/8/8/4K1n1 w - - 0 1", "", 1, true},
	{"king and bishop against king", "8/8/8/4k3/8/8/8/2B1K3 w - - 0 1", "", 1, true},
	{"king against king and bishop", "8/8/8/4k3/8/8/8/4K2b w - - 0 1", "", 1, true},
	{"bishops on one colour, one each", "5b2/8/8/4k3/8/8/8/2B1K3 w - - 0 1", "", 1, true},
	{"two bishops on one colour against king", "8/8/8/4k3/8/4B3/8/2B1K3 w - - 0 1", "", 1, true},
	{"bishops on opposite colours, one each", "2b5/8/8/4k3/8/8/8/2B1K3 w - - 0 1", "", 1, false},
	{"two bishops on opposite colours", "8/8/8/4k3/8/8/8/2B1KB2 w - - 0 1", "", 1, false},
	{"two knights against king", "8/8/8/4k3/8/8/8/1N2K1N1 w - - 0 1", "", 1, false},
	{"knight against knight", "8/8/8/4k3/8/8/8/1N2K1n1 w - - 0 1", "", 1, false},
	{"knight against bishop", "8/8/8/4k3/8/8/8/1N2K1b1 w - - 0 1", "", 1, false},
	{"king and pawn against king", "8/8/8/4k3/8/8/4P3/4K3 w - - 0 1", "", 1, false},
	{"king and rook against king", "8/8/8/4k3/8/8/8/R3K3 w - - 0 1", "", 1, false},
	{"king and queen against king", "8/8/8/4k3/8/8/8/3QK3 w - - 0 1", "", 1, false},
	{"capture leaves king against king", "8/8/8/8/4k3/4R3/8/4K3 b - - 0 1", "e4e3", 1, true},
}

var fiftyMoveCases = []drawCase{
	{"clock at 99", "4k3/8/8/8/8/8/8/R3K3 w - - 99 80", "", 1, false},
	{"clock at 100", "4k3/8/8/8/8/8/8/R3K3 w - - 100 80", "", 1, true},
	{"clock past 100", "4k3/8/8/8/8/8/8/R3K3 w - - 65535 80", "", 1, true},
	{"a quiet move brings the clock to 100", "4k3/8/8/8/8/8/8/R3K3 w - - 99 80", "a1a2", 1, true},
	{"a capture at 99 resets the clock", "k7/8/8/8/8/8/r7/R3K3 w - - 99 80", "a1a2", 1, false},
	{"checkmate on the move that reaches 100", "k7/8/1K6/8/8/8/8/7R w - - 99 80", "h1h8", 1, false},
	{"check with an escape on the move that reaches 100", "k7/8/2K5/8/8/8/8/7R w - - 99 80", "h1h8", 1, true},
	{"checkmated past 100", "k6R/8/1K6/8/8/8/8/8 b - - 120 90", "", 1, false},
	{"stalemated at 100", "k7/8/1Q6/8/8/8/8/K7 b - - 100 90", "", 1, true},
	{"insufficient material at 100", "8/8/8/4k3/8/8/8/4K3 w - - 100 80", "", 1, true},
}

var repetitionCases = []drawCase{
	{"no repetition", startFEN, "g1f3 g8f6", 2, false},
	{"twofold in the game history", startFEN, knightShuffle, 0, false},
	{"twofold of the root", startFEN, knightShuffle, 4, false},
	{"twofold before the root", startFEN, knightShuffle + " g1f3", 1, false},
	{"twofold inside the tree", startFEN, knightShuffle + " g1f3", 5, true},
	{"threefold in the game history", startFEN, knightShuffle + " " + knightShuffle, 0, true},
	{"threefold across the root", startFEN, knightShuffle + " " + knightShuffle, 4, true},
	{
		"castling rights lost make the first occurrence differ",
		castlingFEN, kingsLap + kingsLap, 0, false,
	},
	{
		"threefold once the castling rights are gone",
		castlingFEN, kingsLap + kingsLap + kingsLap, 0, true,
	},
	{
		"an en passant right makes the first occurrence differ",
		enPassantFEN, "e2e4" + kingKnightLap + kingKnightLap, 0, false,
	},
	{
		"threefold once the en passant right is gone",
		enPassantFEN, "e2e4" + kingKnightLap + kingKnightLap + kingKnightLap, 0, true,
	},
	{
		"a pawn move ends the scan",
		"4k3/8/8/8/8/8/4P3/4K2N w - - 10 40", "h1g3 e8d8 g3h1 d8e8 e2e3 e8d8 h1g3 d8e8 g3h1", 0, false,
	},
}

func positionAfter(t testing.TB, fen, moves string) Position {
	t.Helper()
	p := mustParse(t, fen)
	for uci := range strings.FieldsSeq(moves) {
		p.Make(findMove(t, &p, uci))
	}
	return p
}

func checkDraws(t *testing.T, cases []drawCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := positionAfter(t, tc.fen, tc.moves)
			before := p
			if got := p.IsDraw(tc.ply); got != tc.want {
				t.Fatalf("IsDraw(%d) after %q = %v, want %v", tc.ply, tc.moves, got, tc.want)
			}
			if p != before {
				t.Fatal("IsDraw changed the position")
			}
		})
	}
}

func TestIsDrawByInsufficientMaterial(t *testing.T) {
	checkDraws(t, insufficientMaterialCases)
}

func TestIsDrawByTheFiftyMoveRuleUnlessCheckmated(t *testing.T) {
	checkDraws(t, fiftyMoveCases)
}

func TestIsDrawByRepetitionTwofoldInTheTreeThreefoldInTheHistory(t *testing.T) {
	checkDraws(t, repetitionCases)
}

func TestRepetitionScanReachesBackOnlyAsFarAsTheClockAndThePliesPlayed(t *testing.T) {
	tests := []struct {
		name     string
		halfmove uint16
		plies    uint64
		want     bool
	}{
		{"keys from before the setup", 60, 0, false},
		{"three plies since the clock reset", 3, 200, false},
		{"three plies since the setup", 60, 3, false},
		{"one earlier key in reach, outside the tree", 60, 5, false},
		{"two earlier keys in reach", 60, 8, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 0 80")
			for i := range p.history.keys {
				p.history.keys[i] = p.hash
			}
			p.halfmove, p.history.plies = tt.halfmove, tt.plies
			if got := p.IsDraw(1); got != tt.want {
				t.Fatalf("IsDraw(1) with clock %d and %d plies = %v, want %v", tt.halfmove, tt.plies, got, tt.want)
			}
		})
	}
}

func TestDarkSquaresAreThoseWithAnEvenFileAndRankSum(t *testing.T) {
	for sq := range chess.NoSquare {
		dark := (int(sq.File())+int(sq.Rank()))%2 == 0
		if darkSquares.Has(sq) != dark {
			t.Fatalf("%v: dark = %v, want %v", sq, darkSquares.Has(sq), dark)
		}
	}
}

func TestIsDrawAllocatesNothing(t *testing.T) {
	positions := []Position{
		positionAfter(t, startFEN, knightShuffle+" g1f3"),
		positionAfter(t, "k7/8/1K6/8/8/8/8/7R w - - 99 80", "h1h8"),
		positionAfter(t, "8/8/8/4k3/8/8/8/4KN2 w - - 0 1", ""),
	}
	for i := range positions {
		if allocs := testing.AllocsPerRun(100, func() { positions[i].IsDraw(5) }); allocs != 0 {
			t.Fatalf("IsDraw on %q allocates %v times", positions[i].FEN(), allocs)
		}
	}
}

func addReversiblePlies(p *Position, plies uint16) {
	rng := chess.SplitMix(plies)
	for range plies {
		p.history.push(rng.Next())
	}
	p.halfmove = plies
}

func BenchmarkIsDraw(b *testing.B) {
	const kiwipete = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
	const typicalReversiblePlies = 10
	typical := positionAfter(b, kiwipete, "")
	addReversiblePlies(&typical, typicalReversiblePlies)
	longest := positionAfter(b, kiwipete, "")
	addReversiblePlies(&longest, FiftyMovePlies-1)
	mated := positionAfter(b, "k7/8/1K6/8/8/8/8/7R w - - 99 80", "h1h8")
	benchmarks := []struct {
		name string
		p    *Position
	}{
		{"typical node", &typical},
		{"longest scan", &longest},
		{"checkmate at the fifty-move limit", &mated},
	}
	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for b.Loop() {
				bm.p.IsDraw(1)
			}
		})
	}
}
