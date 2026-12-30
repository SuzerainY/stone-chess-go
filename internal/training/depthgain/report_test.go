package depthgain

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

const (
	reportGames = 20000
	jitterSteps = 3
)

type reportCase struct {
	cell  cell
	tags  []positiontypes.Tag
	steps int
}

var reportCases = [10]reportCase{
	{endgameCell, []positiontypes.Tag{positiontypes.Outpost}, 6},
	{endgameCell, []positiontypes.Tag{positiontypes.KingInCenter}, 2},
	{endgameCell, nil, 2},
	{endgameCell, nil, 2},
	{endgameCell, nil, 2},
	{middlegameCell, []positiontypes.Tag{positiontypes.ThinShield}, 3},
	{middlegameCell, []positiontypes.Tag{positiontypes.ThinShield}, 3},
	{middlegameCell, []positiontypes.Tag{positiontypes.ThinShield}, 3},
	{middlegameCell, []positiontypes.Tag{positiontypes.ThinShield}, 3},
	{middlegameCell, nil, 1},
}

func reportTally() *Tally {
	tally := NewTally()
	for game := range uint64(reportGames) {
		c := reportCases[game%uint64(len(reportCases))]
		jitter := int(game/uint64(len(reportCases))) % jitterSteps
		tally.Add(&Position{
			Game: game, Tags: c.cell.with(c.tags...), Labels: labelsWithGain(c.steps + jitter),
			Swing: float64(game%5) / 5,
		})
	}
	return tally
}

func statusOfTag(r *Report, tag positiontypes.Tag) Status {
	i := slices.IndexFunc(r.Rankings, func(x Ranking) bool { return x.Tag == tag })
	return r.Rankings[i].Status
}

func outcomeOfTag(r *Report, tag positiontypes.Tag) (Outcome, bool) {
	i := slices.IndexFunc(r.Tests, func(x Test) bool { return x.Tag == tag })
	if i < 0 {
		return NotSettled, false
	}
	return r.Tests[i].Outcome, true
}

func TestTheReportChoosesOnTheFindingHalfAndTestsOnTheConfirmingHalf(t *testing.T) {
	r := reportTally().Analyse()
	if !slices.Equal(r.Chosen, []positiontypes.Tag{positiontypes.Outpost}) {
		t.Fatalf("chosen %v, want only %v", r.Chosen, positiontypes.Outpost)
	}
	if s := statusOfTag(r, positiontypes.KingInCenter); s != NotAboveMargin {
		t.Fatalf("a type that gains only through its context is %v", s)
	}
	if s := statusOfTag(r, positiontypes.ThinShield); s != NotSeparable {
		t.Fatalf("a type that fills its cells is %v", s)
	}
	wants := []struct {
		tag    positiontypes.Tag
		tested bool
		want   Outcome
	}{
		{positiontypes.Outpost, true, GainsMore},
		{positiontypes.KingInCenter, true, LikeContext},
		{positiontypes.ThinShield, false, NotSettled},
	}
	for _, w := range wants {
		if got, tested := outcomeOfTag(r, w.tag); tested != w.tested || got != w.want {
			t.Errorf("%v: tested %v, %v; want tested %v, %v", w.tag, tested, got, w.tested, w.want)
		}
	}
	if !near(r.Coverage[allHalves], 0.1) || !r.Trained {
		t.Fatalf("coverage %v, trained %v; want 0.1 and trained", r.Coverage[allHalves], r.Trained)
	}
}

func TestTheMeanIsResampledFromEachBucketsPositionsInBothHalves(t *testing.T) {
	tally, g := NewTally(), &games{}
	finding, confirming := g.in(Finding), g.in(Confirming)
	if tagreport.BucketOf(finding) == tagreport.BucketOf(confirming) {
		t.Fatalf("games %d and %d share a bucket; take two that do not", finding, confirming)
	}
	tally.Add(&Position{Game: finding, Tags: endgameCell.with(positiontypes.Outpost), Labels: labelsWithGain(1)})
	tally.Add(&Position{Game: confirming, Tags: middlegameCell.with(), Labels: labelsWithGain(2)})
	tally.Add(&Position{Game: confirming, Tags: endgameCell.with(), Labels: labelsWithGain(3)})
	totals := tally.bucketTotals()
	if got := totals.weightedTotal(tagreport.UnitWeights()); got.n != 3 ||
		!near(got.gain, gainOf(1)+gainOf(2)+gainOf(3)) {
		t.Fatalf("every bucket once: %+v, want the 3 positions", got)
	}
	var w tagreport.Weights
	w[tagreport.BucketOf(finding)], w[tagreport.BucketOf(confirming)] = 1, 2
	if got := totals.weightedTotal(&w); got.n != 5 || !near(got.gain, gainOf(1)+2*(gainOf(2)+gainOf(3))) {
		t.Fatalf("the confirming game's bucket twice: %+v, want 5 positions", got)
	}
}

func TestASetBelowFivePercentIsNotTrained(t *testing.T) {
	tally, g := NewTally(), &games{}
	for _, h := range []Half{Finding, Confirming} {
		addPositions(tally, g, h, 40, endgameCell.with(positiontypes.Outpost), 6)
		addPositions(tally, g, h, 960, endgameCell.with(), 1)
	}
	r := tally.Analyse()
	if !slices.Equal(r.Chosen, []positiontypes.Tag{positiontypes.Outpost}) || r.Trained {
		t.Fatalf("chosen %v covering %v, trained %v; want outpost, not trained", r.Chosen, r.Coverage, r.Trained)
	}
}

