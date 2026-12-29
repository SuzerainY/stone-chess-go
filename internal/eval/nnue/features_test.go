package nnue

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestEachPerspectiveGivesEveryPieceAndSquareItsOwnInput(t *testing.T) {
	for perspective := range chess.Color(chess.NumColors) {
		var seen [Inputs]bool
		for pc := range chess.Piece(chess.NumPieces) {
			for sq := range chess.Square(chess.NumSquares) {
				seen[features[perspective][pc][sq]] = true
			}
		}
		for input, ok := range seen {
			if !ok {
				t.Errorf("perspective %v: no piece and square has input %d", perspective, input)
			}
		}
	}
}

func TestBlacksInputsAreWhitesForTheColourFlippedPiece(t *testing.T) {
	for pc := range chess.Piece(chess.NumPieces) {
		for sq := range chess.Square(chess.NumSquares) {
			if got, want := features[chess.Black][pc][sq], features[chess.White][pc^1][sq^blackMirror]; got != want {
				t.Fatalf("%v on %v: Black's input %d, White's for the flip %d", pc, sq, got, want)
			}
		}
	}
}

func TestWhitesInputIsTheOpponentOffsetPlusTypeAndSquare(t *testing.T) {
	cases := []struct {
		pc   chess.Piece
		sq   chess.Square
		want uint16
	}{
		{chess.WhitePawn, chess.A1, 0},
		{chess.WhiteKing, chess.H8, 5*typeInputs + 63},
		{chess.BlackPawn, chess.A1, opponentInputs},
		{chess.BlackQueen, chess.E4, opponentInputs + 4*typeInputs + uint16(chess.E4)},
	}
	for _, c := range cases {
		if got := features[chess.White][c.pc][c.sq]; got != c.want {
			t.Errorf("%v on %v: input %d, want %d", c.pc, c.sq, got, c.want)
		}
	}
}
