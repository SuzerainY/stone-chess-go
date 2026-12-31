package depthgain

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	shareGames  = 4000
	shuffleSeed = 7
)

var shareChosen = setOf([]positiontypes.Tag{positiontypes.ThinShield, positiontypes.SafeChecks})

type sharePosition struct {
	half  Half
	tags  positiontypes.Set
	step  int
	swing float64
}

func positionsOf(list []sharePosition) []Position {
	g := &games{}
	positions := make([]Position, len(list))
	for i, p := range list {
		positions[i] = Position{Game: g.in(p.half), Tags: p.tags, Labels: labelsWithGain(p.step), Swing: p.swing}
	}
	return positions
}

func sharesFrom(positions []Position) *ShareReport {
	s := NewShares(shareChosen, len(positions))
	for i := range positions {
		s.Add(&positions[i])
	}
	return s.Analyse()
}

func sharesOf(list []sharePosition) *ShareReport {
	return sharesFrom(positionsOf(list))
}

func TestTheUnionCountsAPositionOfSeveralChosenTypesOnce(t *testing.T) {
	both := endgameCell.with(positiontypes.ThinShield, positiontypes.SafeChecks)
	r := sharesOf([]sharePosition{
		{Confirming, both, 3, 0.5},
		{Confirming, endgameCell.with(positiontypes.ThinShield, positiontypes.Outpost), 2, 0.4},
		{Confirming, endgameCell.with(positiontypes.Outpost), 1, 0.3},
		{Confirming, endgameCell.with(), 1, 0.2},
	})
	c := &r.Columns[Confirming]
	if c.sets[unionSet].n != 2 {
		t.Fatalf("the union holds %v positions, want 2", c.sets[unionSet].n)
	}
	total := gainOf(3) + gainOf(2) + 2*gainOf(1)
	if want := (gainOf(3) + gainOf(2)) / total; !near(c.sets.share(unionSet), want) {
		t.Fatalf("the union's share %v, want %v", c.sets.share(unionSet), want)
	}
}

func TestTheSwingTakesTheLargestSwingsUpToTheUnionsCoverage(t *testing.T) {
	r := sharesOf([]sharePosition{
		{Finding, endgameCell.with(positiontypes.ThinShield), 1, 0.1},
		{Finding, endgameCell.with(positiontypes.SafeChecks), 1, 0.2},
		{Finding, endgameCell.with(), 4, 0.9},
		{Finding, endgameCell.with(), 3, 0.8},
		{Finding, endgameCell.with(), 2, 0.7},
	})
	c := &r.Columns[Finding]
	if c.sets[swingSet].n != 2 || !near(c.sets[swingSet].gain, gainOf(4)+gainOf(3)) {
		t.Fatalf("the swing takes %v positions gaining %v, want the two largest swings", c.sets[swingSet].n,
			c.sets[swingSet].gain)
	}
	if c.cut.swing != 0.8 || c.cut.above != 1 || c.cut.tied != 1 || c.cut.taken != 1 {
		t.Fatalf("cut %+v, want at 0.8 with one above it and one taken", c.cut)
	}
}

func TestPositionsTiedAtTheSwingCutAreTakenInProportionAtTheirMeanGain(t *testing.T) {
	r := sharesOf([]sharePosition{
		{Finding, endgameCell.with(positiontypes.ThinShield), 1, 0.1},
		{Finding, endgameCell.with(positiontypes.ThinShield), 1, 0.1},
		{Finding, endgameCell.with(), 5, 0.9},
		{Finding, endgameCell.with(), 2, 0.5},
		{Finding, endgameCell.with(), 3, 0.5},
		{Finding, endgameCell.with(), 4, 0.5},
	})
	c := &r.Columns[Finding]
	if want := gainOf(5) + (gainOf(2)+gainOf(3)+gainOf(4))/3; !near(c.sets[swingSet].n, 2) ||
		!near(c.sets[swingSet].gain, want) {
		t.Fatalf("the swing takes %v positions gaining %v, want 2 gaining %v", c.sets[swingSet].n,
			c.sets[swingSet].gain, want)
	}
}

func TestEachColumnCutsTheSwingOnItsOwnPositions(t *testing.T) {
	r := sharesOf([]sharePosition{
		{Finding, endgameCell.with(positiontypes.ThinShield), 1, 0.1},
		{Finding, endgameCell.with(), 2, 0.5},
		{Confirming, endgameCell.with(), 3, 0.9},
		{Confirming, endgameCell.with(), 4, 0.8},
	})
	wants := [NumHalves + 1]float64{Finding: 0.5, Confirming: 0.9, allHalves: 0.9}
	for c := range r.Columns {
		if got := r.Columns[c].cut.swing; got != wants[c] {
			t.Errorf("column %d cuts at %v, want %v", c, got, wants[c])
		}
	}
}

