package search

import "github.com/SuzerainY/stone-chess-go/v2/internal/board"

const (
	WindowSteps        = 3
	firstWindowedDepth = 5
	firstHalfWidth     = 30
	secondHalfWidth    = 120
	openHalfWidth      = 2 * Infinity
)

type windowRules struct {
	firstDepth int
	halfWidths [WindowSteps]int
}

var aspirationWindows = windowRules{
	firstDepth: firstWindowedDepth,
	halfWidths: [WindowSteps]int{firstHalfWidth, secondHalfWidth, openHalfWidth},
}

func (r *windowRules) narrows(depth, last int) bool {
	return depth >= r.firstDepth && !isMate(last)
}

type window struct {
	rules             *windowRules
	centre, low, high int
}

func (w *window) alpha() int {
	return max(w.centre-w.rules.halfWidths[w.low], -Infinity)
}

func (w *window) beta() int {
	return min(w.centre+w.rules.halfWidths[w.high], Infinity)
}

func (w *window) holds(score int) bool {
	return w.alpha() < score && score < w.beta()
}

func (w *window) widen(score int) {
	for score <= w.alpha() {
		w.low++
	}
	for score >= w.beta() {
		w.high++
	}
}

func (s *Searcher) searchDepth(p *board.Position, depth, last int) int {
	if !s.windows.narrows(depth, last) {
		return s.root(p, s.rootMoves.Moves(), depth, -Infinity, Infinity)
	}
	return s.searchWindows(p, depth, &window{rules: s.windows, centre: last})
}

func (s *Searcher) searchWindows(p *board.Position, depth int, w *window) int {
	for {
		score := s.root(p, s.rootMoves.Moves(), depth, w.alpha(), w.beta())
		if s.aborted {
			return score
		}
		if w.holds(score) {
			s.widenings[w.low][w.high]++
			return score
		}
		w.widen(score)
	}
}

type Widenings [WindowSteps][WindowSteps]uint64

func (w *Widenings) AtLeast(low, high int) uint64 {
	var depths uint64
	for _, row := range w[low:] {
		for _, n := range row[high:] {
			depths += n
		}
	}
	return depths
}

func (w *Widenings) Add(other *Widenings) {
	for low := range w {
		for high := range w[low] {
			w[low][high] += other[low][high]
		}
	}
}

func (s *Searcher) Widenings() Widenings {
	return s.widenings
}
