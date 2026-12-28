package relabel

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
)

const (
	sampleSeed    = 7
	sampleOneIn   = 24
	sampleIndices = 240_000
	sampleSpread  = 600
)

var probed = sync.OnceValues(func() ([]Probe, error) {
	r := testRecipe
	games := played()
	s, err := netdata.NewSelector(&r)
	if err != nil {
		return nil, err
	}
	var probes []Probe
	for i := range games {
		g := &games[i]
		s.Select(g, func(rec *netdata.Record) {
			probes = append(probes, Probe{Position: *rec.Position, Label: rec.Label, Move: g.Moves[rec.Ply]})
		})
	}
	return probes, nil
})

func probesOf(t *testing.T) []Probe {
	t.Helper()
	probes, err := probed()
	if err != nil {
		t.Fatal(err)
	}
	if len(probes) == 0 {
		t.Fatal("the test run selected no positions")
	}
	return slices.Clone(probes)
}

func signalsOfProbes(t *testing.T, probes []Probe, workers int) ([]Signals, error) {
	t.Helper()
	r := testRecipe
	pr, err := NewProber(&r, workers)
	if err != nil {
		t.Fatal(err)
	}
	signals, err := pr.Probe(probes)
	return slices.Clone(signals), err
}

func TestProbingAtTheRunsOwnLimitsReproducesEveryLabelAndMove(t *testing.T) {
	probes := probesOf(t)
	signals, err := signalsOfProbes(t, probes, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range signals {
		want := Step{Depth: probes[i].Label.Depth, Score: probes[i].Label.Score, Best: probes[i].Move}
		if s.Last != want {
			t.Fatalf("probe %d: last step %+v, want the run's %+v", i, s.Last, want)
		}
	}
}

func TestProbingRefusesALabelOrMoveItCannotReproduce(t *testing.T) {
	changes := map[string]func(*Probe){
		"score": func(p *Probe) { p.Label.Score++ },
		"depth": func(p *Probe) { p.Label.Depth++ },
		"cut":   func(p *Probe) { p.Label.Cut = !p.Label.Cut },
		"move":  func(p *Probe) { p.Move = anotherMove(t, p) },
	}
	for name, change := range changes {
		probes := probesOf(t)[:2]
		change(&probes[0])
		if _, err := signalsOfProbes(t, probes, 2); !errors.Is(err, ErrNotReproduced) {
			t.Fatalf("a changed %s: got %v, want %v", name, err, ErrNotReproduced)
		}
	}
}

func anotherMove(t *testing.T, p *Probe) chess.Move {
	t.Helper()
	var legal board.MoveList
	p.Position.GenerateLegal(&legal)
	for _, m := range legal.Moves() {
		if m != p.Move {
			return m
		}
	}
	t.Fatalf("%s has no move but the game's", p.Position.FEN())
	return p.Move
}

func everyDepth(p *Probe) ([]search.Info, search.Result) {
	var infos []search.Info
	searcher := search.NewSearcher(func(info search.Info) {
		infos = append(infos, search.Info{Depth: info.Depth, Score: info.Score, PV: slices.Clone(info.PV)})
	}, time.Now, testRecipe.HashMB)
	position := p.Position
	limits := search.Limits{Depth: search.MaxPly, Nodes: testRecipe.Nodes, SoftNodes: testRecipe.SoftNodes}
	return infos, searcher.Search(&position, &limits)
}

func TestThePreviousStepIsTheDepthCompletedBeforeTheLast(t *testing.T) {
	probes := probesOf(t)
	signals, err := signalsOfProbes(t, probes, 3)
	if err != nil {
		t.Fatal(err)
	}
	changed := 0
	for i := range probes {
		infos, _ := everyDepth(&probes[i])
		want := Step{}
		if n := len(infos); n > 1 {
			want = Step{Depth: infos[n-2].Depth, Score: infos[n-2].Score, Best: infos[n-2].PV[0]}
		}
		if signals[i].Previous != want {
			t.Fatalf("probe %d: previous step %+v, want %+v", i, signals[i].Previous, want)
		}
		changed += indicator(want.Best != signals[i].Last.Best || want.Score != signals[i].Last.Score)
	}
	if changed == 0 {
		t.Fatal("no probe's last two depths differ, so the test cannot tell them apart")
	}
}

func TestTheSignalsCountTheNodesTheRunsOwnSearchUsed(t *testing.T) {
	probes := probesOf(t)
	signals, err := signalsOfProbes(t, probes, 3)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[uint64]bool{}
	for i := range probes {
		_, result := everyDepth(&probes[i])
		if signals[i].Nodes != result.Nodes || result.Nodes == 0 {
			t.Fatalf("probe %d: %d nodes, a search at the run's limits used %d", i, signals[i].Nodes, result.Nodes)
		}
		counts[result.Nodes] = true
	}
	if len(counts) < 2 {
		t.Fatalf("every probe used the same number of nodes, %v, so the count cannot be told from a limit", counts)
	}
}

func TestProbingGivesTheSameSignalsForAnyNumberOfWorkers(t *testing.T) {
	one, err := signalsOfProbes(t, probesOf(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	four, err := signalsOfProbes(t, probesOf(t), 4)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(one, four) {
		t.Fatal("one worker and four probed differently")
	}
}

func TestTheSignalsDescribeTheBoard(t *testing.T) {
	cases := []struct {
		fen        string
		legal, men int
	}{
		{"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 20, 32},
		{"k7/8/1K6/8/8/8/8/R7 b - - 0 1", 1, 3},
		{"8/8/8/4k3/8/8/2R5/4K3 w - - 0 1", 19, 3},
	}
	for _, c := range cases {
		p, err := board.ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		s := signalsOf(&p, &depthLog{}, 0)
		if s.LegalMoves != c.legal || s.Men != c.men || s.Static != eval.Evaluate(&p) {
			t.Fatalf("%s: %+v, want %d legal moves, %d men and static %d", c.fen, s, c.legal, c.men, eval.Evaluate(&p))
		}
	}
}

func TestTheSampleDrawsAboutOneInNAndCountsWhatItDraws(t *testing.T) {
	drawn := 0
	for index := range sampleIndices {
		drawn += indicator(Sampled(sampleSeed, index, sampleOneIn))
	}
	if want := sampleIndices / sampleOneIn; drawn < want-sampleSpread || drawn > want+sampleSpread {
		t.Fatalf("drew %d of %d, want about %d", drawn, sampleIndices, want)
	}
	if got := SampleCount(sampleSeed, sampleIndices, sampleOneIn); got != drawn {
		t.Fatalf("SampleCount gives %d, want the %d drawn", got, drawn)
	}
	if SampleCount(sampleSeed, sampleIndices, 1) != sampleIndices {
		t.Fatal("one in one does not draw every index")
	}
}

func TestTheSeedChoosesTheSample(t *testing.T) {
	for index := range sampleIndices {
		if Sampled(sampleSeed, index, sampleOneIn) != Sampled(sampleSeed+1, index, sampleOneIn) {
			return
		}
	}
	t.Fatal("two seeds drew the same sample")
}

func TestNewProberRefusesAnUnlabelledRun(t *testing.T) {
	r := testRecipe
	r.SoftNodes = 0
	if _, err := NewProber(&r, 1); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("got %v, want %v", err, ErrUnlabelled)
	}
}
