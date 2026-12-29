package relabel

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	deeperNodes     = 1200
	deeperSoftNodes = 300
)

var (
	testRecipe = selfplay.Recipe{
		Seed: 1, Nodes: 300, SoftNodes: 60, StartNodes: 60, StartMaxScore: 300,
		RandomPlies: selfplay.PlyRange{Min: 8, Max: 8}, PlyCap: 120, HashMB: 1,
	}
	selected = sync.OnceValues(func() ([]Item, error) {
		r := testRecipe
		games := selfplay.PlayChunk(&r, nil, 0, 4)[:40]
		s, err := netdata.NewSelector(&r)
		if err != nil {
			return nil, err
		}
		var items []Item
		for i := range games {
			s.Select(&games[i], func(rec *netdata.Record) { items = append(items, ItemOf(rec)) })
		}
		return items, nil
	})
)

type pair struct {
	original, relabelled netdata.BulletBoard
}

func itemsOf(t *testing.T) []Item {
	t.Helper()
	items, err := selected()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("the test run selected no positions")
	}
	return items
}

func relabelled(t *testing.T, nodes, softNodes uint64, workers int) ([]pair, Counts) {
	t.Helper()
	r := testRecipe
	rl, err := New(&r, nodes, softNodes, workers)
	if err != nil {
		t.Fatal(err)
	}
	var pairs []pair
	rl.Relabel(itemsOf(t), func(original, relabelled *netdata.BulletBoard) {
		pairs = append(pairs, pair{*original, *relabelled})
	})
	return pairs, rl.Counts
}

func TestRelabellingAtTheRunsOwnLimitsGivesBackEveryLabel(t *testing.T) {
	items := itemsOf(t)
	pairs, counts := relabelled(t, testRecipe.Nodes, testRecipe.SoftNodes, 3)
	if len(pairs) != len(items) || counts.Searched != len(items) || counts.Verdicts[netdata.Passed] != len(items) {
		t.Fatalf("kept %d of %d positions (%+v), want all", len(pairs), len(items), counts.Verdicts)
	}
	for i, p := range pairs {
		if p.original != items[i].Board || p.relabelled != p.original {
			t.Fatalf("position %d: relabelled %+v, want its own label %+v", i, p.relabelled, p.original)
		}
	}
}

func TestDeeperLabelsChangeOnlyTheScoresOfTheSamePositionsInOrder(t *testing.T) {
	items := itemsOf(t)
	pairs, _ := relabelled(t, deeperNodes, deeperSoftNodes, 3)
	changed, next := 0, 0
	for _, p := range pairs {
		for next < len(items) && items[next].Board != p.original {
			next++
		}
		if next == len(items) {
			t.Fatal("a kept position is not the next of the items given, in order")
		}
		next++
		moved := p.relabelled
		moved.Score = p.original.Score
		if moved != p.original {
			t.Fatalf("relabelling changed more than the score: %+v, from %+v", p.relabelled, p.original)
		}
		changed += indicator(p.relabelled.Score != p.original.Score)
	}
	if len(pairs) == 0 || changed == 0 {
		t.Fatalf("%d positions kept, %d with a new score; want some of each", len(pairs), changed)
	}
}

func TestAPositionWhoseNewLabelFailsIsLeftOutOfBothAndCounted(t *testing.T) {
	items := itemsOf(t)
	pairs, counts := relabelled(t, testRecipe.SoftNodes+1, testRecipe.SoftNodes, 2)
	refused := counts.Verdicts[netdata.Noisy] + counts.Verdicts[netdata.Cut] + counts.Verdicts[netdata.MateScore] +
		counts.Verdicts[netdata.BeyondScoreLimit]
	if counts.Verdicts[netdata.Cut] == 0 {
		t.Fatal("a hard limit one node above the soft one cut no search")
	}
	if counts.Searched != len(items) || len(pairs) != counts.Verdicts[netdata.Passed] ||
		len(pairs)+refused != len(items) {
		t.Fatalf("of %d positions kept %d and refused %d (%+v)", len(items), len(pairs), refused, counts.Verdicts)
	}
}

func TestANewBestMoveThatCapturesIsLeftOutThoughItsScorePassesTheLabelRules(t *testing.T) {
	hanging, err := board.ParseFEN("4k3/r7/8/3n4/8/8/R7/3QK3 w - - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	r := testRecipe
	rl, err := New(&r, deeperNodes, deeperSoftNodes, 1)
	if err != nil {
		t.Fatal(err)
	}
	kept := 0
	rl.Relabel([]Item{{Position: hanging}}, func(_, _ *netdata.BulletBoard) { kept++ })
	got := rl.results[0]
	if !hanging.IsCapture(got.Best) {
		t.Fatalf("the search's best move %v takes nothing; the test needs one that takes the knight", got.Best)
	}
	quiet := got
	quiet.Best = chess.NewMove(chess.E1, chess.F1, chess.Normal)
	if netdata.SearchVerdict(&hanging, &quiet) != netdata.Passed {
		t.Fatalf("score %d, cut %v fails the label rules, which kept such a position before", got.Score,
			got.Interrupted)
	}
	if kept != 0 || rl.Counts.Verdicts[netdata.Noisy] != 1 {
		t.Errorf("kept %d, counted %d as %v; want it left out and counted", kept,
			rl.Counts.Verdicts[netdata.Noisy], netdata.Noisy)
	}
}

func TestRelabelGivesTheSamePairsForAnyNumberOfWorkers(t *testing.T) {
	one, _ := relabelled(t, deeperNodes, deeperSoftNodes, 1)
	four, _ := relabelled(t, deeperNodes, deeperSoftNodes, 4)
	if !slices.Equal(one, four) {
		t.Fatal("one worker and four relabelled differently")
	}
}

func TestNewRefusesAnUnlabelledRunAndLimitsThatCannotLabel(t *testing.T) {
	unlabelled := testRecipe
	unlabelled.SoftNodes = 0
	if _, err := New(&unlabelled, deeperNodes, deeperSoftNodes, 1); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("an unlabelled run: got %v, want %v", err, ErrUnlabelled)
	}
	r := testRecipe
	for _, limits := range [][2]uint64{{deeperNodes, 0}, {deeperNodes, deeperNodes}, {deeperSoftNodes, deeperNodes}} {
		if _, err := New(&r, limits[0], limits[1], 1); !errors.Is(err, ErrLimits) {
			t.Fatalf("hard %d, soft %d: got %v, want %v", limits[0], limits[1], err, ErrLimits)
		}
	}
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestTheSummaryCountsThePositionsEachRuleLeftOut(t *testing.T) {
	var c Counts
	c.Searched, c.Nodes, c.Depths = 14, 1400, 28
	c.Verdicts[netdata.Passed] = 4
	c.Verdicts[netdata.Noisy] = 1
	c.Verdicts[netdata.MateScore] = 2
	c.Verdicts[netdata.BeyondScoreLimit] = 3
	c.Verdicts[netdata.Cut] = 4
	want := "searched 14, kept 4\n" +
		"left out from both, capture-or-promotion: 1\n" +
		"left out from both, mate-score: 2\n" +
		"left out from both, beyond-score-limit: 3\n" +
		"left out from both, cut: 4\n" +
		"mean nodes 100, mean depth 2.00\n"
	if got := c.Text(); got != want {
		t.Errorf("summary\n%s\nwant\n%s", got, want)
	}
}
