package imbalance

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	decidedEvery = 4
	smallBatch   = 1
	largeBatch   = 7
	fewGames     = 3
)

var (
	keptWDL    = uciclient.WDL{Win: 300, Draw: 500, Loss: 200}
	decidedWDL = uciclient.WDL{Win: 1000}
)

func untrained(*board.Position) bool { return false }

func labelledProbe(t *testing.T, class netdata.Imbalance, fen string, kept int) *File {
	t.Helper()
	f := &File{Evaluation: BaselineEvaluation}
	for range kept {
		f.Positions = append(f.Positions, Position{Class: class, Source: SelfPlaySource, FEN: fen, WDL: keptWDL})
	}
	return f
}

func newTestTopUp(t *testing.T, f *File) *TopUp {
	t.Helper()
	top, err := NewTopUp(f)
	if err != nil {
		t.Fatal(err)
	}
	return top
}

func addWalks(t *testing.T, top *TopUp, fen string, games int, trained func(*board.Position) bool) {
	t.Helper()
	for seed := range uint64(games) {
		start, moves := quietWalk(t, fen, seed)
		if err := top.AddPGN(testSource, pgnOf(&start, moves), trained); err != nil {
			t.Fatal(err)
		}
	}
}

func labelEveryBatch(top *TopUp, size int) {
	labelled := 0
	for batch := top.Next(size); len(batch.Positions) > 0; batch = top.Next(size) {
		for i := range batch.Positions {
			batch.Positions[i].WDL = keptWDL
			if labelled%decidedEvery == decidedEvery-1 {
				batch.Positions[i].WDL = decidedWDL
			}
			labelled++
		}
		top.Take(&batch)
	}
}

func TestATopUpTakesThePositionWhereAPGNGameReachesAShortImbalance(t *testing.T) {
	start, moves := quietWalk(t, queenVsTwoRooksFEN, 1)
	top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsThreeMinors, queenVsThreeMinorsFEN, 0))
	if err := top.AddPGN(testSource, pgnOf(&start, moves), untrained); err != nil {
		t.Fatal(err)
	}
	ply := netdata.ReachedImbalances(&start, moves)[netdata.QueenVsTwoRooks]
	if ply == netdata.NoPly {
		t.Fatal("the walk never reaches the queen against two rooks")
	}
	want := positionAt(&start, moves, ply)
	got := top.Next(largeBatch).Positions
	if len(got) != 1 || got[0] != (Position{Class: netdata.QueenVsTwoRooks, Source: testSource, FEN: want.FEN()}) {
		t.Fatalf("took %+v, want only the position at ply %d, %s", got, ply, want.FEN())
	}
}

func TestATopUpTakesNothingForAnImbalanceAtItsMinimum(t *testing.T) {
	minimum := Minimums[netdata.QueenVsTwoRooks]
	top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, minimum))
	addWalks(t, top, queenVsTwoRooksFEN, fewGames, untrained)
	if got := top.Next(largeBatch).Positions; len(got) != 0 {
		t.Fatalf("an imbalance at its minimum took %+v", got)
	}
}

func TestATopUpRefusesAPositionOfTheTrainingSet(t *testing.T) {
	open := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, 0))
	addWalks(t, open, queenVsTwoRooksFEN, fewGames, untrained)
	top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, 0))
	addWalks(t, top, queenVsTwoRooksFEN, fewGames, func(*board.Position) bool { return true })
	if len(open.pending) == 0 || len(top.pending) != 0 {
		t.Fatalf("%d candidates outside the training set, %d taken from it", len(open.pending), len(top.pending))
	}
}

func TestATopUpRefusesAPositionTheProbeHolds(t *testing.T) {
	start, moves := quietWalk(t, queenVsTwoRooksFEN, 1)
	reached := positionAt(&start, moves, netdata.ReachedImbalances(&start, moves)[netdata.QueenVsTwoRooks])
	open := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, 0))
	held := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, reached.FEN(), 1))
	for range 2 {
		for _, top := range []*TopUp{open, held} {
			if err := top.AddPGN(testSource, pgnOf(&start, moves), untrained); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(open.pending) != 1 || len(held.pending) != 0 {
		t.Fatalf("one game twice gave %d candidates, and %d when the probe holds its position", len(open.pending),
			len(held.pending))
	}
}

func TestATopUpStopsAtTheMinimumOfKeptPositionsWhateverTheBatch(t *testing.T) {
	minimum := Minimums[netdata.QueenVsThreeMinors]
	var files [2]File
	for i, size := range []int{smallBatch, largeBatch} {
		top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, 0))
		addWalks(t, top, queenVsThreeMinorsFEN, fillGames, untrained)
		labelEveryBatch(top, size)
		files[i] = top.File()
		if !strings.Contains(top.Text(), "queen-vs-three-minors kept-before 0 kept 100 minimum 100 reached\n") {
			t.Fatalf("batch %d did not stop at the minimum:\n%s", size, top.Text())
		}
	}
	if !reflect.DeepEqual(files[0], files[1]) {
		t.Fatal("the batch size changed the topped-up probe")
	}
	report, err := Score(&files[0], testK, func(*board.Position) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	if got := report.selections[netdata.QueenVsThreeMinors].kept; got != minimum {
		t.Fatalf("the probe keeps %d, want the minimum %d", got, minimum)
	}
	last := files[0].Positions[len(files[0].Positions)-1]
	if last.WDL != keptWDL {
		t.Fatalf("the top-up ended on %+v, not on the position that reached the minimum", last)
	}
}

func TestATopUpThatRunsOutOfGamesKeepsEveryCandidateAndStaysShort(t *testing.T) {
	top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsThreeMinors, queenVsThreeMinorsFEN, 0))
	addWalks(t, top, queenVsTwoRooksFEN, fewGames, untrained)
	candidates := len(top.pending)
	labelEveryBatch(top, largeBatch)
	if candidates == 0 || len(top.File().Positions) != candidates {
		t.Fatalf("%d candidates, %d in the probe", candidates, len(top.File().Positions))
	}
	text := top.Text()
	for _, want := range []string{
		"queen-vs-two-rooks kept-before 0 kept ",
		" minimum 200 short\n",
		"queen-vs-two-rooks source gauntlet candidates ",
		"queen-vs-three-minors kept-before 0 kept 0 minimum 100 short\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
}

func TestATopUpNeedsALabelledProbeOfTheBaseline(t *testing.T) {
	if _, err := NewTopUp(&File{}); !errors.Is(err, ErrUnlabelled) {
		t.Errorf("an unlabelled probe: %v", err)
	}
	if _, err := NewTopUp(&File{Evaluation: "other"}); !errors.Is(err, ErrNotBaseline) {
		t.Errorf("another evaluation's probe: %v", err)
	}
}

func TestAPGNSourceMustBeOneWord(t *testing.T) {
	for _, source := range []string{"", "two words", "tab\there"} {
		top := newTestTopUp(t, labelledProbe(t, netdata.QueenVsTwoRooks, queenVsTwoRooksFEN, 0))
		if err := top.AddPGN(source, "", untrained); err == nil {
			t.Errorf("source %q was accepted", source)
		}
	}
}
