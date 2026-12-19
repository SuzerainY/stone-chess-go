package eval

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type weight uint16

type Weights [numWeights]int

type half uint8

const (
	middlegame half = iota
	endgame
	sideToMove
	numHalves
)

const numPlacedHalves = int(endgame) + 1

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
	numNamed
)

const (
	firstPlacement = numNamed
	noWeight       = firstPlacement + weight(numPlacedHalves*chess.NumPieceTypes*chess.NumSquares)
	numWeights     = noWeight + 1
)

type namedWeights [numNamed]int

type placementTables [numPlacedHalves][chess.NumPieceTypes][chess.NumSquares]int

var (
	materialMG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueMG, chess.Knight: knightValueMG, chess.Bishop: bishopValueMG,
		chess.Rook: rookValueMG, chess.Queen: queenValueMG, chess.King: noWeight,
	}
	materialEG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueEG, chess.Knight: knightValueEG, chess.Bishop: bishopValueEG,
		chess.Rook: rookValueEG, chess.Queen: queenValueEG, chess.King: noWeight,
	}
	materials = [numPlacedHalves][chess.NumPieceTypes]weight{middlegame: materialMG, endgame: materialEG}

	weightHalves = newWeightHalves()

	endgameMaterial = materialValues(materialEG)

	weightIdentifiers = newWeightIdentifiers()
)

func placementWeight(h half, pt chess.PieceType, sq chess.Square) weight {
	return firstPlacement + weight((int(h)*chess.NumPieceTypes+int(pt))*chess.NumSquares+int(sq))
}

func newWeights(named *namedWeights, tables *placementTables) Weights {
	var w Weights
	copy(w[:], named[:])
	for h := range numPlacedHalves {
		for pt := range chess.NoPieceType {
			for i, v := range &tables[h][pt] {
				w[placementWeight(half(h), pt, chess.Square(i)^mirrorRanks)] = v
			}
		}
	}
	return w
}

func newWeightHalves() [numWeights]half {
	h := [numWeights]half{
		pawnValueEG: endgame, knightValueEG: endgame, bishopValueEG: endgame, rookValueEG: endgame,
		queenValueEG: endgame, bishopPairEG: endgame, passerEGBase: endgame, passerEG: endgame,
		freePasserEG: endgame, passerEnemyKingEG: endgame, passerOwnKingEG: endgame,
		tempoMG: sideToMove,
	}
	for pt := range chess.NoPieceType {
		for sq := range chess.NoSquare {
			h[placementWeight(endgame, pt, sq)] = endgame
		}
	}
	return h
}

func newWeightIdentifiers() [numWeights]string {
	ids := [numWeights]string{
		"pawnValueMG", "knightValueMG", "bishopValueMG", "rookValueMG", "queenValueMG", "pawnValueEG",
		"knightValueEG", "bishopValueEG", "rookValueEG", "queenValueEG", "bishopPairMG", "bishopPairEG",
		"passerMG", "passerEGBase", "passerEG", "freePasserMG", "freePasserEG", "passerEnemyKingEG",
		"passerOwnKingEG", "tempoMG",
	}
	halfNames := [numPlacedHalves]string{middlegame: "MG", endgame: "EG"}
	for h, name := range halfNames {
		for pt := range chess.NoPieceType {
			for sq := range chess.NoSquare {
				ids[placementWeight(half(h), pt, sq)] = pt.String() + name + "@" + sq.String()
			}
		}
	}
	ids[noWeight] = "noWeight"
	return ids
}

func materialValues(material [chess.NumPieceTypes]weight) [chess.NumPieceTypes]int {
	var values [chess.NumPieceTypes]int
	for pt, w := range material {
		values[pt] = weights[w]
	}
	return values
}

const (
	NumTuned = int(noWeight)
	NumNamed = int(numNamed)
)

func WeightIdentifier(k int) string {
	return weightIdentifiers[k]
}

func PlacementWeights(pt chess.PieceType, sq chess.Square) (int, int) {
	return int(placementWeight(middlegame, pt, sq)), int(placementWeight(endgame, pt, sq))
}
