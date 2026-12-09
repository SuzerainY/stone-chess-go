package gamereview

import (
	"strconv"
	"time"
)

const (
	gamesFile   = "games.tsv"
	movesFile   = "moves.tsv"
	flagsFile   = "flags.tsv"
	summaryFile = "summary.tsv"
	stoneMover  = "stone"
	otherMover  = "opponent"
	isoLayout   = "2006-01-02T15:04:05Z"
)

var gamesHeader = []string{
	"game", "utc_start", "stone_colour", "opponent", "opponent_rating", "stone_rating", "stone_rating_after",
	"rated", "time_control", "result", "end", "termination", "plies", "stone_moves", "last_stone_cp",
	"last_stone_mate", "eco", "opening", "opening6", "opening2",
}

var movesHeader = []string{
	"game", "ply", "fullmove", "colour", "mover", "fen", "uci", "san", "material", "phase", "legal_moves",
	"clock_ms", "clock_after_ms", "stone_cp", "stone_mate", "stone_depth", "stone_pv",
}

var flagsHeader = []string{"game", "ply", "check", "value", "threshold"}

type gameColumns struct {
	header []string
	cells  func(r *review) []string
}

type moveColumns struct {
	header []string
	cells  func(r *review, m *move) []string
}

type layout struct {
	games   []gameColumns
	moves   []moveColumns
	checks  []check
	summary []summaryPart
}

var scanLayout = layout{
	games:   []gameColumns{{gamesHeader, gameRow}},
	moves:   []moveColumns{{movesHeader, moveRow}},
	checks:  scanChecks,
	summary: summaryParts,
}

func gamesTable(reviews []review, columns []gameColumns) table {
	t := table{name: gamesFile}
	for _, c := range columns {
		t.header = append(t.header, c.header...)
	}
	for i := range reviews {
		var row []string
		for _, c := range columns {
			row = append(row, c.cells(&reviews[i])...)
		}
		t.add(row...)
	}
	return t
}

func gameRow(r *review) []string {
	lastCP, lastMate := lastEvalCells(r)
	return []string{
		r.id, r.start.UTC().Format(isoLayout), colourNames[r.stone], opponentKind(r),
		r.tags[eloTags[r.opponent()]], r.tags[eloTags[r.stone]], r.ratingAfter,
		ratedText(r.tags[eventTag]), r.timeControl.text, r.result(), r.end, r.tags[terminationTag],
		strconv.Itoa(len(r.moves)), strconv.Itoa(r.stoneMoveCount()), lastCP, lastMate,
		r.tags[ecoTag], r.tags[openingTag], openingKey(r, openingPlies), openingKey(r, rollupPlies),
	}
}

func lastEvalCells(r *review) (string, string) {
	last, ok := r.lastStoneEval()
	if !ok {
		return "", ""
	}
	return scoreCells(last.score)
}

func movesTable(reviews []review, columns []moveColumns) table {
	t := table{name: movesFile}
	for _, c := range columns {
		t.header = append(t.header, c.header...)
	}
	for i := range reviews {
		r := &reviews[i]
		for j := range r.moves {
			var row []string
			for _, c := range columns {
				row = append(row, c.cells(r, &r.moves[j])...)
			}
			t.add(row...)
		}
	}
	return t
}

func moveRow(r *review, m *move) []string {
	cp, mate, depth := evalCells(m)
	return []string{
		r.id, strconv.Itoa(m.number), strconv.Itoa(m.fullmove), colourNames[m.colour], moverName(r, m),
		m.fen, m.uci, m.san, signature(m.material, r.stone), strconv.Itoa(m.phase), strconv.Itoa(m.legal),
		millis(m.clockBefore), millis(m.clockAfter), cp, mate, depth, m.pv,
	}
}

func evalCells(m *move) (string, string, string) {
	if !m.evaluated {
		return "", "", ""
	}
	cp, mate := scoreCells(m.eval.score)
	return cp, mate, strconv.Itoa(m.eval.depth)
}

func scoreCells(s score) (string, string) {
	if !s.isMate {
		return strconv.Itoa(s.cp), ""
	}
	return strconv.Itoa(s.cp), strconv.Itoa(s.mate)
}

func moverName(r *review, m *move) string {
	switch {
	case !r.known():
		return ""
	case m.colour == r.stone:
		return stoneMover
	default:
		return otherMover
	}
}

func millis(d time.Duration) string {
	return strconv.FormatInt(d.Milliseconds(), 10)
}

func flagsTable(flags []flag) table {
	t := table{name: flagsFile, header: flagsHeader}
	for _, f := range flags {
		t.add(f.game, strconv.Itoa(f.ply), f.check, f.value, f.threshold)
	}
	return t
}

func opponentKind(r *review) string {
	if !r.known() {
		return ""
	}
	if r.tags[titleTags[r.opponent()]] == botTitle {
		return botOpponent
	}
	return humanOpponent
}
