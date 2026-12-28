package regression

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	startFEN    = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	fiftyFEN    = "8/8/8/4kp2/5p1r/5K1p/8/7R b - - 93 116"
	twoSuite    = startEPD + "\n" + fiftyEPD + "\n"
	startEPD    = `rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - bm e4 d4; hmvc 0; fmvn 1; id "start"; tag open;`
	fiftyEPD    = `8/8/8/4kp2/5p1r/5K1p/8/7R b - - am Kd6 Kd5 Rg4 h2; hmvc 93; fmvn 116; id "fifty"; tag fifty;`
	quitStep    = "expect quit\n"
	illegalMove = "e2e5"
)

func TestRunSendsANewGameAndAFixedNodeSearchForEachEntry(t *testing.T) {
	suite := parse(t, twoSuite)
	engine := useFakeEngine(t, fakeHandshake+fakeSearch(startFEN, "d2d4")+fakeSearch(fiftyFEN, "e5d4")+quitStep)
	results, err := Run(t.Context(), engine, suite)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []struct {
		played string
		solved bool
	}{{"d2d4", true}, {"e5d4", true}}
	for i, r := range results {
		if r.played.String() != want[i].played || r.solved() != want[i].solved {
			t.Errorf("entry %d: played %v, solved %v; want %s, %v",
				i, r.played, r.solved(), want[i].played, want[i].solved)
		}
	}
}

func TestRunCountsAListedAvoidMoveAsFailed(t *testing.T) {
	suite := parse(t, fiftyEPD)
	engine := useFakeEngine(t, fakeHandshake+fakeSearch(fiftyFEN, "e5d6")+quitStep)
	results, err := Run(t.Context(), engine, suite)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if results[0].solved() {
		t.Errorf("Kd6 solved an entry that lists it to avoid")
	}
}

func TestRunRejectsABestMoveThatIsNotLegal(t *testing.T) {
	suite := parse(t, startEPD)
	engine := useFakeEngine(t, fakeHandshake+fakeSearch(startFEN, illegalMove)+quitStep)
	if _, err := Run(t.Context(), engine, suite); !errors.Is(err, errEngineMove) {
		t.Errorf("Run with bestmove %s: %v, want errEngineMove", illegalMove, err)
	}
}

func TestRunKeepsTheDepthOfTheLastScoredLine(t *testing.T) {
	suite := parse(t, startEPD)
	info := "send info depth 1 score cp 10 nodes 20 pv d2d4\n" +
		"send info depth 9 score cp 30 nodes 900 pv d2d4\n" +
		"send info depth 10 currmove e2e4 currmovenumber 1\n"
	engine := useFakeEngine(t, fakeHandshake+fakeSearchSending(startFEN, "d2d4", info)+quitStep)
	results, err := Run(t.Context(), engine, suite)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if results[0].depth != 9 {
		t.Errorf("depth %d, want 9 from the last scored line", results[0].depth)
	}
}

func TestRunRejectsAnEngineThatReportsNoDepth(t *testing.T) {
	suite := parse(t, startEPD)
	engine := useFakeEngine(t, fakeHandshake+fakeSearchSending(startFEN, "d2d4", "")+quitStep)
	if _, err := Run(t.Context(), engine, suite); !errors.Is(err, errEngineDepth) {
		t.Errorf("Run with no info line: %v, want errEngineDepth", err)
	}
}

func TestRunReportsAnEngineThatExits(t *testing.T) {
	suite := parse(t, startEPD)
	engine := useFakeEngine(t, fakeHandshake)
	if _, err := Run(t.Context(), engine, suite); !errors.Is(err, uciclient.ErrExited) {
		t.Errorf("Run with an engine that exits: %v, want ErrExited", err)
	}
}

func parse(t *testing.T, text string) []Entry {
	t.Helper()
	suite, err := ParseSuite(text)
	if err != nil {
		t.Fatalf("ParseSuite: %v", err)
	}
	return suite
}
