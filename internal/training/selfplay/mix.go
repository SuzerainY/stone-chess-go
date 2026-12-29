package selfplay

import "github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"

type origin uint8

const (
	standardOrigin origin = iota
	bookOrigin
	attackingOrigin
	lockedOrigin
	numOrigins
)

var (
	originTexts   = [numOrigins]string{"standard", "book", "attacking", "locked"}
	branchOrigins = [startkinds.NumKinds]origin{
		startkinds.Attacking: attackingOrigin, startkinds.Locked: lockedOrigin,
	}
	ordinaryOrigins = [2]origin{standardOrigin, bookOrigin}
	branchShares    = [startkinds.NumKinds]int{startkinds.Attacking: 10, startkinds.Locked: 5}
)

func (r *Recipe) originOf(g *Game) origin {
	_, _, fromBook := r.BookStart(g.Number)
	switch {
	case g.Kind != startkinds.Ordinary:
		return branchOrigins[g.Kind]
	case r.Attacking(g.Number):
		return attackingOrigin
	default:
		return ordinaryOrigins[indicator(fromBook)]
	}
}

func branchRate(kind startkinds.Kind, qualifying, games int) int {
	whole := ordinaryShare * qualifying
	return (RateScale*branchShares[kind]*games + whole/2) / whole
}
