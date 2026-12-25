package openings

import (
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	moveNodes   = 1_000
	draftHashMB = 1
	maxScore    = 100
)

type Verdict uint8

const (
	Accepted Verdict = iota
	GameOver
	InCheck
	Unbalanced
	CaptureNext
	Repeated
	numVerdicts
)

var verdictNames = [numVerdicts]string{
	"accepted", "game over", "in check", "unbalanced", "best move a capture", "position already in the book",
}

func (v Verdict) String() string {
	return verdictNames[v]
}

type analyst struct {
	searcher *search.Searcher
}

func newAnalyst(hashMB int) *analyst {
	return &analyst{searcher: search.NewSearcher(ignoreInfo, time.Now, hashMB)}
}

func ignoreInfo(search.Info) {}

func (a *analyst) search(p *board.Position, nodes uint64) search.Result {
	a.searcher.NewGame()
	return a.searcher.Search(p, &search.Limits{Depth: search.MaxPly, Nodes: nodes})
}

func (a *analyst) soundMoves(p *board.Position, margin int) []chess.Move {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	scores := make([]int, legal.Len())
	best := math.MinInt
	for i, m := range legal.Moves() {
		scores[i] = a.scoreAfter(p, m, moveNodes)
		best = max(best, scores[i])
	}
	sound := make([]chess.Move, 0, legal.Len())
	for i, m := range legal.Moves() {
		if scores[i] >= best-margin {
			sound = append(sound, m)
		}
	}
	return sound
}

func (a *analyst) scoreAfter(p *board.Position, m chess.Move, nodes uint64) int {
	undo := p.Make(m)
	score := -a.search(p, nodes).Score
	p.Unmake(m, undo)
	return score
}

func (a *analyst) scoreLine(moves []chess.Move, nodes uint64) int {
	p := finalPosition(moves)
	return -a.search(&p, nodes).Score
}

func (a *analyst) judge(p *board.Position, nodes uint64) (Verdict, int) {
	switch {
	case over(p):
		return GameOver, search.Draw
	case p.InCheck():
		return InCheck, search.Draw
	}
	r := a.search(p, nodes)
	switch {
	case r.Score < -maxScore || r.Score > maxScore:
		return Unbalanced, r.Score
	case p.IsCapture(r.Best):
		return CaptureNext, r.Score
	default:
		return Accepted, r.Score
	}
}

func over(p *board.Position) bool {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	return legal.Len() == 0 || p.IsDraw(0)
}

func shareOut(workers, jobs, hashMB int, do func(a *analyst, job int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			a := newAnalyst(hashMB)
			for job := int(next.Add(1)) - 1; job < jobs; job = int(next.Add(1)) - 1 {
				do(a, job)
			}
		})
	}
	wg.Wait()
}
