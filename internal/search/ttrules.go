package search

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

const untrustedHalfmove = 90

func toTable(score, ply int) int {
	return score + mateShift(score, ply)
}

func fromTable(stored, ply int) int {
	return stored - mateShift(stored, ply)
}

func mateShift(score, ply int) int {
	if score >= MateBound {
		return ply
	}
	if score <= -MateBound {
		return -ply
	}
	return 0
}

func matePlies(stored int) int {
	if _, mate := MateIn(stored); !mate {
		return 0
	}
	return Mate - max(stored, -stored)
}

func tableCutoff(p *board.Position, r record, depth, ply, alpha, beta int) (int, bool) {
	if r.depth() < depth || !trustsTable(p.Halfmove(), r.score()) {
		return 0, false
	}
	score := fromTable(r.score(), ply)
	return score, boundCuts(r.bound(), score, alpha, beta) && !p.Repeated()
}

func trustsTable(halfmove, stored int) bool {
	return halfmove < untrustedHalfmove && matePlies(stored) <= board.FiftyMovePlies-halfmove
}

func boundCuts(b bound, score, alpha, beta int) bool {
	return b == exactBound || b&lowerBound != 0 && score >= beta || b&upperBound != 0 && score <= alpha
}

func boundOf(best, alpha, beta int) bound {
	if best <= alpha {
		return upperBound
	}
	if best >= beta {
		return lowerBound
	}
	return exactBound
}
