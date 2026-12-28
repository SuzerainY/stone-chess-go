package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestTheMobilityAreaLeavesOutEnemyPawnAttacksTheKingAndHeldPawns(t *testing.T) {
	p := mustParse(t, "4k3/8/8/3p1P2/4P3/2P5/3P4/4K3 w - - 0 1")
	v := viewMobility(&p, chess.White)
	outside := []chess.Square{chess.C4, chess.E4, chess.E1, chess.D2, chess.C3}
	inside := []chess.Square{chess.F5, chess.D5, chess.E8, chess.B4, chess.D3}
	for _, sq := range outside {
		if v.area.Has(sq) {
			t.Errorf("%s is in White's mobility area", sq)
		}
	}
	for _, sq := range inside {
		if !v.area.Has(sq) {
			t.Errorf("%s is not in White's mobility area", sq)
		}
	}
}

func TestAPawnIsHeldOnItsSecondAndThirdRanksOrWhenBlocked(t *testing.T) {
	p := mustParse(t, "4k3/6p1/1p3n2/p7/P7/1P3N2/6P1/4K3 b - - 0 1")
	for c, held := range [chess.NumColors][]chess.Square{
		chess.White: {chess.A4, chess.B3, chess.G2},
		chess.Black: {chess.A5, chess.B6, chess.G7},
	} {
		v := viewMobility(&p, chess.Color(c))
		for _, sq := range held {
			if v.area.Has(sq) {
				t.Errorf("%s's pawn on %s is in its mobility area", chess.Color(c), sq)
			}
		}
	}
}

func knightCount(v *mobilityView, sq chess.Square) int {
	return v.reach(chess.KnightAttacks(sq))
}

func bishopCount(v *mobilityView, sq chess.Square) int {
	return v.reach(chess.BishopAttacks(sq, v.bishopBlockers))
}

func rookCount(v *mobilityView, sq chess.Square) int {
	return v.reach(chess.RookAttacks(sq, v.rookBlockers(sq)))
}

func queenCount(v *mobilityView, sq chess.Square) int {
	return v.reach(queenAttacks(sq, v.occupied))
}

var mobilityCases = []struct {
	name  string
	fen   string
	sq    chess.Square
	count func(v *mobilityView, sq chess.Square) int
	want  int
}{
	{
		"a knight counts its area's squares", "4k3/8/8/8/3p4/8/2N5/4K3 w - - 0 1", chess.C2,
		knightCount, 4,
	},
	{
		"a bishop sees through its own queen", "4k3/8/8/8/8/8/1Q6/B3K3 w - - 0 1", chess.A1,
		bishopCount, 7,
	},
	{
		"a bishop stops at its own rook", "4k3/8/8/8/8/8/1R6/B3K3 w - - 0 1", chess.A1,
		bishopCount, 1,
	},
	{
		"a rook sees through its own rook along its file", "4k3/8/8/8/8/8/R7/R3K3 w - - 0 1", chess.A1,
		rookCount, 10,
	},
	{
		"a rook sees through its own queen along its file", "4k3/8/8/8/8/8/Q7/R3K3 w - - 0 1", chess.A1,
		rookCount, 10,
	},
	{
		"a rook stops at its own rook along its rank", "4k3/8/8/8/8/8/8/RR2K3 w - - 0 1", chess.A1,
		rookCount, 8,
	},
	{
		"a rook stops at its own queen along its rank", "4k3/8/8/8/8/8/8/RQ2K3 w - - 0 1", chess.A1,
		rookCount, 8,
	},
	{
		"a rook stops at an enemy rook", "4k3/8/8/8/8/8/8/Rr2K3 w - - 0 1", chess.A1,
		rookCount, 8,
	},
	{
		"a queen sees through nothing", "4k3/8/8/8/8/8/1B6/QR2K3 w - - 0 1", chess.A1,
		queenCount, 9,
	},
}

