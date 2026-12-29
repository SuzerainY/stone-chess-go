package eval

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type weight uint16

type weightTable [numWeights]int

type half uint8

const (
	middlegame half = iota
	endgame
)

const numHalves = int(endgame) + 1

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
	numNamed
)

const (
	firstPlacement = numNamed
	firstMobility  = firstPlacement + weight(numHalves*chess.NumPieceTypes*chess.NumSquares)
	firstDanger    = firstMobility + weight(numHalves*numMobilityCounts)
	noWeight       = firstDanger + dangerEntries
	numWeights     = noWeight + 1
)

type namedWeights [numNamed]int

type placementTables [numHalves][chess.NumPieceTypes][chess.NumSquares]int

type mobilityTables [numHalves][chess.NumPieceTypes][queenReach + 1]int

var (
	materialMG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueMG, chess.Knight: knightValueMG, chess.Bishop: bishopValueMG,
		chess.Rook: rookValueMG, chess.Queen: queenValueMG, chess.King: noWeight,
	}
	materialEG = [chess.NumPieceTypes]weight{
		chess.Pawn: pawnValueEG, chess.Knight: knightValueEG, chess.Bishop: bishopValueEG,
		chess.Rook: rookValueEG, chess.Queen: queenValueEG, chess.King: noWeight,
	}
	endgameMaterial = materialValues(materialEG)
)

func placementWeight(h half, pt chess.PieceType, sq chess.Square) weight {
	return firstPlacement + weight((int(h)*chess.NumPieceTypes+int(pt))*chess.NumSquares+int(sq))
}

func newWeights(
	named *namedWeights, placement *placementTables, mobility *mobilityTables, danger *dangerTable,
) weightTable {
	var w weightTable
	copy(w[:], named[:])
	for units, v := range danger {
		w[dangerWeight(units)] = v
	}
	for h := range numHalves {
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

func materialValues(material [chess.NumPieceTypes]weight) [chess.NumPieceTypes]int {
	var values [chess.NumPieceTypes]int
	for pt, w := range material {
		values[pt] = weights[w]
	}
	return values
}
