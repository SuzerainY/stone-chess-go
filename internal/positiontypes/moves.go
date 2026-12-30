package positiontypes

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	mostMovesForFew  = 12
	safeChecksWanted = 3
)

var (
	readsHiddenState = [chess.NumMoveKinds]bool{chess.EnPassant: true, chess.Castling: true}
	checksOnlyMade   = [chess.NumMoveKinds]bool{chess.Promotion: true}
)

type moveCounts struct {
	moves, safeChecks int
}

func countMoves(p *board.Position) moveCounts {
	var list board.MoveList
	p.GenerateLegal(&list)
	q := *p
	checks := q.Checks()
	var n moveCounts
	for _, m := range list.Moves() {
		if readsHiddenState[m.Kind()] {
			continue
		}
		n.moves++
		n.safeChecks += indicator(mayCheck(&q, &checks, m) && isSafeCheck(&q, m))
	}
	return n
}

func mayCheck(p *board.Position, checks *board.Checks, m chess.Move) bool {
	return checksOnlyMade[m.Kind()] || p.GivesCheck(m, checks)
}

func isSafeCheck(p *board.Position, m chess.Move) bool {
	u := p.Make(m)
	them := p.Side()
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	safe := p.InCheck() && p.AttackersTo(m.To(), occupied)&p.Occupancy(them) == 0
	p.Unmake(m, u)
	return safe
}

func fewMoves(f *features) bool {
	return f.moves.moves <= mostMovesForFew
}

func safeChecks(f *features) bool {
	return f.moves.safeChecks >= safeChecksWanted
}
