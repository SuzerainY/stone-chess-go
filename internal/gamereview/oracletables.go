package gamereview

import (
	"slices"
	"strconv"
)

const move12 = 12

var oracleGamesHeader = []string{"oracle_cp_move12", "conversion_ply", "save_ply"}

var oracleMovesHeader = []string{
	"oracle_cp_before", "oracle_mate_before", "oracle_depth", "oracle_best", "oracle_pv", "oracle_cp_after",
	"oracle_mate_after", "cp_loss", "winpct_before", "winpct_after", "winpct_loss",
}

var batchLayout = layout{
	games: append(slices.Clone(scanLayout.games),
		gameColumns{oracleGamesHeader, oracleGameRow}, gameColumns{[]string{"low_clock_ply"}, firstLowClockCell}),
	moves: append(slices.Clone(scanLayout.moves),
		moveColumns{oracleMovesHeader, oracleMoveRow}, moveColumns{[]string{"low_clock"}, lowClockCell}),
	checks:  append(slices.Clone(scanLayout.checks), batchChecks...),
	summary: append(slices.Clone(scanLayout.summary), lowClockSummary),
}

func oracleGameRow(r *review) []string {
	return []string{move12Cell(r), runCell(conversionRun(r)), runCell(saveRun(r))}
}

func move12Cell(r *review) string {
	m, ok := firstStoneMove(r, func(m *move) bool { return m.fullmove == move12 })
	if !ok {
		return ""
	}
	return strconv.Itoa(r.swingOf(m).after.cp)
}

func runCell(found run, ok bool) string {
	if !ok {
		return ""
	}
	return strconv.Itoa(found.first)
}

func oracleMoveRow(r *review, m *move) []string {
	s := r.swingOf(m)
	before := &r.oracle[m.number-1]
	cpBefore, mateBefore := scoreCells(s.before)
	cpAfter, mateAfter := scoreCells(s.after)
	return []string{
		cpBefore, mateBefore, strconv.Itoa(before.depth), before.best, before.pv, cpAfter, mateAfter,
		strconv.Itoa(s.cpLoss()), fixed(winPercent(s.before.cp), winPlaces), fixed(winPercent(s.after.cp), winPlaces),
		fixed(s.winLoss(), winPlaces),
	}
}
