package imbalance

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	testK              = 1 / 144.5
	rookVsMinorsFEN    = "2b1k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1"
	rookVsMinorsQueens = "2bqk1n1/ppp5/8/8/8/8/PPP5/R2QK3 w - - 0 1"
	exchangeFEN        = "4kn2/pppp4/8/8/8/8/PPP5/R3K3 w - - 0 1"
	tolerance          = 1e-9
	winning            = 2000
	leaningScore       = 159
	extra              = 50
	decidedCount       = 60
)

var (
	sureWin  = uciclient.WDL{Win: 1000}
	evenDraw = uciclient.WDL{Draw: 1000}
	leaning  = uciclient.WDL{Win: 600, Draw: 300, Loss: 100}
	classes  = []struct {
		class netdata.Imbalance
		fen   string
	}{
		{netdata.QueenVsTwoRooks, queenVsTwoRooksFEN},
		{netdata.RookVsBishopAndKnight, rookVsMinorsFEN},
		{netdata.ExchangeForAPawn, exchangeFEN},
		{netdata.QueenVsThreeMinors, queenVsThreeMinorsFEN},
	}
)

func constant(score int) Evaluator {
	return func(*board.Position) int { return score }
}

func labelled(class netdata.Imbalance, fen, source string, wdl uciclient.WDL, baseline, count int) []Position {
	positions := make([]Position, count)
	for i := range positions {
		positions[i] = Position{Class: class, Source: source, FEN: fen, WDL: wdl, Baseline: baseline}
	}
	return positions
}

func probeOf(positions ...[]Position) *File {
	f := &File{Evaluation: BaselineEvaluation}
	for _, p := range positions {
		f.Positions = append(f.Positions, p...)
	}
	return f
}

func fullProbe(wdl uciclient.WDL, baseline int) *File {
	f := probeOf()
	for _, c := range classes {
		f.Positions = append(f.Positions, labelled(c.class, c.fen, SelfPlaySource, wdl, baseline, Minimums[c.class])...)
	}
	return f
}

