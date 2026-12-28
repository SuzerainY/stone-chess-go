package board

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestInCheckIsTrueOnlyWhenTheSideToMoveIsAttacked(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want bool
	}{
		{"start position", startFEN, false},
		{"black to move after 1.e4", "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1", false},
		{"rook along the rank", "4k3/8/8/8/8/8/8/r3K3 w - - 0 1", true},
		{"rook blocked by a pinned bishop", "4k3/8/8/8/8/8/8/r1B1K3 w - - 0 1", false},
		{"knight", "4k3/8/8/8/8/3n4/8/4K3 w - - 0 1", true},
		{"pawn diagonally", "4k3/8/8/8/8/8/3p4/4K3 w - - 0 1", true},
		{"pawn straight ahead", "4k3/8/8/8/8/8/4p3/4K3 w - - 0 1", false},
		{"bishop along the diagonal", "4k3/8/8/b7/8/8/8/4K3 w - - 0 1", true},
		{"queen along the rank", "4k3/8/8/8/8/8/8/4K2q w - - 0 1", true},
		{"double check", "k7/8/8/8/4r3/3n4/8/4K3 w - - 0 1", true},
		{"black king checked by a rook", "4k2R/8/8/8/8/8/8/4K3 b - - 0 1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustParse(t, tt.fen)
			if got := p.InCheck(); got != tt.want {
				t.Fatalf("InCheck() = %v, want %v", got, tt.want)
			}
		})
	}
}

const castlingChecksFEN = "5k2/8/8/8/8/8/8/4K2R w K - 0 1"

func TestGivesCheckSeesEachKindOfCheck(t *testing.T) {
	cases := []struct {
		name, fen, uci string
		want           bool
	}{
		{"a pawn push", "8/8/3k4/8/4P3/8/8/4K3 w - - 0 1", "e4e5", true},
		{"a pawn push in front of the king", "8/8/4k3/8/4P3/8/8/4K3 w - - 0 1", "e4e5", false},
		{"a knight move", "4k3/8/8/8/4N3/8/8/4K3 w - - 0 1", "e4f6", true},
		{"a bishop move", "4k3/8/8/8/8/8/4B3/4K3 w - - 0 1", "e2b5", true},
		{"a bishop move behind a blocker", "4k3/3p4/8/8/8/8/4B3/4K3 w - - 0 1", "e2b5", false},
		{"a rook move", "4k3/8/8/8/8/8/R7/4K3 w - - 0 1", "a2a8", true},
		{"a queen move along a diagonal", "4k3/8/8/8/8/8/Q7/4K3 w - - 0 1", "a2a4", true},
		{"a rook uncovered by its king", "4k3/8/8/8/8/8/4K3/4R3 w - - 0 1", "e2d2", true},
		{"a shielding king staying on the line", "4k3/8/8/8/8/8/4K3/4R3 w - - 0 1", "e2e3", false},
		{"a pawn pushed along the line it shields", "4k3/8/8/8/8/4P3/8/K3R3 w - - 0 1", "e3e4", false},
		{"a bishop uncovered by a knight", "4k3/8/2N5/1B6/8/8/8/4K3 w - - 0 1", "c6d4", true},
		{"a line an enemy piece also blocks", "4k3/4p3/8/8/8/4N3/8/K3R3 w - - 0 1", "e3c2", false},
		{"a line two own pieces block", "4k3/8/8/8/4P3/4N3/8/K3R3 w - - 0 1", "e3c2", false},
		{"castling, the rook checking along its file", castlingChecksFEN, "e1g1", true},
		{"castling, the rook checking through the king's old square", "8/8/8/8/8/8/8/2k1K2R w K - 0 1", "e1g1", true},
		{"a capture that checks", "4k3/3n4/8/4p3/8/8/8/K3R3 w - - 0 1", "e1e5", true},
		{"a capture that uncovers a check", "4k3/8/8/3p4/4B3/8/8/K3R3 w - - 0 1", "e4d5", true},
		{"a capture away from the king's lines", "4k3/8/8/3p4/8/8/8/K2R4 w - - 0 1", "d1d5", false},
		{"castling without check", "4k3/8/8/8/8/8/8/4K2R w K - 0 1", "e1g1", false},
	}
	for _, c := range cases {
		p := mustParse(t, c.fen)
		checks := p.Checks()
		if got := p.GivesCheck(findMove(t, &p, c.uci), &checks); got != c.want {
			t.Errorf("%s: GivesCheck(%s) = %v, want %v", c.name, c.uci, got, c.want)
		}
	}
}

func checksWhenMade(p *Position, m chess.Move) bool {
	u := p.Make(m)
	defer p.Unmake(m, u)
	return p.InCheck()
}

type checkCounts [chess.NumMoveKinds]struct{ checking, others int }

func crossCheckGivesCheck(t *testing.T, p *Position, moves []chess.Move, counts *checkCounts) {
	t.Helper()
	checks := p.Checks()
	for _, m := range moves {
		if m.Kind() == chess.Promotion || m.Kind() == chess.EnPassant {
			continue
		}
		want := checksWhenMade(p, m)
		if got := p.GivesCheck(m, &checks); got != want {
			t.Fatalf("%q: GivesCheck(%v) = %v, want %v", p.FEN(), m, got, want)
		}
		if want {
			counts[m.Kind()].checking++
		} else {
			counts[m.Kind()].others++
		}
	}
}

func TestGivesCheckMatchesMakingTheMoveOnRandomPlayouts(t *testing.T) {
	const seed, playouts, plies = 5, 16, 200
	rng := chess.SplitMix(seed)
	var counts checkCounts
	for _, fen := range append(crossCheckStarts(), castlingChecksFEN) {
		for range playouts {
			p := mustParse(t, fen)
			for range plies {
				moves := generated(&p)
				crossCheckGivesCheck(t, &p, moves, &counts)
				if len(moves) == 0 {
					break
				}
				p.Make(moves[rng.Next()%uint64(len(moves))])
			}
		}
	}
	for _, kind := range []chess.MoveKind{chess.Normal, chess.Castling} {
		if c := counts[kind]; c.checking == 0 || c.others == 0 {
			t.Errorf("move kind %d: %d checking and %d other moves, want both", kind, c.checking, c.others)
		}
	}
}
