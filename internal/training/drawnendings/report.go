package drawnendings

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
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
	typeFlagTexts = [2]string{"ok", "FLAG"}
	shortTexts    = [2]string{"enough", "FLAG too-few"}
	worseTexts    = [2]string{"ok", "FLAG worse"}
)

func (s Scorer) String() string { return scorerTexts[s] }

type tally struct {
	positions, signedPositions int
	absolute, signed           [NumScorers]float64
}

func (t *tally) add(scores *[NumScorers]int, sign int) {
	t.positions++
	t.signedPositions += sign * sign
	for s, score := range scores {
		t.absolute[s] += math.Abs(float64(score))
		t.signed[s] += float64(sign * score)
	}
}

func (t *tally) meanAbsolute(s Scorer) float64 {
	return t.absolute[s] / float64(max(t.positions, 1))
}

func (t *tally) meanSigned(s Scorer) float64 {
	return t.signed[s] / float64(max(t.signedPositions, 1))
}

type typeReport struct {
	queried, notDraw int
	kept             tally
}

type sectionReport struct {
	queried [NumCategories]int
	kept    tally
	types   map[Signature]*typeReport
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
		r.sections[s].types = map[Signature]*typeReport{}
	}
	sel := newSelection()
	for i := range f.Positions {
		if err := r.add(sel, &f.Positions[i], net); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Report) add(sel *selection, p *Position, net imbalance.Evaluator) error {
	section := &r.sections[p.Signature.Section()]
	section.queried[p.Category]++
	t := section.typeReport(p.Signature)
	t.queried++
	t.notDraw += indicator(p.Category != Draw)
	if !sel.take(p) {
		return nil
	}
	b, err := board.ParseFEN(p.FEN)
	if err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	scores := [NumScorers]int{Baseline: p.Baseline, Net: net(&b)}
	sign := strongerSign(&b)
	section.kept.add(&scores, sign)
	t.kept.add(&scores, sign)
	return nil
}

func (s *sectionReport) typeReport(sig Signature) *typeReport {
	t, seen := s.types[sig]
	if !seen {
		t = &typeReport{}
		s.types[sig] = t
	}
	return t
}

func (r *Report) Short(s Section) bool {
	return r.sections[s].kept.positions < SectionMinimums[s]
}

func (r *Report) Worse(s Section) bool {
	t := &r.sections[s].kept
	return t.meanAbsolute(Net) > t.meanAbsolute(Baseline)
}

func Flagged(t *tally) bool {
	return t.positions >= ReportedAt && t.meanAbsolute(Net) > FlagAbove
}

func (r *Report) Flags() int {
	flags := 0
	for s := range NumSections {
		flags += indicator(r.Short(s)) + indicator(r.Worse(s))
		for _, t := range r.sections[s].types {
			flags += indicator(Flagged(&t.kept))
		}
	}
	return flags
}

func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "baseline %s\ntype-cap %d trivial-type-cap %d reported-at %d flag-above %d\n"+
		"scores in centipawns, signed from the stronger side's view, n/a for equal material\n",
		imbalance.BaselineEvaluation, TypeCap, TrivialTypeCap, ReportedAt, FlagAbove)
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
		SectionMinimums[s], shortTexts[indicator(r.Short(s))])
	fmt.Fprintf(b, "%v all", s)
	writeTally(b, &section.kept)
	fmt.Fprintf(b, " %s\n", worseTexts[indicator(r.Worse(s))])
	signatures := slices.SortedFunc(maps.Keys(section.types), func(x, y Signature) int {
		return strings.Compare(x.String(), y.String())
	})
	for _, sig := range signatures {
		writeType(b, s, sig, section.types[sig])
	}
}

func writeType(b *strings.Builder, s Section, sig Signature, t *typeReport) {
	fmt.Fprintf(b, "%v %v queried %d not-draw %d", s, sig, t.queried, t.notDraw)
	if t.kept.positions < ReportedAt {
		fmt.Fprintf(b, " kept %d below %d\n", t.kept.positions, ReportedAt)
		return
	}
	writeTally(b, &t.kept)
	fmt.Fprintf(b, " %s\n", typeFlagTexts[indicator(Flagged(&t.kept))])
}

func writeTally(b *strings.Builder, t *tally) {
	fmt.Fprintf(b, " kept %d", t.positions)
	for s := range NumScorers {
		fmt.Fprintf(b, " %v-mean-absolute %.1f %v-mean-signed %s", s, t.meanAbsolute(s), s, signedText(t, s))
	}
}

func signedText(t *tally, s Scorer) string {
	if t.signedPositions == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%+.1f", t.meanSigned(s))
}
