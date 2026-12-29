package imbalance

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	MaxGap             = 0.10
	LowestExpectedMil  = 100
	HighestExpectedMil = 900
)

type Evaluator func(*board.Position) int

type Judge uint8

const (
	Baseline Judge = iota
	Net
	NumJudges
)

type Subset uint8

const (
	All Subset = iota
	QueensOn
	QueensOff
	NumSubsets
)

type Gate uint8

const (
	Passes Gate = iota
	TooFew
	Worse
	NumGates
)

var (
	ErrUnlabelled = errors.New("the probe file is not labelled")
	judgeTexts    = [NumJudges]string{"baseline", "net"}
	subsetTexts   = [NumSubsets]string{"all", "queens-on", "queens-off"}
	gateTexts     = [NumGates]string{"pass", "too-few", "worse"}
	splitByQueens = [netdata.NumImbalances]bool{
		netdata.RookVsBishopAndKnight: true,
		netdata.ExchangeForAPawn:      true,
	}
	queenSubsets    = [2]Subset{QueensOff, QueensOn}
	reportedSubsets = [2][]Subset{{All}, {All, QueensOn, QueensOff}}
	passTexts       = [2]string{"fail", "pass"}
)

func (j Judge) String() string  { return judgeTexts[j] }
func (s Subset) String() string { return subsetTexts[s] }
func (g Gate) String() string   { return gateTexts[g] }

type tally struct {
	positions int
	absolute  [NumJudges]float64
	signed    [NumJudges]float64
}

type selection struct {
	candidates, dropped, capped, kept int
}

type sourceCounts struct {
	candidates, kept int
}

type Report struct {
	K          float64
	tallies    [netdata.NumImbalances][NumSubsets]tally
	selections [netdata.NumImbalances]selection
	sources    [netdata.NumImbalances]map[string]sourceCounts
}

func Score(f *File, k float64, net Evaluator) (*Report, error) {
	if !f.Labelled() {
		return nil, ErrUnlabelled
	}
	if f.Evaluation != BaselineEvaluation {
		return nil, fmt.Errorf("%w: %s", ErrNotBaseline, f.Evaluation)
	}
	r := &Report{K: k}
	for i := range r.sources {
		r.sources[i] = map[string]sourceCounts{}
	}
	for i := range f.Positions {
		if err := r.add(&f.Positions[i], net); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Report) add(p *Position, net Evaluator) error {
	b, err := board.ParseFEN(p.FEN)
	if err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	kept := r.selections[p.Class].take(p.WDL)
	source := r.sources[p.Class][p.Source]
	source.candidates++
	source.kept += indicator(kept)
	r.sources[p.Class][p.Source] = source
	if !kept {
		return nil
	}
	actual := expectedMil(p.WDL) / wdlTotal
	misses := [NumJudges]float64{
		Baseline: WinChance(r.K, p.Baseline) - actual,
		Net:      WinChance(r.K, net(&b)) - actual,
	}
	r.tallies[p.Class][All].add(&misses)
	r.tallies[p.Class][queenSubsets[indicator(queensOn(&b))]].add(&misses)
	return nil
}

func (s *selection) take(w uciclient.WDL) bool {
	s.candidates++
	switch {
	case decided(w):
		s.dropped++
		return false
	case s.kept >= MaxPerClass:
		s.capped++
		return false
	default:
		s.kept++
		return true
	}
}

func expectedMil(w uciclient.WDL) float64 {
	return float64(w.Win) + float64(w.Draw)/2
}

func decided(w uciclient.WDL) bool {
	twiceExpected := 2*w.Win + w.Draw
	return twiceExpected < 2*LowestExpectedMil || twiceExpected > 2*HighestExpectedMil
}

func WinChance(k float64, score int) float64 {
	return 1 / (1 + math.Exp(-k*float64(score)))
}

func queensOn(b *board.Position) bool {
	return b.Pieces(chess.WhiteQueen)|b.Pieces(chess.BlackQueen) != 0
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (t *tally) add(misses *[NumJudges]float64) {
	t.positions++
	for j, miss := range misses {
		t.absolute[j] += math.Abs(miss)
		t.signed[j] += miss
	}
}

func (t *tally) mean(sums *[NumJudges]float64, j Judge) float64 {
	return sums[j] / float64(max(t.positions, 1))
}

func (t *tally) gap() float64 {
	return t.mean(&t.absolute, Net) - t.mean(&t.absolute, Baseline)
}

func (r *Report) Gate(i netdata.Imbalance) Gate {
	t := &r.tallies[i][All]
	switch {
	case t.positions < Minimums[i]:
		return TooFew
	case t.gap() > MaxGap:
		return Worse
	default:
		return Passes
	}
}

func (r *Report) Passes() bool {
	for i := range netdata.NumImbalances {
		if r.Gate(i) != Passes {
			return false
		}
	}
	return true
}

func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "K %g\nmax-gap %g\nexpected %d to %d per mille\nbaseline %s\n", r.K, MaxGap,
		LowestExpectedMil, HighestExpectedMil, BaselineEvaluation)
	for i := range netdata.NumImbalances {
		for _, s := range reportedSubsets[indicator(splitByQueens[i])] {
			r.writeTally(&b, i, s)
		}
		sel := &r.selections[i]
		fmt.Fprintf(&b, "%v candidates %d dropped %d capped %d kept %d\n", i, sel.candidates, sel.dropped,
			sel.capped, sel.kept)
		for _, name := range slices.Sorted(maps.Keys(r.sources[i])) {
			source := r.sources[i][name]
			fmt.Fprintf(&b, "%v source %s candidates %d kept %d\n", i, name, source.candidates, source.kept)
		}
		fmt.Fprintf(&b, "%v minimum %d gate %v\n", i, Minimums[i], r.Gate(i))
	}
	fmt.Fprintf(&b, "gate %s\n", passTexts[indicator(r.Passes())])
	return b.String()
}

func (r *Report) writeTally(b *strings.Builder, i netdata.Imbalance, s Subset) {
	t := &r.tallies[i][s]
	fmt.Fprintf(b, "%v %v positions %d", i, s, t.positions)
	for j := range NumJudges {
		fmt.Fprintf(b, " %v-error %.4f %v-signed %+.4f", j, t.mean(&t.absolute, j), j, t.mean(&t.signed, j))
	}
	fmt.Fprintf(b, " gap %+.4f\n", t.gap())
}
