package eval

import (
	"strconv"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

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
	isolatedOpposedMG
	isolatedUnopposedMG
	backwardOpposedMG
	backwardUnopposedMG
	doubledMG
	isolatedOpposedEG
	isolatedUnopposedEG
	backwardOpposedEG
	backwardUnopposedEG
	doubledEG
	rookOpenMG
	rookHalfOpenMG
	rookOpenEG
	rookHalfOpenEG
	numNamed
)

const (
	firstPlacement = numNamed
	firstMobility  = firstPlacement + weight(numPlacedHalves*chess.NumPieceTypes*chess.NumSquares)
	firstDanger    = firstMobility + weight(numPlacedHalves*numMobilityCounts)
	noWeight       = firstDanger + dangerEntries
	numWeights     = noWeight + 1
)

type namedWeights [numNamed]int

type placementTables [numPlacedHalves][chess.NumPieceTypes][chess.NumSquares]int

type mobilityTables [numPlacedHalves][chess.NumPieceTypes][queenReach + 1]int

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

	halfNames = [numPlacedHalves]string{middlegame: "MG", endgame: "EG"}

	weightIdentifiers = newWeightIdentifiers()
)

func placementWeight(h half, pt chess.PieceType, sq chess.Square) weight {
	return firstPlacement + weight((int(h)*chess.NumPieceTypes+int(pt))*chess.NumSquares+int(sq))
}

func newWeights(
	named *namedWeights, placement *placementTables, mobility *mobilityTables, danger *dangerTable,
) Weights {
	var w Weights
	copy(w[:], named[:])
	for units, v := range danger {
		w[dangerWeight(units)] = v
	}
	for h := range numPlacedHalves {
		for pt := range chess.NoPieceType {
			for i, v := range &placement[h][pt] {
				w[placementWeight(half(h), pt, chess.Square(i)^mirrorRanks)] = v
			}
			for count := range mobilityCounts[pt] {
				w[mobilityWeight(half(h), pt, count)] = mobility[h][pt][count]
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
		tempoMG: sideToMove, isolatedOpposedEG: endgame, isolatedUnopposedEG: endgame, backwardOpposedEG: endgame,
		backwardUnopposedEG: endgame, doubledEG: endgame, rookOpenEG: endgame, rookHalfOpenEG: endgame,
	}
	for pt := range chess.NoPieceType {
		for sq := range chess.NoSquare {
			h[placementWeight(endgame, pt, sq)] = endgame
		}
		for count := range mobilityCounts[pt] {
			h[mobilityWeight(endgame, pt, count)] = endgame
		}
	}
	return h
}

func newWeightIdentifiers() [numWeights]string {
	ids := [numWeights]string{
		"pawnValueMG", "knightValueMG", "bishopValueMG", "rookValueMG", "queenValueMG", "pawnValueEG",
		"knightValueEG", "bishopValueEG", "rookValueEG", "queenValueEG", "bishopPairMG", "bishopPairEG",
		"passerMG", "passerEGBase", "passerEG", "freePasserMG", "freePasserEG", "passerEnemyKingEG",
		"passerOwnKingEG", "tempoMG", "isolatedOpposedMG", "isolatedUnopposedMG", "backwardOpposedMG",
		"backwardUnopposedMG", "doubledMG", "isolatedOpposedEG", "isolatedUnopposedEG", "backwardOpposedEG",
		"backwardUnopposedEG", "doubledEG", "rookOpenMG", "rookHalfOpenMG", "rookOpenEG", "rookHalfOpenEG",
	}
	for h, name := range halfNames {
		for pt := range chess.NoPieceType {
			nameTables(&ids, half(h), pt, pt.String()+name)
		}
	}
	for units := range dangerEntries {
		ids[dangerWeight(units)] = "danger#" + strconv.Itoa(units)
	}
	ids[noWeight] = "noWeight"
	return ids
}

func nameTables(ids *[numWeights]string, h half, pt chess.PieceType, prefix string) {
	for sq := range chess.NoSquare {
		ids[placementWeight(h, pt, sq)] = prefix + "@" + sq.String()
	}
	for count := range mobilityCounts[pt] {
		ids[mobilityWeight(h, pt, count)] = prefix + "#" + strconv.Itoa(count)
	}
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

func PawnDefectWeights(d PawnDefect) (int, int) {
	return int(pawnDefectWeights[middlegame][d]), int(pawnDefectWeights[endgame][d])
}

func RookFileWeights(f RookFile) (int, int) {
	return int(rookFileWeights[middlegame][f]), int(rookFileWeights[endgame][f])
}

func PlacementWeights(pt chess.PieceType, sq chess.Square) (int, int) {
	return int(placementWeight(middlegame, pt, sq)), int(placementWeight(endgame, pt, sq))
}
