package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	phaseMeasure measure = iota
	menMeasure
	materialDifference
	queensMeasure
	pieceDifference
	pawnsOfTheSideAhead
	queenDifference
	rookDifference
	minorDifference
	knightDifference
	bishopDifference
	pawnDifference
	bishopsMeasure
	filesWithARam
	centralFilesWithARam
	centralFilesWithPawns
	emptyFiles
	centralPawns
	dPawns
	pawnsOnCAndE
	adjacentPawns
	adjacentPawnsNotAhead
	stopAttackers
	enemyPawnsOnTheFile
	pawnsOnTheFile
	pawnsOnAdjacentFiles
	advancedCenterPawns
	opponentAdvancedCenterPawns
	filesWithUnequalPawns
	pawnsMeasure
	queensideMajority
	opponentKingsideMajority
	enemyPawnsInFront
	pawnsOnTheSeventh
	cornerSideRooks
	shieldPawns
	opponentQueens
	zoneAttackers
	pieceValue
	defendingPawns
	enemyPawnsAhead
	legalMoves
	safeChecksMeasure
	numMeasures
)

const (
	kingRole role = iota
	rookRole
	knightRole
	bishopRole
	pawnRole
	ramRole
	stopRole
	attackerRole
	neighborRole
	zoneRole
	shieldRole
	checkedRole
	queensideRole
	kingsideRole
	numRoles
)

const (
	hasBishopPair fact = iota
	lacksBishopPair
	bishopsOnOppositeColors
	onItsFirstRank
	onTheDOrEFile
	onAWingSquare
	onOppositeWings
	notHomeBesideACornerRook
	onlyRooks
	onlyMinors
	onlyQueens
	onlyRooksAndMinors
	numFacts
)

var (
	measureNames = [numMeasures]string{
		phaseMeasure:                "phase",
		menMeasure:                  "men",
		materialDifference:          "material difference",
		queensMeasure:               "queens",
		pieceDifference:             "difference in knights, bishops and rooks, in points",
		pawnsOfTheSideAhead:         "pawns of the side ahead",
		queenDifference:             "queens, own less the other side's",
		rookDifference:              "rooks, own less the other side's",
		minorDifference:             "knights and bishops, own less the other side's",
		knightDifference:            "knights, own less the other side's",
		bishopDifference:            "bishops, own less the other side's",
		pawnDifference:              "pawns, own less the other side's",
		bishopsMeasure:              "bishops",
		filesWithARam:               "files c-f with a ram",
		centralFilesWithARam:        "files d and e with a ram",
		centralFilesWithPawns:       "files d and e with a pawn",
		emptyFiles:                  "files with no pawn",
		centralPawns:                "pawns on files d and e",
		dPawns:                      "own d-pawns",
		pawnsOnCAndE:                "own pawns on files c and e",
		adjacentPawns:               "own pawns on the files beside it",
		adjacentPawnsNotAhead:       "of those, pawns not ahead of it",
		stopAttackers:               "enemy pawns attacking the square in front of it",
		enemyPawnsOnTheFile:         "enemy pawns on its file",
		pawnsOnTheFile:              "own pawns on the file",
		pawnsOnAdjacentFiles:        "own pawns on the files beside it",
		advancedCenterPawns:         "own pawns on files c-f on the 5th rank or beyond",
		opponentAdvancedCenterPawns: "the other side's pawns on files c-f on its 5th rank or beyond",
		filesWithUnequalPawns:       "files with unequal numbers of white and black pawns",
		pawnsMeasure:                "pawns",
		queensideMajority:           "own pawns less the other side's, files a-d",
		opponentKingsideMajority:    "the other side's pawns less own, files e-h",
		enemyPawnsInFront:           "enemy pawns ahead of it on its file or the files beside it",
		pawnsOnTheSeventh:           "pawns on the 7th rank",
		cornerSideRooks:             "own rooks on its rank on the corner side",
		shieldPawns:                 "own pawns on the 2nd and 3rd ranks of the three nearest files",
		opponentQueens:              "the other side's queens",
		zoneAttackers:               "the other side's pieces attacking a square next to the king",
		pieceValue:                  "both sides' knights, bishops, rooks and queens, in points",
		defendingPawns:              "own pawns defending it",
		enemyPawnsAhead:             "enemy pawns ahead of it on the files beside it",
		legalMoves:                  "legal moves",
		safeChecksMeasure:           "checks landing on a square the other side does not attack",
	}
	roleNames = [numRoles]string{
		kingRole:      "king",
		rookRole:      "rook",
		knightRole:    "knight",
		bishopRole:    "bishop",
		pawnRole:      "pawn",
		ramRole:       "ram",
		stopRole:      "square in front",
		attackerRole:  "attacker",
		neighborRole:  "pawn beside it",
		zoneRole:      "square next to the king",
		shieldRole:    "shield pawn",
		checkedRole:   "square checked for enemy pawns",
		queensideRole: "pawn on files a-d",
		kingsideRole:  "pawn on files e-h",
	}
	factNames = [numFacts]string{
		hasBishopPair:            "has a light-squared and a dark-squared bishop",
		lacksBishopPair:          "the other side lacks one of the two",
		bishopsOnOppositeColors:  "the two bishops are on opposite colors",
		onItsFirstRank:           "the king is on its first rank",
		onTheDOrEFile:            "the king is on the d- or e-file",
		onAWingSquare:            "the king is on files a-c or f-h, on its first two ranks",
		onOppositeWings:          "one king is on files a-c and the other on f-h",
		notHomeBesideACornerRook: "the king is not on its start square with an own rook in a corner",
		onlyRooks:                "its only pieces are rooks",
		onlyMinors:               "its only pieces are knights and bishops",
		onlyQueens:               "its only pieces are queens",
		onlyRooksAndMinors:       "its only pieces are rooks, knights and bishops, with at least one of each",
	}
	sideNames = [chess.NumColors]string{chess.White: "white", chess.Black: "black"}
)
