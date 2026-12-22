package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func Evaluate(p *board.Position) int {
	var pawns pawnEntry
	pawns.fill(p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn))
	return evaluate(p, &pawns)
}

func evaluate(p *board.Position, pawns *pawnEntry) int {
	pieces := tables.sum(p, chess.WhiteKnight, chess.WhiteKing).plus(pawns.score)
	ph := gamePhase(pieces)
	white := scaleDrawish(p, whiteScore(p, pawns, pieces, ph))
	return white*whiteSign[p.Side()] + tempo(ph)
}

func whiteScore(p *board.Position, pawns *pawnEntry, pieces sums, ph int) int {
	pairMG, pairEG := bishopPairs(p)
	passMG, passEG := passedPawns(p, &pawns.passed)
	mobileMG, mobileEG := activity(p)
	fileMG, fileEG := rookFiles(p).unpack()
	mg, eg := pieces.mg+pairMG+passMG+mobileMG+fileMG, pieces.eg+pairEG+passEG+mobileEG+fileEG
	if attacker, ok := mopUpAttacker(p); ok {
		return taper(mg, eg, ph) + whiteSign[attacker]*mopUp(p, attacker)
	}
	kingMG, kingEG := tables.kings(p)
	return taper(mg+kingMG, eg+kingEG, ph)
}

func tempo(ph int) int {
	return weights[tempoMG] * ph / MaxPhase
}