func TestAnEmptyUnionTakesNoSwing(t *testing.T) {
	r := sharesOf([]sharePosition{{Finding, endgameCell.with(), 2, 0.5}, {Finding, endgameCell.with(), 3, 0.4}})
	if c := &r.Columns[Finding]; c.sets[unionSet].n != 0 || c.sets[swingSet].n != 0 || c.sets[swingSet].gain != 0 {
		t.Fatalf("an empty union takes %v positions of the swing, gaining %v", c.sets[swingSet].n,
			c.sets[swingSet].gain)
	}
}

func shareCorpus() []sharePosition {
	tags := [4]positiontypes.Set{
		endgameCell.with(positiontypes.ThinShield), middlegameCell.with(positiontypes.SafeChecks),
		endgameCell.with(), middlegameCell.with(positiontypes.Outpost),
	}
	positions := make([]sharePosition, shareGames)
	for i := range positions {
		positions[i] = sharePosition{
			half: Half(i % int(NumHalves)), tags: tags[i%len(tags)], step: 1 + i%7,
			swing: float64(i%11) / 11,
		}
	}
	return positions
}

func writtenShares(t *testing.T, r *ShareReport) string {
	t.Helper()
	var b strings.Builder
	if err := r.Write(&b, ""); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestTheSharesDoNotDependOnTheOrderOfThePositions(t *testing.T) {
	positions := positionsOf(shareCorpus())
	want := writtenShares(t, sharesFrom(positions))
	rand.New(rand.NewPCG(shuffleSeed, shuffleSeed)).Shuffle(len(positions), func(i, j int) {
		positions[i], positions[j] = positions[j], positions[i]
	})
	if got := writtenShares(t, sharesFrom(positions)); got != want {
		t.Fatalf("shuffled positions give\n%s\nwant\n%s", got, want)
	}
}

func TestTheSharesMatchTheDepthGainReportOnTheSamePositions(t *testing.T) {
	positions := positionsOf(shareCorpus())
	tally, shares := NewTally(), NewShares(shareChosen, len(positions))
	for i := range positions {
		tally.Add(&positions[i])
		shares.Add(&positions[i])
	}
	report, r := tally.Analyse(), shares.Analyse()
	report.Chosen = []positiontypes.Tag{positiontypes.ThinShield, positiontypes.SafeChecks}
	report.cover(tally)
	all := &report.side[overall]
	fifth := binSums(&all.swing, report.fifths[numFifths-1], report.fifths[numFifths])
	for c := range r.Columns {
		col := &r.Columns[c]
		if col.sets[allSet].n != report.Positions[c] || !near(col.sets[allSet].gain/col.sets[allSet].n,
			report.MeanGain[c]) || !near(col.sets[unionSet].n/col.sets[allSet].n, report.Coverage[c]) {
			t.Errorf("column %d: positions, mean gain or coverage differ from the depth-gain report", c)
		}
	}
	if top := &r.Columns[allHalves].sets; top[topSet].n != fifth.n || !near(top.share(topSet), fifth.gain/all.gain) {
		t.Fatalf("the top fifth holds %v positions and %v of the gain, want fifth 5's %v and %v", top[topSet].n,
			top.share(topSet), fifth.n, fifth.gain/all.gain)
	}
}

func TestAShareThatIsTheSameInEveryGameHasNoSpread(t *testing.T) {
	var positions []sharePosition
	for range shareGames {
		positions = append(positions, sharePosition{Finding, endgameCell.with(positiontypes.ThinShield), 1, 0.2},
			sharePosition{Finding, endgameCell.with(), 1, 0.1})
	}
	g := &games{}
	s := NewShares(shareChosen, len(positions))
	for i := 0; i < len(positions); i += 2 {
		game := g.in(Finding)
		for _, p := range positions[i : i+2] {
			s.Add(&Position{Game: game, Tags: p.tags, Labels: labelsWithGain(p.step), Swing: p.swing})
		}
	}
	c := &s.Analyse().Columns[Finding]
	if !near(c.low[unionSet], 0.5) || !near(c.high[unionSet], 0.5) || !near(c.diffLow, 0) || !near(c.diffHigh, 0) {
		t.Fatalf("interval [%v, %v] and difference [%v, %v], want none around a half and zero", c.low[unionSet],
			c.high[unionSet], c.diffLow, c.diffHigh)
	}
}

func TestAShareThatVariesByGameHasAnIntervalAroundIt(t *testing.T) {
	c := &sharesOf(shareCorpus()).Columns[allHalves]
	for set := unionSet; set < numGainSets; set++ {
		if share := c.sets.share(set); !(c.low[set] < share && share < c.high[set]) {
			t.Errorf("set %d: share %v outside its interval [%v, %v]", set, share, c.low[set], c.high[set])
		}
	}
}

func TestTheShareReportWritesEachSection(t *testing.T) {
	text := writtenShares(t, sharesOf(shareCorpus()))
	for _, section := range []string{
		"chosen: thin-shield safe-checks\n", "the union of the chosen types", "the swing at the union's coverage",
		"the swing's share minus the union's", "the swing's top fifth", "gain share%", "of them taken",
	} {
		if !strings.Contains(text, section) {
			t.Errorf("no %q in\n%s", section, text)
		}
	}
}
