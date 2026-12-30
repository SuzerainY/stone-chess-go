package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	minorPairWin = 3000
	heavyWin     = 5000
	winPoint     = 20

	minorPairPoints  = 2 * 3
	heavyPoints      = 5
	piecePoints      = 9 + 2*5 + 2*3 + 2*3
	promotions       = 8
	mostMinorsPoints = 2*3 + 2*3 + promotions*3
	mostPoints       = piecePoints + promotions*9
	maxMopUp         = mopUpEdge*2*centreLow + mopUpCloseness*maxKingDistance + mopUpCorner*maxCornerDistance

	MinKnownWin = minorPairWin + winPoint*minorPairPoints
	MaxKnownWin = heavyWin + winPoint*mostPoints + maxMopUp
)

var (
	knownWinLevels = [2]int{minorPairWin, heavyWin}
	winPoints      = [chess.NumPieceTypes]int{
		chess.Pawn: 1, chess.Knight: 3, chess.Bishop: 3, chess.Rook: 5, chess.Queen: 9,
	}
)

func HasBareKing(p *board.Position) bool {
	white, black := p.Occupancy(chess.White), p.Occupancy(chess.Black)
	return white&(white-1) == 0 || black&(black-1) == 0
}

func KnownWin(p *board.Position) (int, bool) {
	attacker, ok := mopUpAttacker(p)
	if !ok {
		return 0, false
	}
	v := knownWinLevels[indicator(hasHeavyPiece(p, attacker))] + winPoint*points(p, attacker) + mopUp(p, attacker)
	return whiteSign[attacker] * whiteSign[p.Side()] * v, true
}

func hasHeavyPiece(p *board.Position, c chess.Color) bool {
	return p.Pieces(chess.NewPiece(c, chess.Rook))|p.Pieces(chess.NewPiece(c, chess.Queen)) != 0
}

func points(p *board.Position, c chess.Color) int {
	sum := 0
	for t := range chess.King {
		sum += winPoints[t] * p.Pieces(chess.NewPiece(c, t)).Count()
	}
	return sum
}
