package depthgain

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

type cell struct {
	phase, men, material positiontags.Tag
}

var (
	endgameCell    = cell{positiontags.PhaseEndgame, positiontags.Men2To5, positiontags.MaterialLevel}
	middlegameCell = cell{positiontags.PhaseMiddlegame, positiontags.Men8Plus, positiontags.MaterialLevel}
	pawnEndingCell = cell{positiontags.PhasePawnEnding, positiontags.Men2To5, positiontags.MaterialEdge2}
)

func (c cell) with(specific ...positiontags.Tag) positiontags.Set {
	return setOf(append(specific, c.phase, c.men, c.material))
}

func labelsWithGain(step int) Labels {
	return Labels{Shallow: 0, Deep: 40 * step, Outcome: netdata.Win}
}

func gainOf(step int) float64 {
	return labelsWithGain(step).gain()
}

type games struct {
	next [NumHalves]uint64
}

func (g *games) in(h Half) uint64 {
	for HalfOf(g.next[h]) != h {
		g.next[h]++
	}
	g.next[h]++
	return g.next[h] - 1
}

func addPositions(t *Tally, g *games, h Half, n int, tags positiontags.Set, step int) {
	addLabelled(t, g, h, n, tags, labelsWithGain(step))
}

func addLabelled(t *Tally, g *games, h Half, n int, tags positiontags.Set, labels Labels) {
	for range n {
		t.Add(&Position{Game: g.in(h), Tags: tags, Labels: labels})
	}
}

func labelsWithLoss(step int) Labels {
	return Labels{Shallow: 40 * step, Deep: 0, Outcome: netdata.Win}
}

func findingEstimate(t *Tally, tag positiontags.Tag) estimate {
	var x weighted
	t.halves[Finding].weigh(tagreport.UnitWeights(), []positiontags.Tag{tag}, &x)
	return x.estimate(tag)
}

func TestATypeThatGainsOnlyThroughItsContextGainsNothingBeyondIt(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 100, endgameCell.with(positiontags.Outpost), 4)
	addPositions(tally, g, Finding, 900, endgameCell.with(), 4)
	addPositions(tally, g, Finding, 1000, middlegameCell.with(), 1)
	e := findingEstimate(tally, positiontags.Outpost)
	if !near(e.gain, gainOf(4)) || !near(e.beyond, 0) {
		t.Fatalf("gain %v and beyond its context %v, want %v and 0", e.gain, e.beyond, gainOf(4))
	}
}

func TestATypeThatFillsItsCellsIsComparedWithTheRestOfThem(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 900, endgameCell.with(positiontags.ThinShield), 3)
	addPositions(tally, g, Finding, 100, endgameCell.with(), 1)
	addPositions(tally, g, Finding, 50, pawnEndingCell.with(positiontags.ThinShield), 6)
	e := findingEstimate(tally, positiontags.ThinShield)
	if want := gainOf(3) - gainOf(1); !near(e.beyond, want) {
		t.Fatalf("beyond its context %v, want %v from the cell it shares, not the one it fills", e.beyond, want)
	}
	if want := (900*0.9 + 50) / 950; !near(e.share, want) {
		t.Fatalf("share of its cells %v, want %v", e.share, want)
	}
	if r := newRanking(positiontags.ThinShield, e, 1050); r.Status != NotSeparable || r.eligible {
		t.Fatalf("status %v, want %v", r.Status, NotSeparable)
	}
}

func TestEachCellCountsByTheTypesOwnCountInIt(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 100, endgameCell.with(positiontags.Outpost), 3)
	addPositions(tally, g, Finding, 100, endgameCell.with(), 1)
	addPositions(tally, g, Finding, 300, middlegameCell.with(positiontags.Outpost), 2)
	addPositions(tally, g, Finding, 100, middlegameCell.with(), 2)
	e := findingEstimate(tally, positiontags.Outpost)
	if want := 100 * (gainOf(3) - gainOf(1)) / 400; !near(e.beyond, want) {
		t.Fatalf("beyond its context %v, want %v", e.beyond, want)
	}
}

func TestATypeAloneInEveryCellHasNoEstimate(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 10, pawnEndingCell.with(positiontags.AdvancedPasser), 2)
	if e := findingEstimate(tally, positiontags.AdvancedPasser); !math.IsNaN(e.beyond) {
		t.Fatalf("beyond its context %v, want NaN", e.beyond)
	}
}

func TestWeighingOnlyTheTestedTypesGivesTheirEstimatesExactlyAsWeighingEveryType(t *testing.T) {
	h := &reportTally().halves[Confirming]
	every := make([]positiontags.Tag, positiontags.NumTags)
	for tag := range positiontags.NumTags {
		every[tag] = tag
	}
	tested := []positiontags.Tag{positiontags.Outpost, positiontags.ThinShield}
	source := chess.SplitMix(tagreport.ResampleSeed)
	var w tagreport.Weights
	var all, some weighted
	for range 3 {
		tagreport.DrawWeights(&source, &w)
		h.weigh(&w, every, &all)
		h.weigh(&w, tested, &some)
		for _, tag := range tested {
			if got, want := some.estimate(tag), all.estimate(tag); got != want {
				t.Fatalf("%v: %+v weighing the tested types, %+v weighing every type", tag, got, want)
			}
		}
	}
}

func TestEachHalfCountsOnlyItsOwnGames(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 30, endgameCell.with(positiontags.Outpost), 1)
	addPositions(tally, g, Confirming, 70, endgameCell.with(positiontags.Outpost), 1)
	if e := findingEstimate(tally, positiontags.Outpost); e.n != 30 {
		t.Fatalf("the finding half holds %v positions, want 30", e.n)
	}
}

func TestEveryCombinationOfContextTagsHasItsOwnCell(t *testing.T) {
	seen := map[int]bool{}
	for phase := range phaseBands {
		for men := range menBuckets {
			for material := range materialLevels {
				c := cell{
					phase:    positiontags.PhasePawnEnding + positiontags.Tag(phase),
					men:      positiontags.Men2To5 + positiontags.Tag(men),
					material: positiontags.MaterialLevel + positiontags.Tag(material),
				}
				seen[cellOf(c.with(positiontags.Outpost))] = true
			}
		}
	}
	for i := range Cells {
		if !seen[i] {
			t.Fatalf("no combination maps to cell %d of %d", i, Cells)
		}
	}
}

func TestTheHalvesSplitGamesEvenlyByNumber(t *testing.T) {
	var counts [NumHalves]int
	for game := range uint64(10000) {
		counts[HalfOf(game)]++
	}
	if counts[Finding] < 4800 || counts[Finding] > 5200 {
		t.Fatalf("halves %v, want about 5000 each", counts)
	}
}
