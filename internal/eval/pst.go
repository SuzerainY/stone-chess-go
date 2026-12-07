package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

const (
	centreLow      = 3
	centreHigh     = 4
	ringCentre     = 3
	ringScale      = 2
	seventhRank    = 6
	firstPawnRank  = 1
	pawnCentreCap  = 3
	knightBaseline = 5
)

const (
	pawnAdvanceMG    = 3
	pawnCentreMG     = 5
	rookPawnMG       = 10
	pawnAdvanceEG    = 4
	rookPawnEG       = 5
	knightMobilityMG = 5
	knightCentreMG   = 3
	knightMobilityEG = 4
	knightCentreEG   = 2
	bishopRingMG     = 4
	longDiagonalMG   = 6
	bishopRingEG     = 3
	rookSeventhMG    = 20
	rookFileMG       = 4
	rookSeventhEG    = 10
	queenRingMG      = 1
	queenRingEG      = 3
	kingAdvanceMG    = 20
	kingCentreEG     = 10
)

const longDiagonals chess.Bitboard = 0x8142241818244281

var (
	materialMG = [chess.NumPieceTypes]int{
		chess.Pawn: 85, chess.Knight: 320, chess.Bishop: 330, chess.Rook: 470, chess.Queen: 950,
	}
	materialEG = [chess.NumPieceTypes]int{
		chess.Pawn: 110, chess.Knight: 290, chess.Bishop: 310, chess.Rook: 520, chess.Queen: 950,
	}

	pawnAdvanceFiles = [chess.NumFiles]int{0, 0, 1, 1, 1, 1, 0, 0}
	pawnCentreFiles  = [chess.NumFiles]int{0, 0, 0, 1, 1, 0, 0, 0}
	rookPawnFiles    = [chess.NumFiles]int{1, 0, 0, 0, 0, 0, 0, 1}
	kingShelterMG    = [ringCentre + 1]int{-15, 0, 15, 10}

	placements = [chess.NumPieceTypes]func(chess.Square) (int, int){
		chess.Pawn:   pawnPlacement,
		chess.Knight: knightPlacement,
		chess.Bishop: bishopPlacement,
		chess.Rook:   rookPlacement,
		chess.Queen:  queenPlacement,
		chess.King:   kingPlacement,
	}
)

func pieceSquare(pt chess.PieceType, sq chess.Square) (int, int) {
	mg, eg := placements[pt](sq)
	return materialMG[pt] + mg, materialEG[pt] + eg
}

func fileRank(sq chess.Square) (int, int) {
	return int(sq.File()), int(sq.Rank())
}

func centreDistance(x int) int {
	return max(centreLow-x, x-centreHigh)
}

func squareCentreDistance(sq chess.Square) int {
	f, r := fileRank(sq)
	return centreDistance(f) + centreDistance(r)
}

func ring(sq chess.Square) int {
	f, r := fileRank(sq)
	return ringScale*(ringCentre-max(centreDistance(f), centreDistance(r))) - ringCentre
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}

func pawnPlacement(sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	advance := r - firstPawnRank
	mg := pawnAdvanceMG*advance*pawnAdvanceFiles[f] +
		pawnCentreMG*min(advance, pawnCentreCap)*pawnCentreFiles[f] -
		rookPawnMG*rookPawnFiles[f]
	eg := pawnAdvanceEG*advance*advance - rookPawnEG*rookPawnFiles[f]
	return mg, eg
}

func knightPlacement(sq chess.Square) (int, int) {
	mobility := chess.KnightAttacks(sq).Count() - knightBaseline
	centre := squareCentreDistance(sq)
	return knightMobilityMG*mobility - knightCentreMG*centre, knightMobilityEG*mobility - knightCentreEG*centre
}

func bishopPlacement(sq chess.Square) (int, int) {
	c := ring(sq)
	return bishopRingMG*c + longDiagonalMG*indicator(longDiagonals.Has(sq)), bishopRingEG * c
}

func rookPlacement(sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	seventh := indicator(r == seventhRank)
	return rookSeventhMG*seventh + rookFileMG*(1-centreDistance(f)), rookSeventhEG * seventh
}

func queenPlacement(sq chess.Square) (int, int) {
	c := ring(sq)
	return queenRingMG * c, queenRingEG * c
}

func kingPlacement(sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	return kingShelterMG[centreDistance(f)] - kingAdvanceMG*r, -kingCentreEG * squareCentreDistance(sq)
}
