package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func boxAround(centre chess.Square) chess.Bitboard {
	return chess.KingAttacks(centre) | centre.Bitboard()
}

func TestTheZoneIsTheNineSquaresAroundTheKingMovedOffTheEdge(t *testing.T) {
	for sq := range chess.NoSquare {
		if n := kingZones[sq].Count(); n != 9 {
			t.Fatalf("the zone of a king on %v has %d squares", sq, n)
		}
	}
	for _, tt := range []struct{ king, centre chess.Square }{
		{chess.G1, chess.G2}, {chess.A8, chess.B7}, {chess.H8, chess.G7}, {chess.C1, chess.C2}, {chess.E4, chess.E4},
	} {
		if got, want := kingZones[tt.king], boxAround(tt.centre); got != want {
			t.Errorf("the zone of a king on %v is %v, want the box around %v", tt.king, got, tt.centre)
		}
	}
	if kingZones[chess.NoSquare] != 0 {
		t.Errorf("the sentinel entry is not empty")
	}
}

func dangerOf(p *board.Position, c chess.Color) int {
	var k kingAttack
	mobilityValues.sum(p, c, &k)
	return k.dangerUnits()
}

func TestDangerUnitsFollowTheAttackAndCheckRules(t *testing.T) {
	for _, tt := range []struct {
		name         string
		fen          string
		white, black int
	}{
		{"four attackers and three checks", "5rk1/pp1bqppp/n1p1p3/3p2N1/3P4/2PQP2R/PPB2PPP/6K1 b - - 0 20", 16, 0},
		{"the same pieces placed quietly", "5rk1/pp1bqppp/n1p1p3/3p4/3P4/1QP1P3/PP1NBPPP/2R3K1 b - - 0 20", 0, 0},
		{"four attackers, queenside", "1kr5/pppqb1pp/3p1p1n/1N2p3/4P3/R2PQP2/PPP2BPP/1K6 b - - 0 20", 16, 0},
		{"queen and bishop on h7", "5rk1/pp1bqppp/n1p1p3/3p4/3P4/2PQPN2/PPB2PPP/2R3K1 b - - 0 20", 11, 0},
		{"a rook lift adds a third attacker", "5rk1/pp1bqppp/n1p1p3/3p4/3P4/2PQPN1R/PPB2PPP/6K1 b - - 0 20", 14, 0},
		{"no queen, no danger", "5rk1/pp1bqppp/n1p1p3/3p2N1/3P4/2P1P2R/PPB2PPP/6K1 b - - 0 20", 0, 0},
		{"a lone queen counts only its check", "6k1/5ppp/8/8/8/3Q4/8/4K3 w - - 0 1", 3, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := dangerOf(&p, chess.White); got != tt.white {
				t.Errorf("White's attack has %d units, want %d", got, tt.white)
			}
			if got := dangerOf(&p, chess.Black); got != tt.black {
				t.Errorf("Black's attack has %d units, want %d", got, tt.black)
			}
		})
	}
}

func TestDangerUnitsNeedTwoAttackersAQueenAndStopAtTheCap(t *testing.T) {
	queen := chess.D1.Bitboard()
	all := 1<<chess.Knight | 1<<chess.Bishop | 1<<chess.Rook | 1<<chess.Queen
	knightAndQueen := 1<<chess.Knight | 1<<chess.Queen
	for _, tt := range []struct {
		name string
		k    kingAttack
		want int
	}{
		{"one attacker", kingAttack{units: 7, attackers: 1, queens: queen}, 0},
		{"two attackers", kingAttack{units: 7, attackers: 2, queens: queen}, 7},
		{"checks count with one attacker", kingAttack{units: 5, attackers: 1, checkTypes: all, queens: queen}, 8},
		{"knight and queen checks", kingAttack{units: 7, attackers: 2, checkTypes: knightAndQueen, queens: queen}, 12},
		{"the cap", kingAttack{units: 30, attackers: 4, queens: queen}, dangerCap},
		{"no queen", kingAttack{units: 7, attackers: 2, checkTypes: all}, 0},
	} {
		if got := tt.k.dangerUnits(); got != tt.want {
			t.Errorf("%s: %d units, want %d", tt.name, got, tt.want)
		}
	}
}

func TestASafeCheckSquareIsInTheAreaAndHoldsNoOwnPiece(t *testing.T) {
	for _, tt := range []struct {
		name string
		fen  string
		want chess.Bitboard
	}{
		{"f6 and h6 are guarded by the g-pawn", "6k1/5ppp/8/8/8/8/8/4K3 w - - 0 1", chess.E7.Bitboard()},
		{"e7 holds the attacker's own bishop", "6k1/4Bppp/8/8/8/8/8/4K3 w - - 0 1", 0},
	} {
		p := mustParse(t, tt.fen)
		occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
		k := aimAtKing(&p, chess.White, occupied, mobilityArea(&p, chess.White, occupied))
		if got := k.targets[chess.Knight]; got != tt.want {
			t.Errorf("%s: knight checks on %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestCheckUnitTotalsAddEachKindOfCheck(t *testing.T) {
	for _, pt := range mobileTypes {
		if got := checkUnitTotals[1<<pt]; got != checkUnits[pt] {
			t.Errorf("a %v check alone gives %d, want %d", pt, got, checkUnits[pt])
		}
	}
	if got := checkUnitTotals[1<<chess.Knight|1<<chess.Bishop|1<<chess.Rook|1<<chess.Queen]; got != 8 {
		t.Errorf("all four checks give %d, want 8", got)
	}
}

func TestNoDangerScoresZero(t *testing.T) {
	if weights[dangerWeight(0)] != 0 {
		t.Errorf("danger#0 is %d, want 0", weights[dangerWeight(0)])
	}
}

func TestTheTraceTalliesBothSidesDanger(t *testing.T) {
	for _, p := range tracedPositions(t) {
		tr, ok := TraceOf(&p)
		if !ok {
			continue
		}
		n := 0
		for _, seen := range tr.Danger {
			n += seen
		}
		if n != chess.NumColors {
			t.Fatalf("%s: the trace tallies %d sides' danger", p.FEN(), n)
		}
		for c := range chess.Color(chess.NumColors) {
			if tr.Danger[dangerOf(&p, c)] == 0 {
				t.Fatalf("%s: %v's danger is not tallied", p.FEN(), c)
			}
		}
	}
}
