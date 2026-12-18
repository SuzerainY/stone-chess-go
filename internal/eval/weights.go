package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type weight uint8

type Weights [numWeights]int

type half uint8

const (
	middlegame half = iota
	endgame
	sideToMove
	numHalves
)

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
	knightReachMG
	knightCentreMG
	knightReachEG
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
	materialMG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueMG, chess.Knight: knightValueMG, chess.Bishop: bishopValueMG,
		chess.Rook: rookValueMG, chess.Queen: queenValueMG, chess.King: noWeight,
	}
	materialEG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueEG, chess.Knight: knightValueEG, chess.Bishop: bishopValueEG,
		chess.Rook: rookValueEG, chess.Queen: queenValueEG, chess.King: noWeight,
	}
	kingShelterMG = [ringCentre + 1]weight{kingCentreFilesMG, kingNearCentreFilesMG, kingKnightFilesMG, kingRookFilesMG}

	weightHalves = [numWeights]half{
		pawnValueEG: endgame, knightValueEG: endgame, bishopValueEG: endgame, rookValueEG: endgame,
		queenValueEG: endgame, pawnAdvanceEG: endgame, rookPawnEG: endgame, knightReachEG: endgame,
		knightCentreEG: endgame, bishopRingEG: endgame, rookSeventhEG: endgame, queenRingEG: endgame,
		kingCentreEG: endgame, bishopPairEG: endgame, passerEGBase: endgame, passerEG: endgame,
		freePasserEG: endgame, passerEnemyKingEG: endgame, passerOwnKingEG: endgame,
		tempoMG: sideToMove,
	}

	endgameMaterial = materialValues(materialEG)

	weightIdentifiers = [numWeights]string{
		"pawnValueMG", "knightValueMG", "bishopValueMG", "rookValueMG", "queenValueMG", "pawnValueEG",
		"knightValueEG", "bishopValueEG", "rookValueEG", "queenValueEG", "pawnAdvanceMG", "pawnCentreMG",
		"rookPawnMG", "pawnAdvanceEG", "rookPawnEG", "knightReachMG", "knightCentreMG", "knightReachEG",
		"knightCentreEG", "bishopRingMG", "longDiagonalMG", "bishopRingEG", "rookSeventhMG", "rookFileMG",
		"rookSeventhEG", "queenRingMG", "queenRingEG", "kingCentreFilesMG", "kingNearCentreFilesMG",
		"kingKnightFilesMG", "kingRookFilesMG", "kingAdvanceMG", "kingCentreEG", "bishopPairMG", "bishopPairEG",
		"passerMG", "passerEGBase", "passerEG", "freePasserMG", "freePasserEG", "passerEnemyKingEG",
		"passerOwnKingEG", "tempoMG", "noWeight",
	}
)

func materialValues(material [chess.NumPieceTypes]weight) [chess.NumPieceTypes]int {
	var values [chess.NumPieceTypes]int
	for pt, w := range material {
		values[pt] = weights[w]
	}
	return values
}

const NumTuned = int(noWeight)

func WeightIdentifier(k int) string {
	return weightIdentifiers[k]
}
