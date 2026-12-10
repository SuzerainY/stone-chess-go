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

var recheckMovesHeader = []string{
	"recheck_best", "recheck_cp_best", "recheck_mate_best", "recheck_depth_best",
	"recheck_second", "recheck_cp_second", "recheck_mate_second", "recheck_depth_second",
	"recheck_cp_played", "recheck_mate_played", "recheck_depth_played", "recheck_capped", "recheck_winpct_loss",
	"mate_recheck_cp", "mate_recheck_mate", "mate_recheck_depth",
}

const recheckLineCells = 4

var batchLayout = layout{
	games: append(slices.Clone(scanLayout.games),
		gameColumns{oracleGamesHeader, oracleGameRow}, gameColumns{[]string{"low_clock_ply"}, firstLowClockCell}),
	moves: append(slices.Clone(scanLayout.moves),
		moveColumns{oracleMovesHeader, oracleMoveRow}, moveColumns{recheckMovesHeader, recheckMoveRow},
		moveColumns{[]string{"low_clock"}, lowClockCell}),
	checks:  append(slices.Clone(scanLayout.checks), batchChecks...),
	summary: append(slices.Clone(scanLayout.summary), lowClockSummary, recheckSummary),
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
		strconv.Itoa(s.cpLoss()), toTenths(winPercent(s.before.cp)).String(), toTenths(winPercent(s.after.cp)).String(),
		s.winLoss().String(),
	}
}

func recheckMoveRow(r *review, m *move) []string {
	rc, rechecked := r.lossRechecks[m.number]
	mate, mateRechecked := r.mateRechecks[m.number]
	cells := make([]string, 0, len(recheckMovesHeader))
	cells = append(cells, lineCells(multiPVLine(rc.lines, 0))...)
	cells = append(cells, lineCells(multiPVLine(rc.lines, 1))...)
	cells = append(cells, lineCells(rc.played, rechecked)[1:]...)
	cells = append(cells, cappedCell(&rc, rechecked), winLossCell(&rc, rechecked))
	return append(cells, lineCells(mate, mateRechecked)[1:]...)
}

func multiPVLine(lines []oracleLine, i int) (oracleLine, bool) {
	if i >= len(lines) {
		return oracleLine{}, false
	}
	return lines[i], true
}

func lineCells(l oracleLine, ok bool) []string {
	if !ok {
		return make([]string, recheckLineCells)
	}
	cp, mate := scoreCells(l.score)
	return []string{l.move, cp, mate, strconv.Itoa(l.depth)}
}

func cappedCell(rc *lossRecheck, ok bool) string {
	if !ok {
		return ""
	}
	return boolCells[rc.capped]
}

func winLossCell(rc *lossRecheck, ok bool) string {
	if !ok {
		return ""
	}
	return rc.winLoss.String()
}
