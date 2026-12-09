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
)

var abnormalEnds = map[string]bool{
	endTimeout: true, endAbandoned: true, endInfraction: true,
	endUnterminated: true, endUnfinished: true, endOther: true,
}

var ruleDraws = map[string]bool{endThreefold: true, endFifty: true, endStalemate: true}

type flag struct {
	game      string
	ply       int
	check     string
	value     string
	threshold string
}

type check func(r *review) []flag

var scanChecks = []check{terminationCheck, depthCollapseCheck, drawFromWinningCheck}

func scanFlags(reviews []review) []flag {
	var flags []flag
	for i := range reviews {
		for _, c := range scanChecks {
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
	return m.evaluated && m.eval.depth <= collapseDepth && m.clockBefore > collapseClock &&
		m.legal > 1 && !m.eval.score.isMate
}

func drawFromWinningCheck(r *review) []flag {
	last, ok := r.lastStoneEval()
	if !ok || !ruleDraws[r.end] || last.score.cp < winningDrawCP {
		return nil
	}
	return []flag{{
		game: r.id, ply: len(r.moves), check: checkDrawFromWinning,
		value: strconv.Itoa(last.score.cp), threshold: strconv.Itoa(winningDrawCP),
	}}
}
