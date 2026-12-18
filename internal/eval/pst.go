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

const longDiagonals chess.Bitboard = 0x8142241818244281

var (
	pawnAdvanceFiles = [chess.NumFiles]int{0, 0, 1, 1, 1, 1, 0, 0}
	pawnCentreFiles  = [chess.NumFiles]int{0, 0, 0, 1, 1, 0, 0, 0}
	rookPawnFiles    = [chess.NumFiles]int{1, 0, 0, 0, 0, 0, 0, 1}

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
	return weights[materialMG[pt]] + mg, weights[materialEG[pt]] + eg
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
	mg := weights[pawnAdvanceMG]*advance*pawnAdvanceFiles[f] +
		weights[pawnCentreMG]*min(advance, pawnCentreCap)*pawnCentreFiles[f] -
		weights[rookPawnMG]*rookPawnFiles[f]
	eg := weights[pawnAdvanceEG]*advance*advance - weights[rookPawnEG]*rookPawnFiles[f]
	return mg, eg
}

func knightPlacement(sq chess.Square) (int, int) {
	mobility := chess.KnightAttacks(sq).Count() - knightBaseline
	centre := squareCentreDistance(sq)
	mg := weights[knightMobilityMG]*mobility - weights[knightCentreMG]*centre
	eg := weights[knightMobilityEG]*mobility - weights[knightCentreEG]*centre
	return mg, eg
}

func bishopPlacement(sq chess.Square) (int, int) {
	c := ring(sq)
	mg := weights[bishopRingMG]*c + weights[longDiagonalMG]*indicator(longDiagonals.Has(sq))
	return mg, weights[bishopRingEG] * c
}

func rookPlacement(sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	seventh := indicator(r == seventhRank)
	mg := weights[rookSeventhMG]*seventh + weights[rookFileMG]*(1-centreDistance(f))
	return mg, weights[rookSeventhEG] * seventh
}

func queenPlacement(sq chess.Square) (int, int) {
	c := ring(sq)
	return weights[queenRingMG] * c, weights[queenRingEG] * c
}

func kingPlacement(sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	mg := weights[kingShelterMG[centreDistance(f)]] - weights[kingAdvanceMG]*r
	return mg, -weights[kingCentreEG] * squareCentreDistance(sq)
}
