package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func middlegameAt(pt chess.PieceType, squares ...chess.Square) []int {
	values := make([]int, len(squares))
	for i, sq := range squares {
		values[i], _ = placements[pt](&weights, sq)
	}
	return values
}

func endgameAt(pt chess.PieceType, squares ...chess.Square) []int {
	values := make([]int, len(squares))
	for i, sq := range squares {
		_, values[i] = placements[pt](&weights, sq)
	}
	return values
}

func strictlyDescending(values []int) bool {
	for i := 1; i < len(values); i++ {
		if values[i] >= values[i-1] {
			return false
		}
	}
	return true
}

func gain(values []int) int {
	return values[0] - values[1]
}

func TestPlacementIsTheSameOnMirroredFiles(t *testing.T) {
	const mirrorFiles chess.Square = 7
	for pt := range chess.NoPieceType {
		for sq := range chess.NoSquare {
			mg, eg := placements[pt](&weights, sq)
			mirroredMG, mirroredEG := placements[pt](&weights, sq^mirrorFiles)
			if mirroredMG != mg || mirroredEG != eg {
				t.Fatalf("%v on %v and on %v differ: %d, %d against %d, %d",
					pt, sq, sq^mirrorFiles, mg, eg, mirroredMG, mirroredEG)
			}
		}
	}
}

func TestPieceSquareAddsMaterialToPlacement(t *testing.T) {
	for pt := range chess.NoPieceType {
		mg, eg := pieceSquare(&weights, pt, chess.E4)
		placementMG, placementEG := placements[pt](&weights, chess.E4)
		if mg != weights[materialMG[pt]]+placementMG || eg != weights[materialEG[pt]]+placementEG {
			t.Fatalf("%v on e4 = %d, %d, not material plus placement", pt, mg, eg)
		}
	}
}

func TestPawnsGainAsTheyAdvance(t *testing.T) {
	for f := range chess.File(chess.NumFiles) {
		for r := chess.Rank2; r < chess.Rank7; r++ {
			ahead, here := chess.NewSquare(f, r+1), chess.NewSquare(f, r)
			if !strictlyDescending(endgameAt(chess.Pawn, ahead, here)) {
				t.Fatalf("endgame pawn on %v is not worth more than on %v", ahead, here)
			}
			if gain(middlegameAt(chess.Pawn, ahead, here)) < 0 {
				t.Fatalf("middlegame pawn on %v is worth less than on %v", ahead, here)
			}
		}
	}
}

func TestCentrePawnsBeatFlankPawnsAndRookPawnsLose(t *testing.T) {
	for r := chess.Rank3; r <= chess.Rank7; r++ {
		e, c, b, a := chess.NewSquare(chess.FileE, r), chess.NewSquare(chess.FileC, r),
			chess.NewSquare(chess.FileB, r), chess.NewSquare(chess.FileA, r)
		if !strictlyDescending(middlegameAt(chess.Pawn, e, c, b, a)) {
			t.Fatalf("middlegame pawns on rank %v do not order e > c > b > a", r)
		}
		if !strictlyDescending(endgameAt(chess.Pawn, b, a)) {
			t.Fatalf("endgame rook pawn on %v is not worth less than on %v", a, b)
		}
	}
}

func TestMinorsAndQueensPreferTheCentre(t *testing.T) {
	for _, pt := range []chess.PieceType{chess.Knight, chess.Bishop, chess.Queen} {
		for _, edge := range []chess.Square{chess.A4, chess.H5, chess.D1, chess.E8} {
			if !strictlyDescending(middlegameAt(pt, chess.E4, edge)) ||
				!strictlyDescending(endgameAt(pt, chess.E4, edge)) {
				t.Fatalf("%v on e4 is not worth more than on %v", pt, edge)
			}
		}
	}
}

func TestKnightsAreWorstInTheCorner(t *testing.T) {
	corners := chess.A1.Bitboard() | chess.H1.Bitboard() | chess.A8.Bitboard() | chess.H8.Bitboard()
	for sq := range chess.NoSquare {
		if !corners.Has(sq) && !strictlyDescending(middlegameAt(chess.Knight, sq, chess.A1)) {
			t.Fatalf("a knight on %v is not worth more than in the corner", sq)
		}
	}
}

func TestBishopsOnALongDiagonalGainInTheMiddlegameOnly(t *testing.T) {
	onDiagonal, offDiagonal := chess.C3, chess.D3
	if got := gain(middlegameAt(chess.Bishop, onDiagonal, offDiagonal)); got != weights[longDiagonalMG] {
		t.Fatalf("a bishop on the long diagonal gains %d in the middlegame, want %d", got, weights[longDiagonalMG])
	}
	if got := gain(endgameAt(chess.Bishop, onDiagonal, offDiagonal)); got != 0 {
		t.Fatalf("a bishop on the long diagonal gains %d in the endgame, want 0", got)
	}
}

func TestLongDiagonalsAreTheTwoCornerToCornerDiagonals(t *testing.T) {
	for sq := range chess.NoSquare {
		f, r := fileRank(sq)
		if want := f == r || f+r == chess.NumFiles-1; longDiagonals.Has(sq) != want {
			t.Fatalf("%v: on a long diagonal = %v, want %v", sq, longDiagonals.Has(sq), want)
		}
	}
}

func TestRooksGainOnTheSeventhRankAndOnCentralFiles(t *testing.T) {
	if gain(middlegameAt(chess.Rook, chess.A7, chess.A6)) != weights[rookSeventhMG] ||
		gain(endgameAt(chess.Rook, chess.A7, chess.A6)) != weights[rookSeventhEG] {
		t.Fatal("a rook on the seventh rank does not gain the seventh-rank bonus")
	}
	if !strictlyDescending(middlegameAt(chess.Rook, chess.D1, chess.C1, chess.A1)) {
		t.Fatal("middlegame rooks do not prefer central files")
	}
}

func TestKingsShelterInTheMiddlegameAndCentraliseInTheEndgame(t *testing.T) {
	if !strictlyDescending(middlegameAt(chess.King, chess.G1, chess.E1)) ||
		!strictlyDescending(middlegameAt(chess.King, chess.B1, chess.D1)) {
		t.Fatal("a middlegame king is not safer on b1 or g1 than in the centre")
	}
	if got := gain(middlegameAt(chess.King, chess.G1, chess.G2)); got != weights[kingAdvanceMG] {
		t.Fatalf("a middlegame king loses %d per rank, want %d", got, weights[kingAdvanceMG])
	}
	if !strictlyDescending(endgameAt(chess.King, chess.E4, chess.E1, chess.A1)) {
		t.Fatal("an endgame king does not prefer the centre")
	}
}