func TestTheFifthsOfTheSwingCutAtTheFirstBinEdgeEachFifthReaches(t *testing.T) {
	var spread, tied [SwingBins]sums
	for bin := range 10 {
		spread[bin].add(1)
	}
	tied[0].n = 10
	if got, want := fifthEdges(&spread), [numFifths + 1]int{0, 2, 4, 6, 8, SwingBins}; got != want {
		t.Errorf("edges %v, want %v", got, want)
	}
	if got, want := fifthEdges(&tied), [numFifths + 1]int{0, 1, 1, 1, 1, SwingBins}; got != want {
		t.Errorf("edges of tied swings %v, want %v", got, want)
	}
}

func TestTheReportWritesEachSectionAndTheChosenFileListsTheChosenTypes(t *testing.T) {
	r := reportTally().Analyse()
	var report, chosen strings.Builder
	if err := r.Write(&report, "head\n"); err != nil {
		t.Fatal(err)
	}
	for _, section := range []string{
		"head\n", "margin ", "finding half: ranks and chooses", "chosen, in rank order: outpost\n",
		"confirming half: reports once, Holm across 2 types", "the interval at Holm's level for its rank",
		"also reported, over all positions, deciding nothing",
	} {
		if !strings.Contains(report.String(), section) {
			t.Errorf("no %q in\n%s", section, report.String())
		}
	}
	if err := r.WriteChosen(&chosen, "position types\n"); err != nil {
		t.Fatal(err)
	}
	if got := chosen.String(); got != "position types\noutpost\n" {
		t.Fatalf("chosen file %q", got)
	}
}

func TestAPositiveMeanGainSetsTheMarginAtAFifthOfIt(t *testing.T) {
	r := reportTally().Analyse()
	if !r.Gainful || r.MeanLow <= 0 || !near(r.Margin, marginShare*r.MeanGain[allHalves]) {
		t.Fatalf("mean gain %v [%v, %v], margin %v", r.MeanGain[allHalves], r.MeanLow, r.MeanHigh, r.Margin)
	}
}

func checkNothingJudged(t *testing.T, r *Report) {
	t.Helper()
	if r.Gainful || len(r.Chosen) != 0 || len(r.Tests) == 0 {
		t.Fatalf("gainful %v, chosen %v, %d tests; want no mean gain, nothing chosen and the tests listed",
			r.Gainful, r.Chosen, len(r.Tests))
	}
	for _, x := range r.Rankings {
		if x.Status != NoMeanGain {
			t.Errorf("%v: %v, want %v", x.Tag, x.Status, NoMeanGain)
		}
	}
	for _, x := range r.Tests {
		if x.Outcome != NotJudged || !near(x.Tail, familyTail) || x.High <= x.Low {
			t.Errorf("%v: %v at tail %v, [%v, %v]; want not judged, with its own 95%% interval", x.Tag, x.Outcome,
				x.Tail, x.Low, x.High)
		}
	}
	checkNoMarginWritten(t, r)
}

func checkNoMarginWritten(t *testing.T, r *Report) {
	t.Helper()
	var report strings.Builder
	if err := r.Write(&report, ""); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"no margin: ", "none judged, for there is no mean gain"} {
		if !strings.Contains(report.String(), line) {
			t.Errorf("no %q in\n%s", line, report.String())
		}
	}
}

func TestANegativeMeanGainChoosesAndJudgesNothing(t *testing.T) {
	tally, g := NewTally(), &games{}
	for _, h := range []Half{Finding, Confirming} {
		addLabelled(tally, g, h, 200, endgameCell.with(positiontypes.Outpost), labelsWithGain(6))
		addLabelled(tally, g, h, 800, endgameCell.with(), labelsWithLoss(2))
	}
	r := tally.Analyse()
	if r.MeanGain[allHalves] >= 0 {
		t.Fatalf("mean gain %v, want a loss", r.MeanGain[allHalves])
	}
	checkNothingJudged(t, r)
}

func TestAMeanGainWhoseIntervalReachesZeroChoosesAndJudgesNothing(t *testing.T) {
	tally, g := NewTally(), &games{}
	for _, h := range []Half{Finding, Confirming} {
		addLabelled(tally, g, h, 200, endgameCell.with(positiontypes.Outpost), labelsWithGain(2))
		addLabelled(tally, g, h, 810, endgameCell.with(), labelsWithGain(2))
		addLabelled(tally, g, h, 1000, endgameCell.with(), labelsWithLoss(2))
	}
	r := tally.Analyse()
	if r.MeanGain[allHalves] <= 0 || r.MeanLow > 0 {
		t.Fatalf("mean gain %v [%v, %v], want above zero with an interval that reaches it", r.MeanGain[allHalves],
			r.MeanLow, r.MeanHigh)
	}
	checkNothingJudged(t, r)
}

func TestTheReportSaysWhenTheTopTypeAloneCoversMoreThanAQuarter(t *testing.T) {
	tally, g := NewTally(), &games{}
	for _, h := range []Half{Finding, Confirming} {
		addPositions(tally, g, h, 300, endgameCell.with(positiontypes.Outpost), 6)
		addPositions(tally, g, h, 700, endgameCell.with(), 2)
	}
	r := tally.Analyse()
	if !r.TopTooWide || r.Top != positiontypes.Outpost || !near(r.TopCoverage, 0.3) || len(r.Chosen) != 0 {
		t.Fatalf("top too wide %v, %v covering %v, chosen %v", r.TopTooWide, r.Top, r.TopCoverage, r.Chosen)
	}
	var report strings.Builder
	if err := r.Write(&report, ""); err != nil {
		t.Fatal(err)
	}
	want := "the set is empty because the top-ranked type, outpost, alone covers 30.000% of the finding half"
	if !strings.Contains(report.String(), want) {
		t.Fatalf("no %q in\n%s", want, report.String())
	}
}
