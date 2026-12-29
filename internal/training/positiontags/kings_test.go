package positiontags

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/startkinds"
)

func TestEveryThinShieldPositionOfTheWalkIsAThinShieldStart(t *testing.T) {
	var tagger Tagger
	walk(walkPositions, func(p *board.Position) {
		if tagger.Of(p).Has(ThinShield) && !startkinds.ThinShield(p) {
			t.Errorf("%q: thin-shield, but not startkinds.ThinShield", p.FEN())
		}
	})
}
