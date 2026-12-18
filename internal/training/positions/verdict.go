package positions

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	OpeningPlies  = 16
	HalfmoveLimit = 70
)

type Verdict uint8

const (
	InCheck Verdict = iota
	Noisy
	StaleClock
	MateScore
	BareKing
	Passed
	NumVerdicts
)

var verdictTexts = [NumVerdicts]string{
	"in-check", "capture-or-promotion", "halfmove-clock", "mate-score", "bare-king", "passed",
}

func (v Verdict) String() string {
	return verdictTexts[v]
}

type played struct {
	position *board.Position
	move     chess.Move
	score    int
}

var refusals = [Passed]func(*played) bool{
	InCheck:    inCheck,
	Noisy:      noisy,
	StaleClock: staleClock,
	MateScore:  mateScore,
	BareKing:   bareKing,
}

func verdictOf(x *played) Verdict {
	for v, refuses := range refusals {
		if refuses(x) {
			return Verdict(v)
		}
	}
	return Passed
}

func inCheck(x *played) bool {
	return x.position.InCheck()
}

func noisy(x *played) bool {
	return x.position.IsCapture(x.move) || x.move.Kind() == chess.Promotion
}

func staleClock(x *played) bool {
	return x.position.Halfmove() >= HalfmoveLimit
}

func mateScore(x *played) bool {
	return x.score >= search.MateBound || x.score <= -search.MateBound
}

func bareKing(x *played) bool {
	p := x.position
	return min(p.Occupancy(chess.White).Count(), p.Occupancy(chess.Black).Count()) == 1
}
