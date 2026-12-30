package depthgain

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

type cell struct {
	phase, men, material positiontypes.Tag
}

var (
	endgameCell    = cell{positiontypes.PhaseEndgame, positiontypes.Men2To5, positiontypes.MaterialLevel}
	middlegameCell = cell{positiontypes.PhaseMiddlegame, positiontypes.Men8Plus, positiontypes.MaterialLevel}
	pawnEndingCell = cell{positiontypes.PhasePawnEnding, positiontypes.Men2To5, positiontypes.MaterialEdge2}
)

func (c cell) with(specific ...positiontypes.Tag) positiontypes.Set {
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

func addPositions(t *Tally, g *games, h Half, n int, tags positiontypes.Set, step int) {
	addLabelled(t, g, h, n, tags, labelsWithGain(step))
}

func addLabelled(t *Tally, g *games, h Half, n int, tags positiontypes.Set, labels Labels) {
	for range n {
		t.Add(&Position{Game: g.in(h), Tags: tags, Labels: labels})
	}
}

func labelsWithLoss(step int) Labels {
	return Labels{Shallow: 40 * step, Deep: 0, Outcome: netdata.Win}
}

func findingEstimate(t *Tally, tag positiontypes.Tag) estimate {
	var x weighted
	t.halves[Finding].weigh(tagreport.UnitWeights(), []positiontypes.Tag{tag}, &x)
	return x.estimate(tag)
}

func TestATypeThatGainsOnlyThroughItsContextGainsNothingBeyondIt(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 100, endgameCell.with(positiontypes.Outpost), 4)
	addPositions(tally, g, Finding, 900, endgameCell.with(), 4)
	addPositions(tally, g, Finding, 1000, middlegameCell.with(), 1)
	e := findingEstimate(tally, positiontypes.Outpost)
	if !near(e.gain, gainOf(4)) || !near(e.beyond, 0) {
		t.Fatalf("gain %v and beyond its context %v, want %v and 0", e.gain, e.beyond, gainOf(4))
	}
}

func TestATypeThatFillsItsCellsIsComparedWithTheRestOfThem(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 900, endgameCell.with(positiontypes.ThinShield), 3)
	addPositions(tally, g, Finding, 100, endgameCell.with(), 1)
	addPositions(tally, g, Finding, 50, pawnEndingCell.with(positiontypes.ThinShield), 6)
	e := findingEstimate(tally, positiontypes.ThinShield)
	if want := gainOf(3) - gainOf(1); !near(e.beyond, want) {
		t.Fatalf("beyond its context %v, want %v from the cell it shares, not the one it fills", e.beyond, want)
	}
	if want := (900*0.9 + 50) / 950; !near(e.share, want) {
		t.Fatalf("share of its cells %v, want %v", e.share, want)
	}
	if r := newRanking(positiontypes.ThinShield, e, 1050); r.Status != NotSeparable || r.eligible {
		t.Fatalf("status %v, want %v", r.Status, NotSeparable)
	}
}

func TestEachCellCountsByTheTypesOwnCountInIt(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 100, endgameCell.with(positiontypes.Outpost), 3)
	addPositions(tally, g, Finding, 100, endgameCell.with(), 1)
	addPositions(tally, g, Finding, 300, middlegameCell.with(positiontypes.Outpost), 2)
	addPositions(tally, g, Finding, 100, middlegameCell.with(), 2)
	e := findingEstimate(tally, positiontypes.Outpost)
	if want := 100 * (gainOf(3) - gainOf(1)) / 400; !near(e.beyond, want) {
		t.Fatalf("beyond its context %v, want %v", e.beyond, want)
	}
}

func TestATypeAloneInEveryCellHasNoEstimate(t *testing.T) {
	tally, g := NewTally(), &games{}
	addPositions(tally, g, Finding, 10, pawnEndingCell.with(positiontypes.AdvancedPasser), 2)
	if e := findingEstimate(tally, positiontypes.AdvancedPasser); !math.IsNaN(e.beyond) {
		t.Fatalf("beyond its context %v, want NaN", e.beyond)
	}
}

func TestWeighingOnlyTheTestedTypesGivesTheirEstimatesExactlyAsWeighingEveryType(t *testing.T) {
	h := &reportTally().halves[Confirming]
	every := make([]positiontypes.Tag, positiontypes.NumTags)
	for tag := range positiontypes.NumTags {
		every[tag] = tag
	}
	tested := []positiontypes.Tag{positiontypes.Outpost, positiontypes.ThinShield}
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
	addPositions(tally, g, Finding, 30, endgameCell.with(positiontypes.Outpost), 1)
	addPositions(tally, g, Confirming, 70, endgameCell.with(positiontypes.Outpost), 1)
	if e := findingEstimate(tally, positiontypes.Outpost); e.n != 30 {
		t.Fatalf("the finding half holds %v positions, want 30", e.n)
	}
}

func TestEveryCombinationOfContextTagsHasItsOwnCell(t *testing.T) {
	seen := map[int]bool{}
	for phase := range phaseBands {
		for men := range menBuckets {
			for material := range materialLevels {
				c := cell{
					phase:    positiontypes.PhasePawnEnding + positiontypes.Tag(phase),
					men:      positiontypes.Men2To5 + positiontypes.Tag(men),
					material: positiontypes.MaterialLevel + positiontypes.Tag(material),
				}
				seen[cellOf(c.with(positiontypes.Outpost))] = true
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
