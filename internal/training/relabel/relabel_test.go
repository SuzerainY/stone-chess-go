package relabel

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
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
	played = sync.OnceValue(func() []selfplay.Game {
		r := testRecipe
		return selfplay.PlayChunk(&r, nil, 0, 4)[:40]
	})
	selected = sync.OnceValues(func() ([]Item, error) {
		r := testRecipe
		games := played()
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
	refused := counts.Verdicts[netdata.Cut] + counts.Verdicts[netdata.MateScore] +
		counts.Verdicts[netdata.BeyondScoreLimit]
	if counts.Verdicts[netdata.Cut] == 0 {
		t.Fatal("a hard limit one node above the soft one cut no search")
	}
	if counts.Searched != len(items) || len(pairs) != counts.Verdicts[netdata.Passed] ||
		len(pairs)+refused != len(items) {
		t.Fatalf("of %d positions kept %d and refused %d (%+v)", len(items), len(pairs), refused, counts.Verdicts)
	}
}

func TestRelabelGivesTheSamePairsForAnyNumberOfWorkers(t *testing.T) {
	one, _ := relabelled(t, deeperNodes, deeperSoftNodes, 1)
	four, _ := relabelled(t, deeperNodes, deeperSoftNodes, 4)
	if !slices.Equal(one, four) {
		t.Fatal("one worker and four relabelled differently")
	}
}

func TestResultsAreTheSearchesWhosePassingScoresRelabelKeeps(t *testing.T) {
	items := itemsOf(t)
	pairs, _ := relabelled(t, deeperNodes, deeperSoftNodes, 3)
	r := testRecipe
	rl, err := New(&r, deeperNodes, deeperSoftNodes, 2)
	if err != nil {
		t.Fatal(err)
	}
	results := rl.Results(items)
	if len(results) != len(items) {
		t.Fatalf("%d results for %d items", len(results), len(items))
	}
	var passing []pair
	for i := range results {
		if netdata.LabelVerdict(results[i].Score, results[i].Interrupted) == netdata.Passed && results[i].Nodes > 0 {
			relabelled := items[i].Board
			relabelled.Score = int16(results[i].Score)
			passing = append(passing, pair{items[i].Board, relabelled})
		}
	}
	if len(passing) == 0 || !slices.Equal(passing, pairs) {
		t.Fatalf("%d passing results are not the %d pairs Relabel kept", len(passing), len(pairs))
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
