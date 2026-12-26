package imbalance

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

const (
	testK              = 1 / 144.5
	rookVsMinorsFEN    = "2b1k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1"
	rookVsMinorsQueens = "2bqk1n1/ppp5/8/8/8/8/PPP5/R2QK3 w - - 0 1"
	exchangeFEN        = "4kn2/pppp4/8/8/8/8/PPP5/R3K3 w - - 0 1"
	tolerance          = 1e-9
	winning            = 2000
)

var (
	sureWin  = uciclient.WDL{Win: 1000}
	evenDraw = uciclient.WDL{Draw: 1000}
)

func constant(score int) Evaluator {
	return func(*board.Position) int { return score }
}

func labelled(class netdata.Imbalance, fen, source string, wdl uciclient.WDL, count int) []Position {
	positions := make([]Position, count)
	for i := range positions {
		positions[i] = Position{Class: class, Source: source, FEN: fen, WDL: wdl, Labelled: true}
	}
	return positions
}

func fullProbe(wdl uciclient.WDL) []Position {
	var positions []Position
	for _, c := range []struct {
		class netdata.Imbalance
		fen   string
	}{
		{netdata.QueenVsTwoRooks, queenVsTwoRooksFEN},
		{netdata.RookVsBishopAndKnight, rookVsMinorsFEN},
		{netdata.ExchangeForAPawn, exchangeFEN},
		{netdata.QueenVsThreeMinors, queenVsThreeMinorsFEN},
	} {
		positions = append(positions, labelled(c.class, c.fen, SelfPlaySource, wdl, Minimums[c.class])...)
	}
	return positions
}

func score(t *testing.T, positions []Position, baseline, net Evaluator) *Report {
	t.Helper()
	r, err := Score(positions, testK, &[NumJudges]Evaluator{Baseline: baseline, Net: net})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAMissIsThePredictedChanceLessTheExpectedScore(t *testing.T) {
	r := score(t, fullProbe(evenDraw), constant(0), constant(winning))
	all := &r.tallies[netdata.QueenVsTwoRooks][All]
	wantNet := WinChance(testK, winning) - 0.5
	if got := all.mean(&all.signed, Baseline); math.Abs(got) > tolerance {
		t.Errorf("an even score on a sure draw misses by %g, want 0", got)
	}
	if got := all.mean(&all.signed, Net); math.Abs(got-wantNet) > tolerance {
		t.Errorf("the net misses by %g, want %g", got, wantNet)
	}
	if got := all.gap(); math.Abs(got-wantNet) > tolerance {
		t.Errorf("gap %g, want %g", got, wantNet)
	}
}

func TestOneSigmoidWithTheBaselinesKTurnsScoresIntoChances(t *testing.T) {
	if got := WinChance(testK, 0); got != 0.5 {
		t.Errorf("an even score gives %g, want 0.5", got)
	}
	if got, want := WinChance(testK, 145)+WinChance(testK, -145), 1.0; math.Abs(got-want) > tolerance {
		t.Errorf("a score and its negation give chances summing to %g, want 1", got)
	}
}

func TestTheGateBlocksANetWorseByMoreThanTheMaxGap(t *testing.T) {
	worse := score(t, fullProbe(evenDraw), constant(0), constant(winning))
	if worse.Gate(netdata.ExchangeForAPawn) != Worse || worse.Passes() {
		t.Fatalf("a net that calls every draw a win gave %v", worse.Gate(netdata.ExchangeForAPawn))
	}
	better := score(t, fullProbe(sureWin), constant(0), constant(winning))
	if !better.Passes() {
		t.Fatalf("a net closer than the baseline failed:\n%s", better.Text())
	}
}

func TestTheGateBlocksAnImbalanceShortOfItsMinimum(t *testing.T) {
	positions := fullProbe(sureWin)
	r := score(t, positions[1:], constant(0), constant(winning))
	if r.Gate(netdata.QueenVsTwoRooks) != TooFew || r.Passes() {
		t.Fatalf("an imbalance one short of its minimum gave %v", r.Gate(netdata.QueenVsTwoRooks))
	}
}

func TestQueensOnAndOffAreReportedApartOnlyWhereTheyAreSplit(t *testing.T) {
	positions := append(fullProbe(sureWin),
		labelled(netdata.RookVsBishopAndKnight, rookVsMinorsQueens, testSource, sureWin, 3)...)
	r := score(t, positions, constant(0), constant(0))
	tallies := &r.tallies[netdata.RookVsBishopAndKnight]
	if tallies[All].positions != Minimums[netdata.RookVsBishopAndKnight]+3 || tallies[QueensOn].positions != 3 {
		t.Fatalf("all %d, queens on %d", tallies[All].positions, tallies[QueensOn].positions)
	}
	text := r.Text()
	for _, want := range []string{
		"rook-vs-bishop-and-knight queens-on positions 3 ",
		"rook-vs-bishop-and-knight queens-off positions 200 ",
		"exchange-for-a-pawn queens-off positions 200 ",
		"rook-vs-bishop-and-knight source gauntlet 3\n",
		"rook-vs-bishop-and-knight source self-play 200\n",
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

func TestScoreRefusesAnUnlabelledPosition(t *testing.T) {
	_, err := Score(unlabelled(1), testK, &[NumJudges]Evaluator{constant(0), constant(0)})
	if !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("got %v, want %v", err, ErrUnlabelled)
	}
}
