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

	placements = [chess.NumPieceTypes]func(*Weights, chess.Square) (int, int){
		chess.Pawn:   pawnPlacement,
		chess.Knight: knightPlacement,
		chess.Bishop: bishopPlacement,
		chess.Rook:   rookPlacement,
		chess.Queen:  queenPlacement,
		chess.King:   kingPlacement,
	}
)

func pieceSquare(w *Weights, pt chess.PieceType, sq chess.Square) (int, int) {
	mg, eg := placements[pt](w, sq)
	return w[materialMG[pt]] + mg, w[materialEG[pt]] + eg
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

func pawnPlacement(w *Weights, sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	advance := r - firstPawnRank
	mg := w[pawnAdvanceMG]*advance*pawnAdvanceFiles[f] +
		w[pawnCentreMG]*min(advance, pawnCentreCap)*pawnCentreFiles[f] -
		w[rookPawnMG]*rookPawnFiles[f]
	eg := w[pawnAdvanceEG]*advance*advance - w[rookPawnEG]*rookPawnFiles[f]
	return mg, eg
}

func knightPlacement(w *Weights, sq chess.Square) (int, int) {
	reach := chess.KnightAttacks(sq).Count() - knightBaseline
	centre := squareCentreDistance(sq)
	mg := w[knightReachMG]*reach - w[knightCentreMG]*centre
	eg := w[knightReachEG]*reach - w[knightCentreEG]*centre
	return mg, eg
}

func bishopPlacement(w *Weights, sq chess.Square) (int, int) {
	c := ring(sq)
	mg := w[bishopRingMG]*c + w[longDiagonalMG]*indicator(longDiagonals.Has(sq))
	return mg, w[bishopRingEG] * c
}

func rookPlacement(w *Weights, sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	seventh := indicator(r == seventhRank)
	mg := w[rookSeventhMG]*seventh + w[rookFileMG]*(1-centreDistance(f))
	return mg, w[rookSeventhEG] * seventh
}

func queenPlacement(w *Weights, sq chess.Square) (int, int) {
	c := ring(sq)
	return w[queenRingMG] * c, w[queenRingEG] * c
}

func kingPlacement(w *Weights, sq chess.Square) (int, int) {
	f, r := fileRank(sq)
	mg := w[kingShelterMG[centreDistance(f)]] - w[kingAdvanceMG]*r
	return mg, -w[kingCentreEG] * squareCentreDistance(sq)
}