func TestEachPieceCountsTheAreaSquaresItAttacks(t *testing.T) {
	for _, tt := range mobilityCases {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			v := viewMobility(&p, chess.White)
			if got := tt.count(&v, tt.sq); got != tt.want {
				t.Errorf("%s counts %d, want %d", tt.fen, got, tt.want)
			}
		})
	}
}

type mobilePieces struct {
	pt     chess.PieceType
	pieces chess.Bitboard
	count  func(sq chess.Square) int
}

func mobilePiecesOf(v *mobilityView) []mobilePieces {
	return []mobilePieces{
		{chess.Knight, v.knights, func(sq chess.Square) int { return knightCount(v, sq) }},
		{chess.Bishop, v.bishops, func(sq chess.Square) int { return bishopCount(v, sq) }},
		{chess.Rook, v.rooks, func(sq chess.Square) int { return rookCount(v, sq) }},
		{chess.Queen, v.queens, func(sq chess.Square) int { return queenCount(v, sq) }},
	}
}

func TestNoPieceCountsMoreThanItsTableHolds(t *testing.T) {
	for _, p := range randomWalkPositions(t) {
		for c := range chess.Color(chess.NumColors) {
			v := viewMobility(&p, c)
			for _, m := range mobilePiecesOf(&v) {
				for b := m.pieces; b != 0; {
					if n := m.count(b.PopLSB()); n >= MobilityCounts(m.pt) {
						t.Fatalf("%s: a %s counts %d", p.FEN(), m.pt, n)
					}
				}
			}
		}
	}
}

func tallyMobility(p *board.Position) MobilityTally {
	var tally MobilityTally
	for c := range chess.Color(chess.NumColors) {
		v := viewMobility(p, c)
		for _, m := range mobilePiecesOf(&v) {
			for b := m.pieces; b != 0; {
				tally[m.pt][m.count(b.PopLSB())]++
			}
		}
	}
	return tally
}

func TestTheTraceTalliesEachPieceAtItsCount(t *testing.T) {
	traced := 0
	for _, p := range randomWalkPositions(t) {
		tr, ok := TraceOf(&p)
		if !ok {
			continue
		}
		traced++
		if want := tallyMobility(&p); tr.Mobility != want {
			t.Fatalf("%s: the trace tallies %v, want %v", p.FEN(), tr.Mobility, want)
		}
	}
	if traced == 0 {
		t.Fatal("no position was traced")
	}
}

func TestAMobilityEntryIsItsTwoWeights(t *testing.T) {
	for pt := range chess.NoPieceType {
		for count := range MobilityCounts(pt) {
			mg, eg := MobilityWeights(pt, count)
			gotMG, gotEG := mobilityValues[pt][count].unpack()
			if gotMG != weights[mg] || gotEG != weights[eg] {
				t.Errorf("%s at %d holds %d and %d, the weights are %d and %d",
					pt, count, gotMG, gotEG, weights[mg], weights[eg])
			}
		}
	}
}

func TestASumOfPackedScoresUnpacksToTheSumsOfItsHalves(t *testing.T) {
	values := [][2]int{{-45, -51}, {17, -3}, {-1, 1}, {0, -59}, {1011, -1114}, {-7, 0}}
	var packed packedScore
	mg, eg := 0, 0
	for i, v := range values {
		packed += pack(v[0], v[1])
		mg, eg = mg+v[0], eg+v[1]
		if gotMG, gotEG := packed.unpack(); gotMG != mg || gotEG != eg {
			t.Fatalf("after %d values the packed sum unpacks to %d and %d, want %d and %d", i+1, gotMG, gotEG, mg, eg)
		}
	}
	if gotMG, gotEG := (pack(3, -4) - packed).unpack(); gotMG != 3-mg || gotEG != -4-eg {
		t.Errorf("a packed difference unpacks to %d and %d, want %d and %d", gotMG, gotEG, 3-mg, -4-eg)
	}
}