func score(t *testing.T, f *File, net Evaluator) *Report {
	t.Helper()
	r, err := Score(f, testK, net)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAMissIsThePredictedChanceLessTheExpectedScore(t *testing.T) {
	r := score(t, fullProbe(evenDraw, 0), constant(winning))
	all := &r.tallies[netdata.QueenVsTwoRooks][All]
	wantNet := WinChance(testK, winning) - 0.5
	if got := all.mean(&all.signed, Baseline); math.Abs(got) > tolerance {
		t.Errorf("a stored even score on a sure draw misses by %g, want 0", got)
	}
	if got := all.mean(&all.signed, Net); math.Abs(got-wantNet) > tolerance {
		t.Errorf("the net misses by %g, want %g", got, wantNet)
	}
	if got := all.gap(); math.Abs(got-wantNet) > tolerance {
		t.Errorf("gap %g, want %g", got, wantNet)
	}
}

func TestTheBaselineIsTheStoredScoreWhateverTheNet(t *testing.T) {
	stored := WinChance(testK, leaningScore) - 0.75
	for _, net := range []int{-winning, 0, winning} {
		r := score(t, fullProbe(leaning, leaningScore), constant(net))
		all := &r.tallies[netdata.ExchangeForAPawn][All]
		if got := all.mean(&all.signed, Baseline); math.Abs(got-stored) > tolerance {
			t.Errorf("with a net scoring %d the baseline misses by %g, want its stored score's %g", net, got, stored)
		}
	}
}

func TestScoreRefusesAnUnlabelledFileAndOneLabelledByAnotherEvaluation(t *testing.T) {
	unlabelledFile := unlabelled(1)
	if _, err := Score(&unlabelledFile, testK, constant(0)); !errors.Is(err, ErrUnlabelled) {
		t.Errorf("an unlabelled file gave %v, want %v", err, ErrUnlabelled)
	}
	other := fullProbe(evenDraw, 0)
	other.Evaluation = "another"
	if _, err := Score(other, testK, constant(0)); !errors.Is(err, ErrNotBaseline) {
		t.Errorf("another evaluation's file gave %v, want %v", err, ErrNotBaseline)
	}
}

func TestOneSigmoidWithTheBaselinesKTurnsScoresIntoChances(t *testing.T) {
	if got := WinChance(testK, 0); got != 0.5 {
		t.Errorf("an even score gives %g, want 0.5", got)
	}
	if got := WinChance(testK, 145) + WinChance(testK, -145); math.Abs(got-1) > tolerance {
		t.Errorf("a score and its negation give chances summing to %g, want 1", got)
	}
}

func TestOnlyPositionsTheEngineScoresFromATenthToNineTenthsAreKept(t *testing.T) {
	for _, c := range []struct {
		wdl  uciclient.WDL
		kept bool
	}{
		{uciclient.WDL{Draw: 199, Loss: 801}, false},
		{uciclient.WDL{Draw: 200, Loss: 800}, true},
		{uciclient.WDL{Win: 100, Loss: 900}, true},
		{uciclient.WDL{Win: 800, Draw: 200}, true},
		{uciclient.WDL{Win: 801, Draw: 199}, false},
		{sureWin, false},
		{evenDraw, true},
	} {
		if got := !decided(c.wdl); got != c.kept {
			t.Errorf("%+v: kept %v, want %v", c.wdl, got, c.kept)
		}
	}
}

func TestTheFilterRunsBeforeTheCapWhichTakesTheFirstInFileOrder(t *testing.T) {
	f := probeOf(
		labelled(netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, SelfPlaySource, sureWin, 0, decidedCount),
		labelled(netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, SelfPlaySource, leaning, 0, MaxPerClass-extra),
		labelled(netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, testSource, leaning, 0, 2*extra),
	)
	r := score(t, f, constant(0))
	want := selection{
		candidates: decidedCount + MaxPerClass + extra, dropped: decidedCount, capped: extra, kept: MaxPerClass,
	}
	if got := r.selections[netdata.QueenVsTwoRooks]; got != want {
		t.Fatalf("selected %+v, want %+v", got, want)
	}
	sources := r.sources[netdata.QueenVsTwoRooks]
	self, other := sources[SelfPlaySource], sources[testSource]
	if self.kept != MaxPerClass-extra || other.kept != extra {
		t.Fatalf("kept %d from self-play and %d from %s, want %d and %d", self.kept, other.kept, testSource,
			MaxPerClass-extra, extra)
	}
}

func TestTheMinimumCountsOnlyTheKeptPositions(t *testing.T) {
	f := fullProbe(leaning, 0)
	f.Positions = append(f.Positions,
		labelled(netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, testSource, sureWin, 0, decidedCount)...)
	f.Positions = f.Positions[1:]
	r := score(t, f, constant(0))
	if r.Gate(netdata.QueenVsTwoRooks) != TooFew || r.Passes() {
		t.Fatalf("an imbalance one kept position short of its minimum gave %v", r.Gate(netdata.QueenVsTwoRooks))
	}
	if r.Gate(netdata.QueenVsThreeMinors) != Passes {
		t.Fatalf("an imbalance at its minimum gave %v", r.Gate(netdata.QueenVsThreeMinors))
	}
}

func TestTheGateBlocksANetWorseByMoreThanTheMaxGap(t *testing.T) {
	worse := score(t, fullProbe(evenDraw, 0), constant(winning))
	if worse.Gate(netdata.ExchangeForAPawn) != Worse || worse.Passes() {
		t.Fatalf("a net that calls every draw a win gave %v", worse.Gate(netdata.ExchangeForAPawn))
	}
	better := score(t, fullProbe(leaning, 0), constant(leaningScore))
	if !better.Passes() {
		t.Fatalf("a net closer than the baseline failed:\n%s", better.Text())
	}
}

func TestQueensOnAndOffAreReportedApartOnlyWhereTheyAreSplit(t *testing.T) {
	f := fullProbe(leaning, 0)
	f.Positions = append(f.Positions,
		labelled(netdata.RookVsBishopAndKnight, rookVsMinorsQueens, testSource, leaning, 0, 3)...)
	r := score(t, f, constant(0))
	tallies := &r.tallies[netdata.RookVsBishopAndKnight]
	if tallies[All].positions != Minimums[netdata.RookVsBishopAndKnight]+3 || tallies[QueensOn].positions != 3 {
		t.Fatalf("all %d, queens on %d", tallies[All].positions, tallies[QueensOn].positions)
	}
	text := r.Text()
	for _, want := range []string{
		"expected 100 to 900 per mille\n",
		"baseline " + BaselineEvaluation + "\n",
		"rook-vs-bishop-and-knight queens-on positions 3 ",
		"rook-vs-bishop-and-knight queens-off positions 200 ",
		"exchange-for-a-pawn queens-off positions 200 ",
		"rook-vs-bishop-and-knight candidates 203 dropped 0 capped 0 kept 203\n",
		"rook-vs-bishop-and-knight source gauntlet candidates 3 kept 3\n",
		"rook-vs-bishop-and-knight source self-play candidates 200 kept 200\n",
		"queen-vs-three-minors minimum 100 gate pass\n",
		"gate pass\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "queen-vs-two-rooks queens-on") {
		t.Errorf("the queen against two rooks is split by queens:\n%s", text)
	}
}
