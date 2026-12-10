package gamereview

import (
	"strconv"
	"time"
)

const (
	checkTermination     = "termination"
	checkDepthCollapse   = "depth_collapse"
	checkDrawFromWinning = "draw_from_winning"
	collapseDepth        = 4
	collapseClock        = 10 * time.Second
	winningDrawCP        = 150
	winningDrawMoves     = 3
	drawWindowMoves      = 10
)

var abnormalEnds = map[string]bool{
	endTimeout: true, endAbandoned: true, endInfraction: true,
	endUnterminated: true, endUnfinished: true, endOther: true,
}

type flag struct {
	game      string
	ply       int
	check     string
	value     string
	threshold string
}

type check func(r *review) []flag

var scanChecks = []check{terminationCheck, depthCollapseCheck, drawFromWinningCheck}

func reviewFlags(reviews []review, checks []check) []flag {
	var flags []flag
	for i := range reviews {
		for _, c := range checks {
			flags = append(flags, c(&reviews[i])...)
		}
	}
	return flags
}

func terminationCheck(r *review) []flag {
	if !abnormalEnds[r.end] || r.result() == resultWin {
		return nil
	}
	return []flag{{game: r.id, ply: len(r.moves), check: checkTermination, value: r.end}}
}

func depthCollapseCheck(r *review) []flag {
	var flags []flag
	for m := range r.stoneMoves() {
		if collapsed(m) {
			flags = append(flags, flag{
				game: r.id, ply: m.number, check: checkDepthCollapse,
				value: strconv.Itoa(m.eval.depth), threshold: strconv.Itoa(collapseDepth),
			})
		}
	}
	return flags
}

func collapsed(m *move) bool {
	return depthMeasured(m) && m.eval.depth <= collapseDepth && m.clockBefore > collapseClock
}

func depthMeasured(m *move) bool {
	return m.evaluated && m.legal > 1 && !m.eval.score.isMate
}

func drawFromWinningCheck(r *review) []flag {
	if r.rules&drawRules == 0 {
		return nil
	}
	plies := winningPlies(r, drawWindowStart(r))
	if len(plies) < winningDrawMoves {
		return nil
	}
	return []flag{{
		game: r.id, ply: plies[0], check: checkDrawFromWinning,
		value: strconv.Itoa(len(plies)), threshold: strconv.Itoa(winningDrawMoves),
	}}
}

func drawWindowStart(r *review) int {
	afterIrreversible := len(r.moves) - r.state.halfmove + 1
	return min(afterIrreversible, r.nthLastStonePly(drawWindowMoves))
}

func winningPlies(r *review, start int) []int {
	var plies []int
	for m := range r.stoneMoves() {
		if m.number >= start && winning(m) {
			plies = append(plies, m.number)
		}
	}
	return plies
}

func winning(m *move) bool {
	return m.evaluated && m.eval.score.cp >= winningDrawCP
}
