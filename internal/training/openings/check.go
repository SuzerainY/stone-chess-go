package openings

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	percent             = 100
	minMainFirstPercent = 60
	maxFirstMovePercent = 35
	minMainReplyPercent = 50
	shownReplies        = 20
)

var (
	errOtherPGN     = errors.New("the PGN is not the one these lines give")
	errOtherEPD     = errors.New("the EPD is not the one these lines give")
	errRejected     = errors.New("the final position is not acceptable")
	errLength       = errors.New("no line has this many plies")
	errFewMainFirst = fmt.Errorf("fewer than %d%% of the lines start with one of %q",
		minMainFirstPercent, mainFirstMoves)
	errCommonFirst  = fmt.Errorf("more than %d%% of the lines start with this move", maxFirstMovePercent)
	errFewMainReply = fmt.Errorf("fewer than %d%% of the lines go on with one of %q",
		minMainReplyPercent, mainReplies)

	mainFirstMoves = []string{"e2e4", "d2d4", "c2c4", "g1f3"}
	mainReplies    = []string{"e7e5", "c7c5", "e7e6", "c7c6", "d7d5", "g8f6"}
	scoreQuantiles = []int{0, 10, 25, 50, 75, 90, 100}
)

type count struct {
	name  string
	lines int
}

func Check(f Files, finalNodes uint64, workers int) (string, error) {
	moves, err := ParseBook(f.UCI)
	if err != nil {
		return "", fmt.Errorf("read the book: %w", err)
	}
	lines := make([]Line, len(moves))
	verdicts, scores := make([]Verdict, len(moves)), make([]int, len(moves))
	shareOut(workers, len(moves), draftHashMB, func(a *analyst, job int) {
		p := finalPosition(moves[job])
		lines[job] = newLine(moves[job])
		verdicts[job], scores[job] = a.judge(&p, finalNodes)
	})
	faults := errors.Join(textFaults(f, lines), lineFaults(moves, lines, verdicts), spreadFaults(lines))
	return statistics(moves, lines, scores, finalNodes), faults
}

func textFaults(f Files, lines []Line) error {
	var faults []error
	want := Format(lines)
	if f.PGN != want.PGN {
		faults = append(faults, errOtherPGN)
	}
	if f.EPD != want.EPD {
		faults = append(faults, errOtherEPD)
	}
	return errors.Join(faults...)
}

func lineFaults(moves [][]chess.Move, lines []Line, verdicts []Verdict) error {
	var faults []error
	ends := make(map[string]bool, len(lines))
	for i, l := range lines {
		if !slices.Contains(lineLengths, len(moves[i])) {
			faults = append(faults, fmt.Errorf("line %d, %d plies: %w", i+1, len(moves[i]), errLength))
		}
		verdict := verdicts[i]
		if ends[l.EPD] {
			verdict = Repeated
		}
		if verdict != Accepted {
			faults = append(faults, fmt.Errorf("line %d, %v: %w", i+1, verdict, errRejected))
		}
		ends[l.EPD] = true
	}
	return errors.Join(faults...)
}

func spreadFaults(lines []Line) error {
	var faults []error
	if main := linesPlaying(lines, 0, mainFirstMoves); main*percent < len(lines)*minMainFirstPercent {
		faults = append(faults, fmt.Errorf("%d of %d: %w", main, len(lines), errFewMainFirst))
	}
	for _, c := range countPlies(lines, 1) {
		if c.lines*percent > len(lines)*maxFirstMovePercent {
			faults = append(faults, fmt.Errorf("%s: %w", c.name, errCommonFirst))
		}
	}
	if main := linesPlaying(lines, 1, mainReplies); main*percent < len(lines)*minMainReplyPercent {
		faults = append(faults, fmt.Errorf("%d of %d: %w", main, len(lines), errFewMainReply))
	}
	return errors.Join(faults...)
}

func linesPlaying(lines []Line, ply int, moves []string) int {
	playing := 0
	for _, l := range lines {
		if played := strings.Fields(l.UCI); ply < len(played) && slices.Contains(moves, played[ply]) {
			playing++
		}
	}
	return playing
}

func countPlies(lines []Line, plies int) []count {
	counts := map[string]int{}
	for _, l := range lines {
		moves := strings.Fields(l.UCI)
		counts[strings.Join(moves[:min(plies, len(moves))], " ")]++
	}
	return commonestFirst(counts)
}

func commonestFirst(counts map[string]int) []count {
	sorted := make([]count, 0, len(counts))
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		sorted = append(sorted, count{name: name, lines: counts[name]})
	}
	slices.SortStableFunc(sorted, func(a, b count) int { return cmp.Compare(b.lines, a.lines) })
	return sorted
}

func statistics(moves [][]chess.Move, lines []Line, scores []int, finalNodes uint64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "lines: %d\n", len(lines))
	lengths := map[string]int{}
	for _, line := range moves {
		lengths[fmt.Sprintf("%d plies", len(line))]++
	}
	writeCounts(&b, "line lengths", commonestFirst(lengths), len(lines))
	writeCounts(&b, "first moves", countPlies(lines, 1), len(lines))
	fmt.Fprintf(&b, "\nlines starting with one of %q\t%s\n", mainFirstMoves,
		share(linesPlaying(lines, 0, mainFirstMoves), len(lines)))
	fmt.Fprintf(&b, "lines going on with one of %q\t%s\n", mainReplies,
		share(linesPlaying(lines, 1, mainReplies), len(lines)))
	pairs := countPlies(lines, chess.NumColors)
	fmt.Fprintf(&b, "\nfirst moves with their replies: %d\n", len(pairs))
	writeCounts(&b, "commonest of them", pairs[:min(shownReplies, len(pairs))], len(lines))
	fmt.Fprintf(&b, "\nscore of the final position for White, after %d nodes\n", finalNodes)
	sorted := slices.Sorted(slices.Values(scores))
	for _, q := range scoreQuantiles {
		fmt.Fprintf(&b, "%3d%% of lines at most\t%+d\n", q, sorted[(len(sorted)-1)*q/percent])
	}
	return b.String()
}

func writeCounts(b *strings.Builder, title string, counts []count, all int) {
	fmt.Fprintf(b, "\n%s\n", title)
	for _, c := range counts {
		fmt.Fprintf(b, "%s\t%s\n", c.name, share(c.lines, all))
	}
}

func share(lines, all int) string {
	return fmt.Sprintf("%d\t%.1f%%", lines, percent*float64(lines)/float64(all))
}
