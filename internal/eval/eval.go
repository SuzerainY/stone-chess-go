package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const tempoMG = 10

func Evaluate(p *board.Position) int {
	pieces := tables.sum(p, chess.WhitePawn, chess.WhiteKing)
	ph := gamePhase(pieces)
	white := scaleDrawish(p, whiteScore(p, pieces, ph))
	return scaleFiftyMove(white*whiteSign[p.Side()]+tempo(ph), p.Halfmove())
}

func whiteScore(p *board.Position, pieces sums, ph int) int {
	pairMG, pairEG := bishopPairs(p)
	passMG, passEG := passedPawns(p)
	mg, eg := pieces.mg+pairMG+passMG, pieces.eg+pairEG+passEG
	if attacker, ok := mopUpAttacker(p); ok {
		return taper(mg, eg, ph) + whiteSign[attacker]*mopUp(p, attacker)
	}
	kings := tables.sum(p, chess.WhiteKing, chess.NoPiece)
	return taper(mg+kings.mg, eg+kings.eg, ph)
}

func tempo(ph int) int {
	return tempoMG * ph / MaxPhase
}
