package search

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func seeScores(p *board.Position, m chess.Move, value int) bool {
	return see(p, m, value) && !see(p, m, value+1)
}

func TestSEEScoresTheExchangeOnTheTargetSquare(t *testing.T) {
	cases := []struct {
		name, fen, move string
		want            int
	}{
		{"a pawn takes an undefended knight", "4k3/8/8/3n4/4P3/8/8/4K3 w - - 0 1", "e4d5", 300},
		{"a queen takes a pawn defended by a pawn", "4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1", "d1d5", -800},
		{"a bishop takes a knight defended by a pawn", "4k3/8/2p5/3n4/8/5B2/8/4K3 w - - 0 1", "f3d5", 0},
		{"a knight takes a bishop defended by a pawn", "4k3/8/2p5/3b4/8/4N3/8/4K3 w - - 0 1", "e3d5", 0},
		{"a quiet move to a square a pawn attacks", "4k3/8/4p3/8/8/2N5/8/4K3 w - - 0 1", "c3d5", -300},
		{"castling, onto a rook square the enemy attacks", "4k2r/8/8/8/8/8/8/4K2R w K - 0 1", "e1g1", 0},
		{"en passant lifts the victim off its own square", "3qk3/8/8/3pP3/8/8/8/3R2K1 w - d6 0 1", "e5d6", 100},
		{"the king takes an undefended piece", "4k3/8/8/8/8/8/4n3/4K3 w - - 0 1", "e1e2", 300},
		{"the king recaptures when nothing else attacks", "6k1/5p2/8/8/8/8/8/5RK1 w - - 0 1", "f1f7", -400},
		{"the king does not recapture into an attack", "6k1/5p2/8/8/2B5/8/8/5RK1 w - - 0 1", "f1f7", 100},
		{"a king does not capture a square the other king guards", "8/2pk4/8/3K4/8/8/8/7B b - - 0 1", "c7c6", 0},
		{"a rook battery recaptures through the first rook", "3r2k1/8/8/3p4/8/8/3R4/3R2K1 w - - 0 1", "d2d5", 100},
		{"a queen recaptures behind its bishop", "6k1/8/4p3/3p4/8/1B6/Q7/6K1 w - - 0 1", "b3d5", -100},
		{"a promotion counts the promoted piece", "4k3/P7/8/8/8/8/8/4K3 w - - 0 1", "a7a8q", 800},
		{"a promotion to a defended square loses the queen", "1r2k3/P7/8/8/8/8/8/4K3 w - - 0 1", "a7a8q", -100},
		{"a capturing promotion counts both pieces", "1r2k3/P7/8/8/8/8/8/4K3 w - - 0 1", "a7b8q", 1300},
	}
	for _, c := range cases {
		p := positionAfter(t, c.fen, "")
		if m := legalMove(t, &p, c.move); !seeScores(&p, m, c.want) {
			t.Errorf("%s: SEE of %s in %q is not %d", c.name, c.move, c.fen, c.want)
		}
	}
}

func TestSEECountsPinnedPiecesAsAttackers(t *testing.T) {
	const fen = "4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1"
	p := positionAfter(t, fen, "")
	if m := legalMove(t, &p, "e1e5"); !seeScores(&p, m, pawnExchangeValue-rookExchangeValue) {
		t.Fatalf("Rxe5 in %q: SEE ignores pins, so the pinned knight's recapture should count", fen)
	}
}

func TestSEEValuesBishopAndKnightAlike(t *testing.T) {
	if exchangeValues[chess.Bishop] != exchangeValues[chess.Knight] {
		t.Fatalf("bishop %d and knight %d differ: trading one for the other would count as losing",
			exchangeValues[chess.Bishop], exchangeValues[chess.Knight])
	}
}

type exchangeBoard struct {
	p  *board.Position
	to chess.Square
}

func (b exchangeBoard) attackers(occ chess.Bitboard, side chess.Color) chess.Bitboard {
	return b.p.AttackersTo(b.to, occ) & occ & b.p.Occupancy(side)
}

func (b exchangeBoard) cheapest(attackers chess.Bitboard) chess.Square {
	best := attackers.LSB()
	for rest := attackers; rest != 0; {
		if sq := rest.PopLSB(); b.p.PieceOn(sq).Type() < b.p.PieceOn(best).Type() {
			best = sq
		}
	}
	return best
}

func (b exchangeBoard) bestRecapture(occ chess.Bitboard, side chess.Color, standing int, everyOrder bool) int {
	attackers := b.attackers(occ, side)
	if !everyOrder && attackers != 0 {
		attackers = b.cheapest(attackers).Bitboard()
	}
	best := 0
	for attackers != 0 {
		sq := attackers.PopLSB()
		after := occ &^ sq.Bitboard()
		piece := b.p.PieceOn(sq).Type()
		if piece == chess.King && b.attackers(after, side.Other()) != 0 {
			continue
		}
		best = max(best, standing-b.bestRecapture(after, side.Other(), exchangeValues[piece], everyOrder))
	}
	return best
}

func exchangeOracle(p *board.Position, m chess.Move, everyOrder bool) int {
	from, to := m.From(), m.To()
	captured, victim := p.PieceOn(to), to
	if m.Kind() == chess.EnPassant {
		victim = chess.NewSquare(to.File(), from.Rank())
		captured = p.PieceOn(victim)
	}
	occ := (p.Occupancy(chess.White) | p.Occupancy(chess.Black)) &^ from.Bitboard() &^ victim.Bitboard()
	mover := exchangeValues[p.PieceOn(from).Type()]
	b := exchangeBoard{p: p, to: to}
	return exchangeValues[captured.Type()] - b.bestRecapture(occ, p.Side().Other(), mover, everyOrder)
}

func randomPlayoutPositions(seed uint64, games, plies int) []board.Position {
	rng := chess.SplitMix(seed)
	var positions []board.Position
	for range games {
		p := board.StartPosition()
		for range plies {
			var list board.MoveList
			p.GenerateLegal(&list)
			if list.Len() == 0 || p.IsDraw(1) {
				break
			}
			p.Make(list.Moves()[rng.Next()%uint64(list.Len())])
			positions = append(positions, p)
		}
	}
	return positions
}

func exchangeMoves(p *board.Position) []chess.Move {
	var moves []chess.Move
	for _, m := range legalMoves(p) {
		if m.Kind() == chess.Normal || m.Kind() == chess.EnPassant {
			moves = append(moves, m)
		}
	}
	return moves
}

func TestSEEAgreesWithAnExchangeMinimaxOnRandomPositions(t *testing.T) {
	const seed, games, plies = 7, 200, 120
	for _, p := range randomPlayoutPositions(seed, games, plies) {
		for _, m := range exchangeMoves(&p) {
			if want := exchangeOracle(&p, m, false); !seeScores(&p, m, want) {
				t.Fatalf("SEE of %v in %q is not the minimax %d", m, p.FEN(), want)
			}
		}
	}
}

func TestSEECapturesWithTheLeastValuableAttackerFirst(t *testing.T) {
	const fen = "2k1n1n1/p3q3/Pr3p2/2p1p3/2p1p1B1/2K2N1b/1N1R4/8 b - - 3 55"
	p := positionAfter(t, fen, "")
	m := legalMove(t, &p, "e7d7")
	if best := exchangeOracle(&p, m, true); best != -queenExchangeValue || !seeScores(&p, m, -600) {
		t.Fatalf("Qd7 in %q: want SEE -600, Bxd7 first uncovering Bh3, though Rxd7 first wins the queen (%d)",
			fen, best)
	}
}
