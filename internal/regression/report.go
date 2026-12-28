package regression

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const reportHeader = "id\ttag\tkind\tmoves\tplayed\tresult\tdepth\n"

var resultWords = map[bool]string{true: "solved", false: "failed"}

func WriteReport(w io.Writer, results []Result) error {
	var b strings.Builder
	b.WriteString(reportHeader)
	for _, r := range results {
		b.WriteString(row(r))
	}
	b.WriteString(summary(results) + "\n")
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func row(r Result) string {
	e := r.entry
	cells := []string{
		e.id, e.tag.String(), e.kind.String(), sanList(&e.position, e.moves), notation.SAN(&e.position, r.played),
		resultWords[r.solved()], strconv.Itoa(r.depth),
	}
	return strings.Join(cells, "\t") + "\n"
}

func sanList(p *board.Position, moves []chess.Move) string {
	sans := make([]string, len(moves))
	for i, m := range moves {
		sans[i] = notation.SAN(p, m)
	}
	return strings.Join(sans, " ")
}

func summary(results []Result) string {
	var solved, total [tags]int
	all := 0
	for _, r := range results {
		total[r.entry.tag]++
		if r.solved() {
			solved[r.entry.tag]++
			all++
		}
	}
	var groups []string
	for t := range tags {
		if total[t] > 0 {
			groups = append(groups, fmt.Sprintf("%s %d/%d", t, solved[t], total[t]))
		}
	}
	return fmt.Sprintf("Suite: %d/%d (%s)%s", all, len(results), strings.Join(groups, ", "), depthSummary(results))
}

func depthSummary(results []Result) string {
	if len(results) == 0 {
		return ""
	}
	depths := make([]int, len(results))
	for i, r := range results {
		depths[i] = r.depth
	}
	slices.Sort(depths)
	return fmt.Sprintf(", depth %d-%d, median %d", depths[0], depths[len(depths)-1], depths[(len(depths)-1)/2])
}
