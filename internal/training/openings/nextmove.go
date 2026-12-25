package openings

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

func (a *analyst) nextMove(
	p *board.Position, r *Recipe, opening *firstPlies, played []chess.Move, source *chess.SplitMix,
) (chess.Move, bool) {
	if len(played) < weightedPlies {
		choices := opening.choices(played)
		return choices.draw(source), true
	}
	if r.CandidateNodes > 0 {
		return a.sampledMove(p, r.Margin, r.CandidateNodes, source)
	}
	return a.enumeratedMove(p, r.Margin, source)
}

func (a *analyst) enumeratedMove(p *board.Position, margin int, source *chess.SplitMix) (chess.Move, bool) {
	sound := a.soundMoves(p, margin)
	if len(sound) == 0 {
		return 0, false
	}
	return drawFrom(source, sound), true
}

func (a *analyst) sampledMove(
	p *board.Position, margin int, nodes uint64, source *chess.SplitMix,
) (chess.Move, bool) {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	if legal.Len() == 0 {
		return 0, false
	}
	best := a.search(p, nodes).Best
	bar := a.scoreAfter(p, best, nodes) - margin
	return drawUntil(source, legal.Moves(), func(m chess.Move) bool {
		return m == best || a.scoreAfter(p, m, nodes) >= bar
	}), true
}
