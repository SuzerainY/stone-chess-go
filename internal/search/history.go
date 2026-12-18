package search

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	numKillers      = 2
	butterflySize   = chess.NumSquares * chess.NumSquares
	historyScale    = 32
	historyDivisor  = 512
	historyLimit    = historyScale * historyDivisor
	historyTerms    = 1 + contPlies
	quietScoreLimit = historyTerms * historyLimit
	maxHistoryDelta = 400
	secondKillerKey = quietScoreLimit + 1
	firstKillerKey  = quietScoreLimit + 2
)

type (
	killerPair   [numKillers]chess.Move
	historyTable [chess.NumColors][butterflySize]int32
)

type quietScorer struct {
	history *[butterflySize]int32
	before  [contPlies]*contRow
	pieces  *board.Position
	killers killerPair
}

func (s *Searcher) quietScorerAt(p *board.Position, ply int) quietScorer {
	return quietScorer{
		history: &s.history[p.Side()], before: s.rowsBefore(ply), pieces: p, killers: s.frames[ply].killers,
	}
}

func butterfly(m chess.Move) int {
	return int(m.From())*chess.NumSquares + int(m.To())
}

func isQuiet(p *board.Position, m chess.Move) bool {
	return m.Kind() != chess.Promotion && !p.IsCapture(m)
}

func (q *quietScorer) score(m chess.Move) int {
	switch m {
	case q.killers[0]:
		return firstKillerKey
	case q.killers[1]:
		return secondKillerKey
	}
	piece, to := q.pieces.PieceOn(m.From()), m.To()
	return int(q.history[butterfly(m)]) + int(q.before[0][piece][to]) + int(q.before[1][piece][to])
}

func (k *killerPair) add(m chess.Move) {
	if k[0] != m {
		k[1], k[0] = k[0], m
	}
}

func historyDelta(depth int) int {
	return min(depth*depth, maxHistoryDelta)
}

func gravity(entry, delta int) int {
	return entry + historyScale*delta - entry*max(delta, -delta)/historyDivisor
}

func (h *historyTable) reward(side chess.Color, m chess.Move, delta int) {
	entry := &h[side][butterfly(m)]
	*entry = int32(gravity(int(*entry), delta))
}
