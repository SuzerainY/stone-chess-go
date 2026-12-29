package search

import (
	"slices"
	"sync/atomic"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
)

const (
	pollMask              = 1024 - 1
	firstPolledPly        = 2
	deepestForwardPruning = max(reverseFutilityMaxDepth, lateMoveMaxDepth, losingCaptureMaxDepth)
)

type Info struct {
	Depth int
	Score int
	Nodes uint64
	PV    []chess.Move
}

type Result struct {
	Best        chess.Move
	Score       int
	Depth       int
	Nodes       uint64
	Interrupted bool
}

type Searcher struct {
	report         func(Info)
	pause          pauser
	now            func() time.Time
	stop           atomic.Bool
	limits         Limits
	budget         budget
	rootMoves      board.MoveList
	nodes          uint64
	polling        bool
	aborted        bool
	generated      board.MoveList
	frames         frameStack
	pv             pvTable
	previous       previousPV
	walked         walkedPV
	undo           [MaxPly]board.Undo
	history        historyTable
	cutoffs        Cutoffs
	researches     Researches
	reduced        Reductions
	prunings       Prunings
	extended       uint64
	extensionLimit int
	widenings      Widenings
	reductions     *reductionTable
	futility       *futilityMargins
	lateMoves      *lateMoveCounts
	losingCaptures *exchangeFloors
	windows        *windowRules
	tt             table
	stack          *nnue.Stack
}

func NewSearcher(report func(Info), now func() time.Time, hashMB int) *Searcher {
	s := &Searcher{
		report: report, now: now, reductions: &lateMoveReductions,
		futility: &reverseFutilityMargins, lateMoves: &lateMovesByDepth, losingCaptures: &losingCaptureFloors,
		windows: &aspirationWindows, tt: newTable(hashMB), pause: newPauser(),
		stack: nnue.NewStack(nnue.Embedded(), MaxPly),
	}
	s.markAncestors()
	return s
}

func (s *Searcher) ResizeHash(mb int) {
	s.tt = newTable(mb)
}

func (s *Searcher) NewGame() {
	s.tt.clear()
	s.history = historyTable{}
}

func (s *Searcher) ClearStop() {
	s.stop.Store(false)
}

func (s *Searcher) Stop() {
	s.stop.Store(true)
}

func (s *Searcher) Search(p *board.Position, limits *Limits) Result {
	s.limits, s.nodes, s.aborted, s.previous.length = *limits, 0, false, 0
	s.cutoffs, s.researches, s.reduced, s.prunings = Cutoffs{}, Researches{}, Reductions{}, Prunings{}
	s.widenings, s.extended = Widenings{}, 0
	s.clearKillers()
	s.budget = s.limits.Time.budget(eval.Phase(p))
	s.tt.advance()
	s.stack.Reset(p)
	p.GenerateLegal(&s.rootMoves)
	var result Result
	for depth := 1; depth <= min(s.limits.Depth, MaxPly); depth++ {
		s.polling = depth >= firstPolledPly
		score := s.searchDepth(p, depth, result.Score)
		if s.aborted {
			break
		}
		result = s.complete(p, depth, score)
		if s.settled(p, depth, score) || s.overdue(s.budget.soft/2) || s.nodes >= s.limits.softNodes() {
			break
		}
	}
	result.Nodes, result.Interrupted = s.nodes, s.aborted
	return result
}

func (s *Searcher) root(p *board.Position, moves []chess.Move, depth, alpha, beta int) int {
	s.nodes++
	s.pv.clear(0)
	if s.aborting() {
		return Draw
	}
	s.assess(p, 0)
	s.extensionLimit = extensionPliesPerIteration * depth
	order, pv := s.orderMoves(p, moves, 0, true, s.tt.probe(p.Key()).move())
	if order.count == 0 {
		return noMoveScore(p, 0)
	}
	best, bestMove := s.searchInOrder(p, order, pv, depth, 0, alpha, beta)
	s.remember(p, bestMove, best, depth, 0, alpha, beta)
	return best
}

func (s *Searcher) complete(p *board.Position, depth, score int) Result {
	line := s.pv.line()
	s.previous.keep(line)
	s.report(Info{Depth: depth, Score: score, Nodes: s.nodes, PV: s.shownLine(p, line, depth, score)})
	var best chess.Move
	if len(line) > 0 {
		best = line[0]
	}
	return Result{Best: best, Score: score, Depth: depth}
}

func (s *Searcher) aborting() bool {
	if s.polling && (s.nodes >= s.limits.Nodes || s.nodes&pollMask == 0 && s.interrupted()) {
		s.aborted = true
	}
	return s.aborted
}

func (s *Searcher) interrupted() bool {
	s.pause.poll()
	return s.stop.Load() || s.overdue(s.budget.hard)
}

func (s *Searcher) overdue(limit time.Duration) bool {
	return s.budget.timed && s.now().Sub(s.limits.Time.Start) >= limit
}

func (s *Searcher) settled(p *board.Position, depth, score int) bool {
	return s.budget.timed && (s.rootMoves.Len() <= 1 || noShorterMateHides(score, depth) && s.provenMate(p, score))
}

func noShorterMateHides(score, depth int) bool {
	moves := (Mate - score + 1) / 2
	return moves == 1 || depth >= mateExactDepth(moves)
}

func mateExactDepth(moves int) int {
	return 2*moves + deepestForwardPruning + 1
}

func (s *Searcher) provenMate(p *board.Position, score int) bool {
	line := s.pv.line()
	return score >= MateBound && len(line) == Mate-score && s.endsInMate(p, line)
}

func (s *Searcher) endsInMate(p *board.Position, line []chess.Move) bool {
	for i, m := range line {
		s.undo[i] = p.Make(m)
	}
	p.GenerateLegal(&s.generated)
	mated := s.generated.Len() == 0 && p.InCheck()
	for i, m := range slices.Backward(line) {
		p.Unmake(m, s.undo[i])
	}
	return mated
}
