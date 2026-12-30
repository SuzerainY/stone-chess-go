package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const attacksRole = "attacks"

const (
	phaseMeasure measure = iota
	phaseInFull
	menMeasure
	pointsMeasure
	pointsInFull
	queensMeasure
	piecePoints
	pawnsOfTheSideAhead
	rooksMeasure
	minorsMeasure
	knightsMeasure
	bishopsMeasure
	pawnsMeasure
	filesWithABlockedPair
	centralFilesWithABlockedPair
	centralFilesWithPawns
	emptyFiles
	centralPawns
	dPawns
	pawnsOnCAndE
	adjacentPawns
	adjacentPawnsLevelOrBehind
	stopAttackers
	enemyPawnsOnTheFile
	pawnsOnTheFile
	pawnsOnAdjacentFiles
	advancedCenterPawns
	opponentAdvancedCenterPawns
	queensidePawns
	kingsidePawns
	enemyPawnsInFront
	ownRank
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
	blockedPairRole
	stopRole
	attackerRole
	neighborRole
	shieldRole
	openShieldRole
	checkedRole
	whiteQueensideRole
	blackQueensideRole
	whiteKingsideRole
	blackKingsideRole
	enemyQueenRole
	emptyCornerRole
	noOwnPawnRole
	noPawnRole
	whiteKnightRole
	whiteBishopRole
	whiteRookRole
	whiteQueenRole
	blackKnightRole
	blackBishopRole
	blackRookRole
	blackQueenRole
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
	notOnE1
	notOnE8
	onE1WithoutCornerRook
	onE8WithoutCornerRook
	onlyRooks
	onlyMinors
	onlyQueens
	onlyRooksAndMinors
	equalPawnFiles
	blackAhead
	neitherAhead
	whiteAhead
	numFacts
)

