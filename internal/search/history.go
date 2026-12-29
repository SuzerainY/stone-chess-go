package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	numKillers      = 2
	butterflySize   = chess.NumSquares * chess.NumSquares
	historyScale    = 32
	historyDivisor  = 512
	historyLimit    = historyScale * historyDivisor
	historyTerms    = 1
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
	killers killerPair
}

func (s *Searcher) quietScorerAt(p *board.Position, ply int) quietScorer {
	return quietScorer{history: &s.history[p.Side()], killers: s.frameAt(ply).killers}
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
	return int(q.history[butterfly(m)])
}

func (k *killerPair) add(m chess.Move) {
	if k[0] != m {
		k[1], k[0] = k[0], m
	}
}

func historyDelta(depth int) int {
	return min(depth*depth, maxHistoryDelta)
}

func (h *historyTable) reward(side chess.Color, m chess.Move, delta int) {
	entry := &h[side][butterfly(m)]
	*entry += int32(historyScale*delta - int(*entry)*max(delta, -delta)/historyDivisor)
}
