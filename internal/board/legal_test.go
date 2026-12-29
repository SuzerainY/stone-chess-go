package board

import (
	"math"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var (
	queenPromotionBits = chess.NewPromotion(chess.A1, chess.A1, chess.Queen) ^
		chess.NewMove(chess.A1, chess.A1, chess.Promotion)
	whiteKingside = chess.NewMove(chess.E1, chess.H1, chess.Castling)
)

type moveSet [math.MaxUint16 + 1]bool

func (s *moveSet) mark(p *Position) {
	clear(s[:])
	for _, m := range legalMoves(p) {
		s[m] = true
	}
}

func candidateMoves(p *Position) []chess.Move {
	var moves []chess.Move
	for ours := p.colors[p.side]; ours != 0; {
		from := ours.PopLSB()
		for to := range chess.NoSquare {
			moves = append(moves,
				chess.NewMove(from, to, chess.Normal), chess.NewMove(from, to, chess.EnPassant),
				chess.NewMove(from, to, chess.Castling))
			for _, t := range promotionTypes {
				moves = append(moves, chess.NewPromotion(from, to, t))
			}
		}
	}
	return moves
}

func checkLegality(t *testing.T, p *Position, legal *moveSet, moves []chess.Move) {
	t.Helper()
	for _, m := range moves {
		if got := p.IsLegal(m); got != legal[m] {
			t.Fatalf("%q: IsLegal(%v, value %#04x) = %v, want %v", p.FEN(), m, uint16(m), got, legal[m])
		}
	}
}

func everyMoveValue() []chess.Move {
	moves := make([]chess.Move, 0, math.MaxUint16+1)
	for v := range math.MaxUint16 + 1 {
		moves = append(moves, chess.Move(v))
	}
	return moves
}

func TestIsLegalAgreesWithTheOracleOnEveryMoveValue(t *testing.T) {
	legal, values := new(moveSet), everyMoveValue()
	for _, fen := range crossCheckStarts() {
		p := mustParse(t, fen)
		legal.mark(&p)
		checkLegality(t, &p, legal, values)
	}
}

func TestIsLegalAgreesWithTheOracleOnEveryMoveFromOurPiecesOnePlyOn(t *testing.T) {
	legal := new(moveSet)
	positions := 0
	for _, fen := range crossCheckStarts() {
		p := mustParse(t, fen)
		for _, m := range legalMoves(&p) {
			child := p
			child.Make(m)
			legal.mark(&child)
			checkLegality(t, &child, legal, candidateMoves(&child))
			positions++
		}
	}
	t.Logf("%d positions checked", positions)
}

func TestIsLegalNamesItsRejections(t *testing.T) {
	tests := []struct {
		name, fen string
		move      chess.Move
	}{
		{"the null move value", startFEN, 0},
		{"a move by the side not to move", startFEN, chess.NewMove(chess.E7, chess.E5, chess.Normal)},
		{"castling out of check", "4k3/8/8/8/4r3/8/8/R3K2R w KQ - 0 1", whiteKingside},
		{
			"castling through an attacked square", "4k3/8/8/8/8/8/5r2/R3K2R w KQ - 0 1",
			whiteKingside,
		},
		{"castling without the right", "4k3/8/8/8/8/8/8/R3K2R w Q - 0 1", whiteKingside},
		{
			"a pawn moving as a normal move onto the promotion rank", "4k3/P7/8/8/8/8/8/4K3 w - - 0 1",
			chess.NewMove(chess.A7, chess.A8, chess.Normal),
		},
		{"a knight promoting", "4k3/8/8/8/8/8/8/N3K3 w - - 0 1", chess.NewPromotion(chess.A1, chess.B3, chess.Queen)},
		{
			"a normal move with promotion bits", "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
			chess.NewMove(chess.E1, chess.E2, chess.Normal) | queenPromotionBits,
		},
	}
	for _, tt := range tests {
		p := mustParse(t, tt.fen)
		if p.IsLegal(tt.move) {
			t.Errorf("%s: IsLegal(%v) in %q = true", tt.name, tt.move, tt.fen)
		}
	}
}

func TestIsLegalAcceptsTheCastlingThatStaysLegal(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/5r2/R3K2R w KQ - 0 1")
	if !p.IsLegal(chess.NewMove(chess.E1, chess.A1, chess.Castling)) {
		t.Fatal("queenside castling, clear of the attacked f1, is rejected")
	}
}

func TestIsLegalRejectsEnPassantThatExposesTheKingAlongItsRank(t *testing.T) {
	p := mustParse(t, "8/8/8/K2Pp2r/8/8/8/7k w - - 0 1")
	p.ep = chess.E6
	capture := chess.NewMove(chess.D5, chess.E6, chess.EnPassant)
	if p.IsLegal(capture) {
		t.Fatal("d5xe6 en passant, which opens the fifth rank to the rook on h5, is accepted")
	}
	parsed := mustParse(t, "8/8/8/K2Pp2r/8/8/8/7k w - e6 0 1")
	if parsed.IsLegal(capture) {
		t.Fatal("the same capture from the FEN, whose en passant square is dropped, is accepted")
	}
}

func TestIsLegalDoesNotAllocate(t *testing.T) {
	positions, moves := everyPerftMove(t)
	allocs := testing.AllocsPerRun(10, func() {
		for i := range positions {
			for _, m := range moves[i] {
				positions[i].IsLegal(m)
			}
		}
	})
	if allocs != 0 {
		t.Fatalf("IsLegal allocates %v times per run", allocs)
	}
}

func BenchmarkIsLegal(b *testing.B) {
	positions, moves := everyPerftMove(b)
	for b.Loop() {
		for i := range positions {
			for _, m := range moves[i] {
				positions[i].IsLegal(m)
			}
		}
	}
}

func FuzzIsLegal(f *testing.F) {
	f.Add(uint8(0), uint64(0), uint8(0), uint16(0))
	f.Add(uint8(1), uint64(1), uint8(0), uint16(chess.NewMove(chess.E1, chess.H1, chess.Castling)))
	f.Add(uint8(9), uint64(2), uint8(0), uint16(chess.NewMove(chess.C4, chess.D3, chess.EnPassant)))
	f.Add(uint8(14), uint64(3), uint8(0), uint16(chess.NewPromotion(chess.E7, chess.F8, chess.Knight)))
	f.Add(uint8(3), uint64(4), uint8(12), uint16(chess.NewMove(chess.B5, chess.C6, chess.Normal)))
	f.Fuzz(func(t *testing.T, start uint8, seed uint64, plies uint8, v uint16) {
		p := mustParse(t, perftFENs[int(start)%len(perftFENs)])
		rng := chess.SplitMix(seed)
		for range plies {
			legal := legalMoves(&p)
			if len(legal) == 0 {
				break
			}
			p.Make(legal[rng.Next()%uint64(len(legal))])
		}
		m := chess.Move(v)
		if got, want := p.IsLegal(m), slices.Contains(legalMoves(&p), m); got != want {
			t.Fatalf("%q: IsLegal(%v) = %v, want %v", p.FEN(), m, got, want)
		}
	})
}
