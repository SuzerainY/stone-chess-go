package netdata

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	OpeningPlies  = 16
	HalfmoveLimit = 70
	ScoreLimit    = 1500
)

type Verdict uint8

const (
	Opening Verdict = iota
	InCheck
	Noisy
	StaleClock
	Repeated
	MateScore
	BeyondScoreLimit
	DeadRookPawn
	Cut
	Passed
	NumVerdicts
)

var verdictTexts = [NumVerdicts]string{
	"opening", "in-check", "capture-or-promotion", "halfmove-clock", "repeated", "mate-score",
	"beyond-score-limit", "dead-rook-pawn", "cut", "passed",
}

func (v Verdict) String() string {
	return verdictTexts[v]
}

type played struct {
	position *board.Position
	move     chess.Move
	score    int
	cut      bool
}

type rule struct {
	verdict Verdict
	refuses func(*played) bool
}

var rules = [...]rule{
	{InCheck, inCheck},
	{Noisy, noisy},
	{StaleClock, staleClock},
	{Repeated, repeated},
	{MateScore, mateScore},
	{BeyondScoreLimit, beyondScoreLimit},
	{DeadRookPawn, deadRookPawn},
	{Cut, cutByCap},
}

var positionRules = [...]rule{
	{InCheck, inCheck},
	{Noisy, noisy},
	{StaleClock, staleClock},
	{Repeated, repeated},
	{DeadRookPawn, deadRookPawn},
}

var labelRules = [...]rule{
	{MateScore, mateScore},
	{BeyondScoreLimit, beyondScoreLimit},
	{Cut, cutByCap},
}

func verdictOf(x *played) Verdict {
	return firstRefusal(rules[:], x)
}

func LabelVerdict(score int, cut bool) Verdict {
	return firstRefusal(labelRules[:], &played{score: score, cut: cut})
}

func PositionVerdict(p *board.Position, m chess.Move) Verdict {
	return firstRefusal(positionRules[:], &played{position: p, move: m})
}

func firstRefusal(rules []rule, x *played) Verdict {
	for _, r := range rules {
		if r.refuses(x) {
			return r.verdict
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

func repeated(x *played) bool {
	return x.position.Repeated()
}

func mateScore(x *played) bool {
	return x.score >= search.MateBound || x.score <= -search.MateBound
}

func beyondScoreLimit(x *played) bool {
	return x.score > ScoreLimit || x.score < -ScoreLimit
}

func deadRookPawn(x *played) bool {
	return deadRookPawnDraw(x.position)
}

func cutByCap(x *played) bool {
	return x.cut
}
