package imbalance

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
)

const MaxGap = 0.10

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
	ErrUnlabelled = errors.New("a position has no win, draw and loss chances")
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

type Report struct {
	K       float64
	tallies [netdata.NumImbalances][NumSubsets]tally
	sources [netdata.NumImbalances]map[string]int
}

func Score(positions []Position, k float64, judges *[NumJudges]Evaluator) (*Report, error) {
	r := &Report{K: k}
	for i := range r.sources {
		r.sources[i] = map[string]int{}
	}
	for i := range positions {
		if err := r.add(&positions[i], judges); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Report) add(p *Position, judges *[NumJudges]Evaluator) error {
	if !p.Labelled {
		return fmt.Errorf("%s: %w", p.FEN, ErrUnlabelled)
	}
	b, err := board.ParseFEN(p.FEN)
	if err != nil {
		return fmt.Errorf("%s: %w", p.FEN, err)
	}
	actual := (float64(p.WDL.Win) + float64(p.WDL.Draw)/2) / wdlTotal
	var misses [NumJudges]float64
	for j, judge := range judges {
		misses[j] = WinChance(r.K, judge(&b)) - actual
	}
	r.sources[p.Class][p.Source]++
	r.tallies[p.Class][All].add(&misses)
	r.tallies[p.Class][queenSubsets[indicator(queensOn(&b))]].add(&misses)
	return nil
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
	fmt.Fprintf(&b, "K %g\nmax-gap %g\n", r.K, MaxGap)
	for i := range netdata.NumImbalances {
		for _, s := range reportedSubsets[indicator(splitByQueens[i])] {
			r.writeTally(&b, i, s)
		}
		for _, source := range slices.Sorted(maps.Keys(r.sources[i])) {
			fmt.Fprintf(&b, "%v source %s %d\n", i, source, r.sources[i][source])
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