var (
	measureNames = [numMeasures]string{
		phaseMeasure:                 "phase",
		phaseInFull:                  "phase",
		menMeasure:                   "men, kings included",
		pointsMeasure:                "points",
		pointsInFull:                 "points",
		queensMeasure:                "queens",
		piecePoints:                  "knights, bishops and rooks, in points",
		pawnsOfTheSideAhead:          "pawns of the side ahead",
		rooksMeasure:                 "rooks",
		minorsMeasure:                "knights and bishops",
		knightsMeasure:               "knights",
		bishopsMeasure:               "bishops",
		pawnsMeasure:                 "pawns",
		filesWithABlockedPair:        "files c-f with a blocked pawn pair",
		centralFilesWithABlockedPair: "files d and e with a blocked pawn pair",
		centralFilesWithPawns:        "files d and e with a pawn",
		emptyFiles:                   "files with no pawn",
		centralPawns:                 "pawns on files d and e",
		dPawns:                       "own d-pawns",
		pawnsOnCAndE:                 "own pawns on files c and e",
		adjacentPawns:                "own pawns on the files beside it",
		adjacentPawnsLevelOrBehind:   "own pawns beside it that are level with it or behind it",
		stopAttackers:                "enemy pawns attacking the square in front of it",
		enemyPawnsOnTheFile:          "enemy pawns on its file",
		pawnsOnTheFile:               "own pawns on the file",
		pawnsOnAdjacentFiles:         "own pawns on the files beside it",
		advancedCenterPawns:          "own pawns on files c-f on their own 5th rank or beyond",
		opponentAdvancedCenterPawns:  "the other side's pawns on files c-f on their own 5th rank or beyond",
		queensidePawns:               "pawns on files a-d",
		kingsidePawns:                "pawns on files e-h",
		enemyPawnsInFront:            "enemy pawns ahead of it on its file or the files beside it",
		ownRank:                      "its own rank",
		pawnsOnTheSeventh:            "own pawns on their own 7th rank",
		cornerSideRooks:              "own rooks on its rank on the corner side",
		shieldPawns:                  "own pawns on the three files nearest the king, on its own 2nd and 3rd ranks",
		opponentQueens:               "the other side's queens",
		zoneAttackers:                "the other side's pieces attacking a square next to the king",
		pieceValue:                   "both sides' knights, bishops, rooks and queens, in points",
		defendingPawns:               "own pawns defending it",
		enemyPawnsAhead:              "enemy pawns ahead of it on the files beside it",
		legalMoves:                   "legal moves of the side to move",
		safeChecksMeasure:            "checks by the side to move landing on a square the other side does not attack",
	}
	measureScales = [numMeasures]string{
		phaseInFull:  "knights and bishops count 1, rooks 2, queens 4",
		pointsInFull: "pawns count 1, knights and bishops 3, rooks 5, queens 9",
	}
	roleNames = [numRoles]string{
		kingRole:           "king",
		rookRole:           "rook",
		knightRole:         "knight",
		bishopRole:         "bishop",
		pawnRole:           "pawn",
		blockedPairRole:    "blocked pawn pair",
		stopRole:           "square in front",
		attackerRole:       "attacker",
		neighborRole:       "pawn beside it",
		shieldRole:         "shield pawn",
		openShieldRole:     "shield square with no own pawn",
		checkedRole:        "square checked for enemy pawns",
		whiteQueensideRole: "white pawn on files a-d",
		blackQueensideRole: "black pawn on files a-d",
		whiteKingsideRole:  "white pawn on files e-h",
		blackKingsideRole:  "black pawn on files e-h",
		enemyQueenRole:     "the other side's queen",
		emptyCornerRole:    "corner with no own rook",
		noOwnPawnRole:      "no own pawn on",
		noPawnRole:         "no pawn on",
		whiteKnightRole:    "white knight",
		whiteBishopRole:    "white bishop",
		whiteRookRole:      "white rook",
		whiteQueenRole:     "white queen",
		blackKnightRole:    "black knight",
		blackBishopRole:    "black bishop",
		blackRookRole:      "black rook",
		blackQueenRole:     "black queen",
	}
	factNames = [numFacts]string{
		hasBishopPair:           "has a light-squared and a dark-squared bishop",
		lacksBishopPair:         "the other side lacks one of the two",
		bishopsOnOppositeColors: "the two bishops are on opposite colors",
		onItsFirstRank:          "the king is on its first rank",
		onTheDOrEFile:           "the king is on the d- or e-file",
		onAWingSquare:           "the king is on files a-c or f-h, on its first two ranks",
		onOppositeWings:         "one king is on files a-c and the other on f-h",
		notOnE1:                 "the king is not on e1",
		notOnE8:                 "the king is not on e8",
		onE1WithoutCornerRook:   "the king is on e1, but no own rook is on a1 or h1",
		onE8WithoutCornerRook:   "the king is on e8, but no own rook is on a8 or h8",
		onlyRooks:               "its only pieces are rooks",
		onlyMinors:              "its only pieces are knights and bishops",
		onlyQueens:              "its only pieces are queens",
		onlyRooksAndMinors:      "its only pieces are at least one rook and at least one knight or bishop",
		equalPawnFiles:          "every file holds as many white pawns as black",
		blackAhead:              "black is ahead",
		neitherAhead:            "neither side is ahead",
		whiteAhead:              "white is ahead",
	}
	sideNames      = [chess.NumColors]string{chess.White: "white", chess.Black: "black"}
	otherSide      = map[string]string{"white": "black", "black": "white"}
	pairSides      = [...]string{whiteLessBlack: "white", blackLessWhite: "black"}
	pieceNames     = [chess.NumPieceTypes]string{"pawn", "knight", "bishop", "rook", "queen", "king"}
	promotionNames = [2][chess.NumPieceTypes]string{1: pieceNames}
	notHomeFacts   = [chess.NumColors]fact{chess.White: notOnE1, chess.Black: notOnE8}
	bareHomeFacts  = [chess.NumColors]fact{chess.White: onE1WithoutCornerRook, chess.Black: onE8WithoutCornerRook}
	aheadFacts     = [3]fact{blackAhead, neitherAhead, whiteAhead}
	halfRoles      = [numHalves][chess.NumColors]role{
		{chess.White: whiteQueensideRole, chess.Black: blackQueensideRole},
		{chess.White: whiteKingsideRole, chess.Black: blackKingsideRole},
	}
	pieceRoles = [chess.NumColors][chess.NumPieceTypes]role{
		chess.White: {
			chess.Knight: whiteKnightRole, chess.Bishop: whiteBishopRole,
			chess.Rook: whiteRookRole, chess.Queen: whiteQueenRole,
		},
		chess.Black: {
			chess.Knight: blackKnightRole, chess.Bishop: blackBishopRole,
			chess.Rook: blackRookRole, chess.Queen: blackQueenRole,
		},
	}
)
