package labelreplay

import (
	"errors"
	"sync"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const replayedGames = 40

var (
	testRecipe = selfplay.Recipe{
		Seed: 1, Nodes: 300, SoftNodes: 60, StartNodes: 60, StartMaxScore: 300,
		RandomPlies: selfplay.PlyRange{Min: 8, Max: 8}, PlyCap: 40, HashMB: 1,
	}
	playedGames = sync.OnceValue(func() []selfplay.Game {
		r := testRecipe
		return selfplay.PlayChunk(&r, nil, 0, 4)[:replayedGames]
	})
)

func replayerOf(t *testing.T, games []selfplay.Game, workers int) (*Plan, *Replayer) {
	t.Helper()
	r := testRecipe
	plan := NewPlan(1, 0, 0)
	for i := range games {
		plan.Count(&games[i])
	}
	plan.Want, plan.WantCut = plan.Labels, plan.Cut
	a, err := NewReplayer(&r, plan, workers)
	if err != nil {
		t.Fatal(err)
	}
	return plan, a
}

func replayOf(t *testing.T, games []selfplay.Game, workers int) (*Plan, *Replayer, error) {
	t.Helper()
	plan, a := replayerOf(t, games, workers)
	err := a.Replay(games)
	return plan, a, err
}

func TestADepthTheFinishingCapAlsoCutsIsNotFinished(t *testing.T) {
	_, a := replayerOf(t, playedGames(), 3)
	a.finish.Nodes = a.label.Nodes
	if err := a.Replay(playedGames()); err != nil {
		t.Fatal(err)
	}
	if a.Report.Cut == 0 || a.Report.Finished != 0 {
		t.Fatalf("%d of %d cut labels finished under the labels' own cap, want none", a.Report.Finished, a.Report.Cut)
	}
}

func TestEveryLabelOfARunIsReproducedAndSampled(t *testing.T) {
	plan, a, err := replayOf(t, playedGames(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Cut == 0 || a.Report.Sampled != plan.Labels || a.Report.Cut != plan.Cut {
		t.Fatalf("%d of %d labels and %d of %d cut ones replayed, want all and some cut",
			a.Report.Sampled, plan.Labels, a.Report.Cut, plan.Cut)
	}
	if a.Report.Finished == 0 {
		t.Fatal("no cut label's depth finished")
	}
}

func TestTheReportIsTheSameForAnyNumberOfWorkers(t *testing.T) {
	_, one, err := replayOf(t, playedGames(), 1)
	if err != nil {
		t.Fatal(err)
	}
	_, four, err := replayOf(t, playedGames(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if one.Report.Text() != four.Report.Text() {
		t.Fatalf("1 worker:\n%s\n4 workers:\n%s", one.Report.Text(), four.Report.Text())
	}
}

func TestALabelItsSearchDoesNotGiveIsRefused(t *testing.T) {
	for name, change := range map[string]func(*selfplay.Label){
		"score": func(l *selfplay.Label) { l.Score++ },
		"depth": func(l *selfplay.Label) { l.Depth++ },
		"cut":   func(l *selfplay.Label) { l.Cut = !l.Cut },
	} {
		games := []selfplay.Game{playedGames()[0]}
		games[0].Labels = append([]selfplay.Label(nil), games[0].Labels...)
		change(&games[0].Labels[len(games[0].Labels)/2])
		if _, _, err := replayOf(t, games, 2); !errors.Is(err, ErrNotReproduced) {
			t.Errorf("another %s: err = %v, want %v", name, err, ErrNotReproduced)
		}
	}
}

func TestAReplayerRefusesARunWithoutLabels(t *testing.T) {
	r := testRecipe
	r.SoftNodes = 0
	if _, err := NewReplayer(&r, NewPlan(1, 0, 0), 1); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("err = %v, want %v", err, ErrUnlabelled)
	}
}

func TestTheReportTextGivesTheSharesOfWhatWasFound(t *testing.T) {
	r := Report{
		Sampled: 3, Nodes: []uint64{100, 400, 250}, Cut: 4, Finished: 2, FinishNodes: 9000, Moved: 1, Changed: 2,
		SearchMates: [numSides]int{moverMated: 1}, GameMates: [numSides]int{moverMates: 1},
	}
	want := "labels 3, mean nodes 250, median nodes 250\n" +
		"cut labels 4, finished 2 within 2000000 nodes, mean nodes to finish 4500\n" +
		"finished: score moved more than 50 cp 1 50.00%, best move changed 2 100.00%, " +
		"mate found by the mover 0 0.00%, against the mover 1 50.00%\n" +
		"game checkmate within 8 plies: by the mover 1 25.00%, of the mover 0 0.00%\n"
	if got := r.Text(); got != want {
		t.Fatalf("text:\n%s\nwant:\n%s", got, want)
	}
}
