package search

import "github.com/SuzerainY/stone-chess-go/internal/chess"

type pvTable struct {
	moves [MaxPly + 1][MaxPly + 1]chess.Move
	count [MaxPly + 1]int
}

func (t *pvTable) clear(ply int) {
	t.count[ply] = 0
}

func (t *pvTable) update(ply int, m chess.Move) {
	t.moves[ply][ply] = m
	child := t.moves[ply+1][ply+1 : ply+1+t.count[ply+1]]
	t.count[ply] = 1 + copy(t.moves[ply][ply+1:], child)
}

func (t *pvTable) line() []chess.Move {
	return t.moves[0][:t.count[0]]
}

type previousPV struct {
	moves  [MaxPly]chess.Move
	length int
}

func (v *previousPV) keep(line []chess.Move) {
	v.length = copy(v.moves[:], line)
}

func (v *previousPV) putFirst(moves []chess.Move, ply int) bool {
	if ply >= v.length {
		return false
	}
	for i, m := range moves {
		if m == v.moves[ply] {
			moves[0], moves[i] = moves[i], moves[0]
			return true
		}
	}
	return false
}
