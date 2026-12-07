package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

const maxMoves = 512

type MoveList struct {
	moves [maxMoves]chess.Move
	count uint16
}

func (l *MoveList) add(m chess.Move) {
	l.moves[l.count%maxMoves] = m
	l.count++
}

func (l *MoveList) Len() int {
	return int(l.count)
}

func (l *MoveList) Moves() []chess.Move {
	return l.moves[:l.count]
}
