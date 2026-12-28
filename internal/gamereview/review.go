package gamereview

import (
	"fmt"
	"iter"
	"slices"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

type review struct {
	id           string
	start        time.Time
	tags         map[string]string
	timeControl  timeControl
	outcome      outcome
	state        finalState
	rules        ruleSet
	end          string
	ratingAfter  string
	oracle       []oracleEval
	lossRechecks map[int]lossRecheck
	mateRechecks map[int]oracleLine
	bookPlies    int
	replay
}

func newReview(s *source) (review, error) {
	r, err := reviewGame(&s.game)
	if err != nil && s.label != gameTagPrefix+s.game.Tags[gameIDTag] {
		return review{}, fmt.Errorf("%s: %w", s.label, err)
	}
	return r, err
}

func reviewGame(g *notation.Game) (review, error) {
	if err := checkTags(g.Tags); err != nil {
		return review{}, err
	}
	id := g.Tags[gameIDTag]
	r, err := reviewTagged(g)
	if err != nil {
		return review{}, fmt.Errorf("game %s: %w", id, err)
	}
	return r, nil
}

func reviewTagged(g *notation.Game) (review, error) {
	start, err := parseStart(g.Tags)
	if err != nil {
		return review{}, err
	}
	tc, err := parseTimeControl(g.Tags[timeControlTag])
	if err != nil {
		return review{}, err
	}
	o, err := parseOutcome(g.Tags[resultTag])
	if err != nil {
		return review{}, err
	}
	played, err := replayGame(g, tc)
	if err != nil {
		return review{}, err
	}
	state, err := finalStateOf(&played)
	if err != nil {
		return review{}, err
	}
	rules := endRules(&state, o)
	return review{
		id:          g.Tags[gameIDTag],
		start:       start,
		tags:        g.Tags,
		timeControl: tc,
		outcome:     o,
		state:       state,
		rules:       rules,
		end:         gameEnd(rules, o, g.Tags[terminationTag]),
		replay:      played,
	}, nil
}

func (r *review) known() bool {
	return r.stone != unknownColour
}

func (r *review) result() string {
	return stoneResults[r.outcome][r.stone]
}

func (r *review) stoneMoves() iter.Seq[*move] {
	return func(yield func(*move) bool) {
		for i := range r.moves {
			if r.moves[i].colour == r.stone && !yield(&r.moves[i]) {
				return
			}
		}
	}
}

func (r *review) stoneMoveCount() int {
	n := 0
	for range r.stoneMoves() {
		n++
	}
	return n
}

func (r *review) nthLastStonePly(n int) int {
	for i := range slices.Backward(r.moves) {
		if r.moves[i].colour == r.stone {
			n--
		}
		if n == 0 {
			return r.moves[i].number
		}
	}
	return 0
}

func (r *review) lastStoneEval() (stoneEval, bool) {
	for i := range slices.Backward(r.moves) {
		if m := &r.moves[i]; m.evaluated {
			return m.eval, true
		}
	}
	return stoneEval{}, false
}

var opponents = [chess.NumColors + 1]chess.Color{
	chess.White: chess.Black, chess.Black: chess.White, unknownColour: unknownColour,
}

func (r *review) opponent() chess.Color {
	return opponents[r.stone]
}
