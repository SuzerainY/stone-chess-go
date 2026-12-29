package labelreplay

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const MateHorizon = 8

type side uint8

const (
	noMate side = iota
	moverMates
	moverMated
	numSides
)

type task struct {
	position board.Position
	label    selfplay.Label
	best     chess.Move
	gameMate side
	uniform  bool
	cut      bool
}

var mateByParity = [2]side{moverMated, moverMates}

func (pl *Plan) tasksOf(g *selfplay.Game, tasks []task) []task {
	prefix := g.Prefix()
	p := board.StartPosition()
	for ply, m := range g.Moves {
		if ply >= prefix {
			if uniform, cut := pl.draws(g, ply-prefix); uniform || cut {
				tasks = append(tasks, task{
					position: p, label: g.Labels[ply-prefix], best: m,
					gameMate: gameMateFrom(g.Ending, len(g.Moves)-ply), uniform: uniform, cut: cut,
				})
			}
		}
		p.Make(m)
	}
	return tasks
}

func gameMateFrom(e selfplay.Ending, pliesLeft int) side {
	if e != selfplay.Checkmate || pliesLeft > MateHorizon {
		return noMate
	}
	return mateByParity[pliesLeft%2]
}
