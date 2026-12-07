package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func distinctMiddlegame(t chess.PieceType, sq chess.Square) int {
	return 1000*int(t) + int(sq) + 1
}

func distinctEndgame(t chess.PieceType, sq chess.Square) int {
	return 2000*int(t) - int(sq) + 100
}

func TestTablesHoldWhitesValuesAndBlacksMirroredAndNegated(t *testing.T) {
	tables := newPieceSquareTables(distinctMiddlegame, distinctEndgame)
	for pt := range chess.NoPieceType {
		white, black := chess.NewPiece(chess.White, pt), chess.NewPiece(chess.Black, pt)
		for sq := range chess.NoSquare {
			mirrored := sq ^ mirrorRanks
			if got, want := int(tables.mg[white][sq]), distinctMiddlegame(pt, sq); got != want {
				t.Fatalf("middlegame %v on %v = %d, want %d", white, sq, got, want)
			}
			if got, want := int(tables.eg[black][mirrored]), -distinctEndgame(pt, sq); got != want {
				t.Fatalf("endgame %v on %v = %d, want %d", black, mirrored, got, want)
			}
		}
	}
}

func TestTableSumOfTheMirroredPositionIsNegated(t *testing.T) {
	tables := newPieceSquareTables(distinctMiddlegame, distinctEndgame)
	for _, fen := range testFENs {
		p, mirrored := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		mg, eg := tables.sum(&p)
		mirroredMG, mirroredEG := tables.sum(&mirrored)
		if mirroredMG != -mg || mirroredEG != -eg {
			t.Fatalf("%q sums to %d, %d but its mirror to %d, %d", fen, mg, eg, mirroredMG, mirroredEG)
		}
	}
}
