package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func distinctValues(t chess.PieceType, sq chess.Square) (int, int) {
	return 1000*int(t) + int(sq) + 1, 2000*int(t) - int(sq) + 100
}

func TestTablesHoldWhitesValuesAndBlacksMirroredAndNegated(t *testing.T) {
	tables := newPieceSquareTables(distinctValues)
	for pt := range chess.NoPieceType {
		white, black := chess.NewPiece(chess.White, pt), chess.NewPiece(chess.Black, pt)
		for sq := range chess.NoSquare {
			mg, eg := distinctValues(pt, sq)
			if got := int(tables.mg[white][sq]); got != mg {
				t.Fatalf("middlegame %v on %v = %d, want %d", white, sq, got, mg)
			}
			if got := int(tables.eg[black][sq^mirrorRanks]); got != -eg {
				t.Fatalf("endgame %v on %v = %d, want %d", black, sq^mirrorRanks, got, -eg)
			}
		}
	}
}

func TestTableSumOfTheMirroredPositionIsNegated(t *testing.T) {
	tables := newPieceSquareTables(distinctValues)
	for _, fen := range testFENs {
		p, mirrored := mustParse(t, fen), mustParse(t, mirroredFEN(fen))
		s, m := tables.sum(&p, chess.WhitePawn, chess.NoPiece), tables.sum(&mirrored, chess.WhitePawn, chess.NoPiece)
		if m.mg != -s.mg || m.eg != -s.eg || m.phase != s.phase {
			t.Fatalf("%q sums to %+v but its mirror to %+v", fen, s, m)
		}
	}
}

func TestTableSumOverAPieceRangeCountsOnlyThosePieces(t *testing.T) {
	tables := newPieceSquareTables(distinctValues)
	p := mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 0 1")
	kingMG := tables.sum(&p, chess.WhiteKing, chess.NoPiece).mg
	allMG := tables.sum(&p, chess.WhitePawn, chess.NoPiece).mg
	rookMG, _ := distinctValues(chess.Rook, chess.A1)
	if allMG-kingMG != rookMG {
		t.Fatalf("pieces below the kings sum to %d, want the rook's %d", allMG-kingMG, rookMG)
	}
}
