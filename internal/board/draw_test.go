package board

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
	kingsLap        = " e1f1 e8f8 f1e1 f8e8"
	rooksLap        = " a1b1 a8b8 b1a1 b8a8"
	enPassantFEN    = "4k3/8/8/8/3p4/8/4P3/4K2N w - - 0 1"
	kingKnightLap   = " e8d8 h1g3 d8e8 g3h1"
	bothKingsLap    = " e8d8 e1d1 d8e8 d1e1"
	pinnedPawnLap   = " a4a5 e1d1 a5a4 d1e1"
	fiftyMoveFEN    = "8/8/8/4k3/8/8/7P/R3K3 w - - 99 80"
	loneQueeningFEN = "8/P7/8/8/8/5k2/8/4K3 w - - 0 1"
	ringLaps        = 63
)

var ringWrap = strings.Repeat(knightShuffle+" ", ringLaps) + "e2e4 e7e5 "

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
	{"three dark bishops against two (I8)", "k4b2/8/3b4/6B1/8/4B3/8/2B4K w - - 0 1", "", 1, true},
	{"all bishops light (I9)", "2b4k/8/4b3/8/8/3B3b/8/K4B2 b - - 0 1", "", 1, true},
	{"one light bishop among dark (X6)", "k4b2/8/3b4/6B1/8/4B3/8/2B2B1K w - - 0 1", "", 1, false},
	{"bishop against pawn (X8)", "8/8/8/4k3/8/8/7p/2B1K3 w - - 0 1", "", 1, false},
	{"king against king and queen (X10)", "3qk3/8/8/8/8/8/8/4K3 w - - 0 1", "", 1, false},
	{"bishop and pawn before promotion (P0)", "8/1P6/8/8/8/5k2/8/2B1K3 w - - 0 1", "", 1, false},
	{"underpromotion to a same-colour bishop (P1)", "8/1P6/8/8/8/5k2/8/2B1K3 w - - 0 1", "b7b8b", 1, true},
	{"underpromotion to an opposite-colour bishop (P2)", "8/P7/8/8/8/5k2/8/2B1K3 w - - 0 1", "a7a8b", 1, false},
	{"capturing underpromotion to a same-colour bishop (P3)", "1n6/P7/8/8/8/5k2/8/2B1K3 w - - 0 1", "a7b8b", 1, true},
	{
		"capturing underpromotion to an opposite-colour bishop (P4)",
		"n7/1P6/8/8/8/5k2/8/2B1K3 w - - 0 1", "b7a8b", 1, false,
	},
	{"underpromotion to a lone knight (P5)", loneQueeningFEN, "a7a8n", 1, true},
	{"promotion to a queen (P6)", loneQueeningFEN, "a7a8q", 1, false},
	{"black underpromotion to a same-colour bishop (P7)", "4k3/8/8/8/8/8/p7/2B1K3 b - - 0 1", "a2a1b", 1, true},
	{"king captures the last pawn (P8)", "8/8/8/4k3/8/8/3p4/2B1K3 w - - 0 1", "e1d2", 1, true},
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
	{"a pawn move at 99 resets the clock (F2)", fiftyMoveFEN, "h2h4", 1, false},
	{"castling at 99 does not reset the clock (F4)", "8/8/8/4k3/8/8/7P/4K2R w K - 99 80", "e1g1", 1, true},
	{"stalemate on the move that reaches 100 (F7)", "7k/5K2/8/8/8/8/8/6Q1 w - - 99 80", "g1g6", 1, true},
	{"clock at 99 after a move from 98 (F8a)", "8/8/8/4k3/8/8/7P/R3K3 w - - 98 80", "a1a2", 1, false},
	{"clock at 100 after two moves from 98 (F8b)", "8/8/8/4k3/8/8/7P/R3K3 w - - 98 80", "a1a2 e5e4", 2, true},
	{"a saturated clock stays drawn after a move (F11)", "8/8/8/4k3/8/8/7P/R3K3 w - - 65535 80", "a1a2", 1, true},
	{"back-rank mate on the move that reaches 100 (F5)", "6k1/5ppp/8/8/8/8/8/R5K1 w - - 99 80", "a1a8", 1, false},
	{"back-rank check with an escape at 100 (F6)", "6k1/5pp1/8/8/8/8/8/R5K1 w - - 99 80", "a1a8", 1, true},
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
		"positions across a pawn move differ",
		"4k3/8/8/8/8/8/4P3/4K2N w - - 10 40", "h1g3 e8d8 g3h1 d8e8 e2e3 e8d8 h1g3 d8e8 g3h1", 0, false,
	},
	{"twofold inside the tree after the root (R3)", startFEN, "g1f3 g8f6 b1c3 b8c6 c3b1 c6b8", 6, true},
	{"castling rights differ, twofold once they are gone (R7a)", castlingFEN, rooksLap + rooksLap, 1, false},
	{
		"castling rights differ, threefold once they are gone (R7b)",
		castlingFEN, rooksLap + rooksLap + rooksLap, 1, true,
	},
	{
		"the setup's legal en passant right differs, twofold after it (R8b)",
		"4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1", bothKingsLap + bothKingsLap, 1, false,
	},
	{
		"the setup's legal en passant right differs, threefold after it (R8c)",
		"4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1", bothKingsLap + bothKingsLap + bothKingsLap, 1, true,
	},
	{
		"a pinned en passant capture is dropped, so the setup counts (R9a)",
		"8/8/8/8/k2pP2R/8/8/4K3 b - e3 0 1", pinnedPawnLap + pinnedPawnLap, 1, true,
	},
	{
		"the scan reaches exactly back to the clock reset (R9b)",
		"8/8/8/8/k2p3R/8/4P3/4K3 w - - 0 1", "e2e4" + pinnedPawnLap + pinnedPawnLap, 1, true,
	},
	{"threefold through a wrapped ring (R11)", startFEN, ringWrap + knightShuffle + " " + knightShuffle, 1, true},
	{"twofold through a wrapped ring (R11b)", startFEN, ringWrap + knightShuffle, 1, false},
	{
		"triangulation repeats the placement with the other side to move (R12)",
		"8/8/8/4k3/8/8/8/R3K3 w - - 0 1", "e1d1 e5d5 d1e2 d5e5 e2e1 e5d5 e1d1 d5e5 d1e1", 1, false,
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

func TestRepeatedFindsAnEarlierOccurrenceWithinReach(t *testing.T) {
	tests := []struct {
		name, moves string
		want        bool
	}{
		{"the set-up position", "", false},
		{"once round the knight shuffle", knightShuffle, true},
		{"a pawn move after the shuffle", knightShuffle + " e2e4", false},
		{"half the shuffle", "g1f3 g8f6", false},
	}
	for _, tt := range tests {
		p := positionAfter(t, startFEN, tt.moves)
		if got := p.Repeated(); got != tt.want || p.IsDraw(0) {
			t.Errorf("%s: Repeated() = %v and IsDraw(0) = %v, want %v and false", tt.name, got, p.IsDraw(0), tt.want)
		}
	}
	if p := positionAfter(t, "4k1n1/8/8/8/8/8/8/R3K1N1 w - - 97 80", knightShuffle); p.Repeated() {
		t.Error("a position at the fifty-move limit counts as repeated")
	}
}

func TestRepeatedLooksBackLikeTheRepetitionRule(t *testing.T) {
	tests := []struct {
		name     string
		halfmove uint16
		plies    uint64
		want     bool
	}{
		{"keys from before the setup", 60, 0, false},
		{"three plies since a pawn move or capture", 3, 200, false},
		{"four plies since a pawn move or capture", 4, 200, true},
		{"three plies since the setup", 60, 3, false},
		{"one earlier key four plies back", 60, 4, true},
		{"one earlier key in reach, before the root", 60, 5, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 0 80")
			for i := range p.history.keys {
				p.history.keys[i] = p.hash
			}
			p.halfmove, p.history.plies = tt.halfmove, tt.plies
			if got := p.Repeated(); got != tt.want {
				t.Fatalf("Repeated() with clock %d and %d plies = %v, want %v", tt.halfmove, tt.plies, got, tt.want)
			}
			if got := p.IsDraw(HistoryKeys); got != tt.want {
				t.Fatalf("IsDraw with every earlier key inside the tree = %v, want %v like Repeated", got, tt.want)
			}
		})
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
