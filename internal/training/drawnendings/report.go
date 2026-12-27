package drawnendings

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/imbalance"
)

const (
	ReportedAt = 5
	FlagAbove  = 150
)

type Scorer uint8

const (
	Baseline Scorer = iota
	Net
	NumScorers
)

var (
	ErrUnlabelled = errors.New("the positions are not labelled")
	scorerTexts   = [NumScorers]string{"baseline", "net"}
	flagTexts     = [2]string{"ok", "FLAG"}
)

func (s Scorer) String() string { return scorerTexts[s] }

type tally struct {
	positions int
	absolute  [NumScorers]float64
	signed    [NumScorers]float64
}

func (t *tally) add(scores *[NumScorers]int, strongerToMove bool) {
	sign := float64([2]int{-1, 1}[indicator(strongerToMove)])
	t.positions++
	for s, score := range scores {
		t.absolute[s] += math.Abs(float64(score))
		t.signed[s] += sign * float64(score)
	}
}

func (t *tally) mean(sums *[NumScorers]float64, s Scorer) float64 {
	return sums[s] / float64(max(t.positions, 1))
}

type sectionReport struct {
	queried [NumCategories]int
	kept    tally
	types   map[Signature]*tally
}

type Report struct {
	sections [NumSections]sectionReport
}

func Score(f *File, net imbalance.Evaluator) (*Report, error) {
	if !f.Labelled {
		return nil, ErrUnlabelled
	}
	r := &Report{}
	for s := range r.sections {
		r.sections[s].types = map[Signature]*tally{}
	}
	sel := newSelection()
	for i := range f.Positions {
		p := &f.Positions[i]
		section := &r.sections[p.Signature.Section()]
		section.queried[p.Category]++
		if !sel.take(p) {
			continue
		}
		b, err := board.ParseFEN(p.FEN)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.FEN, err)
		}
		scores := [NumScorers]int{Baseline: p.Baseline, Net: net(&b)}
		strongerToMove := b.Side() == StrongerSide(&b)
		section.kept.add(&scores, strongerToMove)
		section.typeTally(p.Signature).add(&scores, strongerToMove)
	}
	return r, nil
}

func (s *sectionReport) typeTally(sig Signature) *tally {
	t, seen := s.types[sig]
	if !seen {
		t = &tally{}
		s.types[sig] = t
	}
	return t
}

func (r *Report) Short(s Section) bool {
	return r.sections[s].kept.positions < SectionMinimums[s]
}

func (r *Report) Worse(s Section) bool {
	t := &r.sections[s].kept
	return t.mean(&t.absolute, Net) > t.mean(&t.absolute, Baseline)
}

func Flagged(t *tally) bool {
	return t.positions >= ReportedAt && t.mean(&t.absolute, Net) > FlagAbove
}

func (r *Report) Flags() int {
	flags := 0
	for s := range NumSections {
		flags += indicator(r.Short(s)) + indicator(r.Worse(s))
		for _, t := range r.sections[s].types {
			flags += indicator(Flagged(t))
		}
	}
	return flags
}

func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "baseline %s\ntype-cap %d equal-pawnless-cap %d reported-at %d flag-above %d\n"+
		"scores in centipawns, signed from the stronger side's view\n",
		imbalance.BaselineEvaluation, TypeCap, EqualPawnlessCap, ReportedAt, FlagAbove)
	for s := range NumSections {
		r.writeSection(&b, s)
	}
	fmt.Fprintf(&b, "flags %d\n", r.Flags())
	return b.String()
}

func (r *Report) writeSection(b *strings.Builder, s Section) {
	section := &r.sections[s]
	fmt.Fprintf(b, "%v queried", s)
	for c, n := range section.queried {
		fmt.Fprintf(b, " %v %d", Category(c), n)
	}
	fmt.Fprintf(b, "\n%v kept %d cap %d minimum %d %s\n", s, section.kept.positions, SectionCaps[s],
		SectionMinimums[s], [2]string{"enough", "FLAG too-few"}[indicator(r.Short(s))])
	writeTally(b, s.String()+" all", &section.kept)
	fmt.Fprintf(b, " %s\n", [2]string{"ok", "FLAG worse"}[indicator(r.Worse(s))])
	signatures := make([]Signature, 0, len(section.types))
	unreported := 0
	for sig, t := range section.types {
		if t.positions < ReportedAt {
			unreported += t.positions
			continue
		}
		signatures = append(signatures, sig)
	}
	slices.SortFunc(signatures, func(x, y Signature) int { return strings.Compare(x.String(), y.String()) })
	for _, sig := range signatures {
		t := section.types[sig]
		writeTally(b, s.String()+" "+sig.String(), t)
		fmt.Fprintf(b, " %s\n", flagTexts[indicator(Flagged(t))])
	}
	fmt.Fprintf(b, "%v types-below-%d positions %d\n", s, ReportedAt, unreported)
}

func writeTally(b *strings.Builder, name string, t *tally) {
	fmt.Fprintf(b, "%s positions %d", name, t.positions)
	for s := range NumScorers {
		fmt.Fprintf(b, " %v-mean-absolute %.1f %v-mean-signed %+.1f", s, t.mean(&t.absolute, s), s,
			t.mean(&t.signed, s))
	}
}
