package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const MaxMoves = 512

type MoveList struct {
	moves [MaxMoves]chess.Move
	count uint16
}

func (l *MoveList) add(m chess.Move) {
	l.moves[l.count%MaxMoves] = m
	l.count++
}

func (l *MoveList) Len() int {
	return int(l.count)
}

func (l *MoveList) Moves() []chess.Move {
	return l.moves[:l.count]
}
