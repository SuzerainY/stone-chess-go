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
	moves, checks, safeChecks int
}

func countMoves(p *board.Position, safe *[]chess.Move) moveCounts {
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
		if !mayCheck(&q, &checks, m) {
			continue
		}
		check, safeCheck := checkOf(&q, m)
		n.checks += indicator(check)
		if safeCheck {
			n.safeChecks++
			*safe = append(*safe, m)
		}
	}
	return n
}

func mayCheck(p *board.Position, checks *board.Checks, m chess.Move) bool {
	return checksOnlyMade[m.Kind()] || p.GivesCheck(m, checks)
}

func checkOf(p *board.Position, m chess.Move) (bool, bool) {
	u := p.Make(m)
	them := p.Side()
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	check := p.InCheck()
	safe := check && p.AttackersTo(m.To(), occupied)&p.Occupancy(them) == 0
	p.Unmake(m, u)
	return check, safe
}

func fewMoves(f *features, e *evidence) bool {
	e.open(f.side)
	return e.close(e.atMost(legalMoves, f.moves.moves, mostMovesForFew))
}

func safeChecks(f *features, e *evidence) bool {
	e.open(f.side)
	e.list(f.safe)
	return e.close(e.atLeast(safeChecksMeasure, f.moves.safeChecks, safeChecksWanted))
}
