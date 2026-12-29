package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
			if got, _ := tables.values[white][sq].unpack(); got != mg {
				t.Fatalf("middlegame %v on %v = %d, want %d", white, sq, got, mg)
			}
			if _, got := tables.values[black][sq^mirrorRanks].unpack(); got != -eg {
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

const (
	weightSeed = 7
	weightCap  = 1000
)

func randomWeights() weightTable {
	source := chess.SplitMix(weightSeed)
	var w weightTable
	for k := range noWeight {
		w[k] = source.Below(2*weightCap) - weightCap
	}
	return w
}

func TestATablesEntryIsMaterialPlusPlacement(t *testing.T) {
	w := randomWeights()
	value := valuesOf(&w)
	for pt := range chess.NoPieceType {
		for sq := range chess.NoSquare {
			mg, eg := value(pt, sq)
			if mg != w[materialMG[pt]]+w[placementWeight(middlegame, pt, sq)] ||
				eg != w[materialEG[pt]]+w[placementWeight(endgame, pt, sq)] {
				t.Fatalf("%v on %v = %d, %d, not material plus placement", pt, sq, mg, eg)
			}
		}
	}
}

func TestPawnsHaveNoPlacementOnTheFirstOrLastRank(t *testing.T) {
	for h := range numHalves {
		for b := chess.Rank1.Bitboard() | chess.Rank8.Bitboard(); b != 0; {
			sq := b.PopLSB()
			if v := weights[placementWeight(half(h), chess.Pawn, sq)]; v != 0 {
				t.Errorf("a pawn on %v has placement %d in half %d", sq, v, h)
			}
		}
	}
}

func TestTheKingsLookupEqualsTheSumOverTheKings(t *testing.T) {
	tables := newPieceSquareTables(distinctValues)
	for _, fen := range testFENs {
		p := mustParse(t, fen)
		want := tables.sum(&p, chess.WhiteKing, chess.NoPiece)
		if mg, eg := tables.kings(&p); mg != want.mg || eg != want.eg {
			t.Fatalf("%q: kings give %d/%d, the sum %d/%d", fen, mg, eg, want.mg, want.eg)
		}
	}
}
