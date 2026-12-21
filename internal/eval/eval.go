package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func Evaluate(p *board.Position) int {
	pieces := tables.sum(p, chess.WhitePawn, chess.WhiteKing)
	ph := gamePhase(pieces)
	white := scaleDrawish(p, whiteScore(p, pieces, ph))
	return white*whiteSign[p.Side()] + tempo(ph)
}

func whiteScore(p *board.Position, pieces sums, ph int) int {
	pairMG, pairEG := bishopPairs(p)
	passMG, passEG := passedPawns(p)
	mobileMG, mobileEG := activity(p)
	weakMG, weakEG := pawnStructure(p)
	mg, eg := pieces.mg+pairMG+passMG+mobileMG+weakMG, pieces.eg+pairEG+passEG+mobileEG+weakEG
	if attacker, ok := mopUpAttacker(p); ok {
		return taper(mg, eg, ph) + whiteSign[attacker]*mopUp(p, attacker)
	}
	kingMG, kingEG := tables.kings(p)
	return taper(mg+kingMG, eg+kingEG, ph)
}

func tempo(ph int) int {
	return weights[tempoMG] * ph / MaxPhase
}
