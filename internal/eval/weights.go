package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type weight uint8

const (
	pawnValueMG weight = iota
	knightValueMG
	bishopValueMG
	rookValueMG
	queenValueMG
	pawnValueEG
	knightValueEG
	bishopValueEG
	rookValueEG
	queenValueEG
	pawnAdvanceMG
	pawnCentreMG
	rookPawnMG
	pawnAdvanceEG
	rookPawnEG
	knightMobilityMG
	knightCentreMG
	knightMobilityEG
	knightCentreEG
	bishopRingMG
	longDiagonalMG
	bishopRingEG
	rookSeventhMG
	rookFileMG
	rookSeventhEG
	queenRingMG
	queenRingEG
	kingCentreFilesMG
	kingNearCentreFilesMG
	kingKnightFilesMG
	kingRookFilesMG
	kingAdvanceMG
	kingCentreEG
	bishopPairMG
	bishopPairEG
	passerMG
	passerEGBase
	passerEG
	freePasserMG
	freePasserEG
	passerEnemyKingEG
	passerOwnKingEG
	tempoMG
	noWeight
	numWeights
)

var (
	weights = [numWeights]int{
		pawnValueMG: 85, knightValueMG: 320, bishopValueMG: 330, rookValueMG: 470, queenValueMG: 950,
		pawnValueEG: 110, knightValueEG: 290, bishopValueEG: 310, rookValueEG: 520, queenValueEG: 950,
		pawnAdvanceMG: 3, pawnCentreMG: 5, rookPawnMG: 10, pawnAdvanceEG: 4, rookPawnEG: 5,
		knightMobilityMG: 5, knightCentreMG: 3, knightMobilityEG: 4, knightCentreEG: 2,
		bishopRingMG: 4, longDiagonalMG: 6, bishopRingEG: 3,
		rookSeventhMG: 20, rookFileMG: 4, rookSeventhEG: 10,
		queenRingMG: 1, queenRingEG: 3,
		kingCentreFilesMG: -15, kingNearCentreFilesMG: 0, kingKnightFilesMG: 15, kingRookFilesMG: 10,
		kingAdvanceMG: 20, kingCentreEG: 10,
		bishopPairMG: 30, bishopPairEG: 50,
		passerMG: 4, passerEGBase: 10, passerEG: 6, freePasserMG: 1, freePasserEG: 3,
		passerEnemyKingEG: 8, passerOwnKingEG: 4,
		tempoMG: 10,
	}

	materialMG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueMG, chess.Knight: knightValueMG, chess.Bishop: bishopValueMG,
		chess.Rook: rookValueMG, chess.Queen: queenValueMG, chess.King: noWeight,
	}
	materialEG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueEG, chess.Knight: knightValueEG, chess.Bishop: bishopValueEG,
		chess.Rook: rookValueEG, chess.Queen: queenValueEG, chess.King: noWeight,
	}
	kingShelterMG = [ringCentre + 1]weight{kingCentreFilesMG, kingNearCentreFilesMG, kingKnightFilesMG, kingRookFilesMG}

	endgameMaterial = materialValues(materialEG)
)

func materialValues(material [chess.NumPieceTypes]weight) [chess.NumPieceTypes]int {
	var values [chess.NumPieceTypes]int
	for pt, w := range material {
		values[pt] = weights[w]
	}
	return values
}
