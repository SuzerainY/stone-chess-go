package labelreplay

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	planGames    = 200
	planLabels   = 100
	cutEvery     = 10
	planWant     = 1_000
	planWantCut  = 200
	wantSlack    = 150
	wantCutSlack = 60
)

func syntheticGames() []selfplay.Game {
	games := make([]selfplay.Game, planGames)
	for i := range games {
		labels := make([]selfplay.Label, planLabels)
		for j := range labels {
			labels[j].Cut = j%cutEvery == 0
		}
		games[i] = selfplay.Game{Number: uint64(i), Moves: make([]chess.Move, planLabels+8), Labels: labels}
	}
	return games
}

type drawn struct {
	game, label  int
	uniform, cut bool
}

func drawsOf(pl *Plan, games []selfplay.Game) []drawn {
	for i := range games {
		pl.Count(&games[i])
	}
	var out []drawn
	for i := range games {
		for j := range games[i].Labels {
			if uniform, cut := pl.draws(&games[i], j); uniform || cut {
				out = append(out, drawn{i, j, uniform, cut})
			}
		}
	}
	return out
}

func TestThePlanDrawsAboutWantLabelsAndOnlyCutOnesForTheCutSample(t *testing.T) {
	games := syntheticGames()
	uniform, cut := 0, 0
	for _, d := range drawsOf(NewPlan(1, planWant, planWantCut), games) {
		uniform += indicator(d.uniform)
		cut += indicator(d.cut)
		if d.cut && !games[d.game].Labels[d.label].Cut {
			t.Fatalf("game %d label %d drawn as cut, but the cap did not cut it", d.game, d.label)
		}
	}
	if uniform < planWant-wantSlack || uniform > planWant+wantSlack {
		t.Errorf("%d labels drawn, want about %d", uniform, planWant)
	}
	if cut < planWantCut-wantCutSlack || cut > planWantCut+wantCutSlack {
		t.Errorf("%d cut labels drawn, want about %d", cut, planWantCut)
	}
}

func TestTheSampleIsAPureFunctionOfTheRunAndTheSeed(t *testing.T) {
	first := drawsOf(NewPlan(1, planWant, planWantCut), syntheticGames())
	again := drawsOf(NewPlan(1, planWant, planWantCut), syntheticGames())
	other := drawsOf(NewPlan(2, planWant, planWantCut), syntheticGames())
	if !slices.Equal(first, again) || slices.Equal(first, other) {
		t.Fatal("one seed drew two samples, or two seeds drew one")
	}
}

func TestAParentAndItsBranchDrawApart(t *testing.T) {
	games := syntheticGames()[:1]
	branch := games[0]
	branch.Kind, branch.Fork = startkinds.Attacking, selfplay.FirstForkPly
	parent := drawsOf(NewPlan(1, planLabels/2, 0), games)
	ofBranch := drawsOf(NewPlan(1, planLabels/2, 0), []selfplay.Game{branch})
	if slices.Equal(parent, ofBranch) {
		t.Fatal("a parent and its branch drew the same labels")
	}
}

func TestAGameMateCountsWithinTheHorizonByWhoDeliversIt(t *testing.T) {
	for _, c := range []struct {
		ending    selfplay.Ending
		pliesLeft int
		want      side
	}{
		{selfplay.Checkmate, 1, moverMates},
		{selfplay.Checkmate, 2, moverMated},
		{selfplay.Checkmate, MateHorizon - 1, moverMates},
		{selfplay.Checkmate, MateHorizon, moverMated},
		{selfplay.Checkmate, MateHorizon + 1, noMate},
		{selfplay.Repetition, 1, noMate},
	} {
		if got := gameMateFrom(c.ending, c.pliesLeft); got != c.want {
			t.Errorf("%v with %d plies left: %d, want %d", c.ending, c.pliesLeft, got, c.want)
		}
	}
}

func TestAFinishedDepthIsComparedWithTheCutOne(t *testing.T) {
	e2e4 := chess.NewMove(chess.E2, chess.E4, chess.Normal)
	d2d4 := chess.NewMove(chess.D2, chess.D4, chess.Normal)
	cut := search.Result{Best: e2e4, Score: 10}
	for _, c := range []struct {
		done search.Result
		want outcome
	}{
		{search.Result{Best: e2e4, Score: 10 + MovedScore, Nodes: 7}, outcome{finished: true, finishNodes: 7}},
		{search.Result{Best: e2e4, Score: 10 - MovedScore - 1}, outcome{finished: true, moved: true}},
		{search.Result{Best: d2d4, Score: 10, Interrupted: true}, outcome{changed: true}},
		{
			search.Result{Best: e2e4, Score: -search.MateBound},
			outcome{finished: true, moved: true, searchMate: moverMated},
		},
	} {
		var got outcome
		got.compare(&cut, &c.done)
		if got != c.want {
			t.Errorf("%+v: %+v, want %+v", c.done, got, c.want)
		}
	}
}

func TestAMateScoreNamesWhoMates(t *testing.T) {
	for score, want := range map[int]side{
		search.MateBound: moverMates, -search.MateBound: moverMated, search.MateBound - 1: noMate, 0: noMate,
	} {
		if got := mateIn(score); got != want {
			t.Errorf("score %d: %d, want %d", score, got, want)
		}
	}
}
