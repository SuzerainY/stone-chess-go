package gamereview

import "strconv"

var matchGamesHeader = []string{"game", "white", "black", "result", "plies", "book_plies"}

var matchMovesHeader = []string{
	"game", "ply", "fullmove", "colour", "player", "fen", "uci", "san", "phase",
	"oracle_cp_before", "oracle_mate_before", "oracle_depth", "oracle_best", "oracle_pv",
	"oracle_cp_after", "oracle_mate_after", "cp_loss", "in_profile",
	"recheck_cp_best", "recheck_cp_played", "recheck_capped", "judged_cp_loss", "class",
}

func matchTables(reviews []review) []table {
	s := table{name: summaryFile, header: summaryHeader}
	profileSummary(&s, profiles(reviews))
	return []table{matchGamesTable(reviews), matchMovesTable(reviews), s}
}

func matchGamesTable(reviews []review) table {
	t := table{name: gamesFile, header: matchGamesHeader}
	for i := range reviews {
		r := &reviews[i]
		t.add(r.id, r.tags[whiteTag], r.tags[blackTag], r.tags[resultTag],
			strconv.Itoa(len(r.moves)), strconv.Itoa(r.bookPlies))
	}
	return t
}

func matchMovesTable(reviews []review) table {
	t := table{name: movesFile, header: matchMovesHeader}
	for i := range reviews {
		r := &reviews[i]
		moves := r.reviewedMoves()
		for j := range moves {
			t.add(matchMoveRow(r, &moves[j])...)
		}
	}
	return t
}

func matchMoveRow(r *review, m *move) []string {
	s := r.swingOf(m)
	before := &r.oracle[m.number-1]
	cpBefore, mateBefore := scoreCells(s.before)
	cpAfter, mateAfter := scoreCells(s.after)
	row := []string{
		r.id, strconv.Itoa(m.number), strconv.Itoa(m.fullmove), colourNames[m.colour], r.player(m.colour),
		m.fen, m.uci, m.san, strconv.Itoa(m.phase),
		cpBefore, mateBefore, strconv.Itoa(before.depth), before.best, before.pv,
		cpAfter, mateAfter, strconv.Itoa(s.cpLoss()), boolCells[inProfile(s)],
	}
	return append(row, judgedCells(r, m)...)
}

func judgedCells(r *review, m *move) []string {
	rc, rechecked := r.lossRechecks[m.number]
	recheck := []string{"", "", ""}
	if rechecked {
		recheck = []string{strconv.Itoa(rc.lines[0].score.cp), strconv.Itoa(rc.played.score.cp), boolCells[rc.capped]}
	}
	if !inProfile(r.swingOf(m)) {
		return append(recheck, "", "")
	}
	loss := judgedCPLoss(r, m)
	return append(recheck, strconv.Itoa(loss), errorClasses[errorRank(loss)].name)
}
