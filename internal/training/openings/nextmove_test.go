package openings

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const scandinavian = "rnbqkbnr/ppp1pppp/8/3p4/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2"

func TestASampledMoveIsTheBestOrWithinTheMarginOfIt(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := position(t, scandinavian)
	best := a.search(&p, testCandidateNodes).Best
	bar := a.scoreAfter(&p, best, testCandidateNodes) - testMargin
	for seed := range uint64(8) {
		source := chess.SplitMix(seed)
		m, ok := a.sampledMove(&p, testMargin, testCandidateNodes, &source)
		if !ok {
			t.Fatalf("seed %d: no move from %q", seed, scandinavian)
		}
		if score := a.scoreAfter(&p, m, testCandidateNodes); m != best && score < bar {
			t.Errorf("seed %d: %v scores %d, below the bar %d", seed, m, score, bar)
		}
	}
}

func TestAMarginOfZeroSamplesOnlyMovesAsGoodAsTheBest(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := position(t, scandinavian)
	best := a.search(&p, testCandidateNodes).Best
	top := a.scoreAfter(&p, best, testCandidateNodes)
	source := chess.SplitMix(testSeed)
	m, _ := a.sampledMove(&p, 0, testCandidateNodes, &source)
	if score := a.scoreAfter(&p, m, testCandidateNodes); score < top {
		t.Fatalf("%v scores %d, below the best %v at %d", m, score, best, top)
	}
}

func TestASampledMoveLeavesThePositionAlone(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := position(t, scandinavian)
	before, key := p.FEN(), p.Key()
	source := chess.SplitMix(testSeed)
	a.sampledMove(&p, testMargin, testCandidateNodes, &source)
	if p.FEN() != before || p.Key() != key {
		t.Fatalf("%q became %q", before, p.FEN())
	}
}

func TestAMatedSideHasNoSampledMove(t *testing.T) {
	p := position(t, foolsMate)
	source := chess.SplitMix(testSeed)
	if m, ok := newAnalyst(draftHashMB).sampledMove(&p, testMargin, testCandidateNodes, &source); ok {
		t.Fatalf("a mated side has the move %v", m)
	}
}

func TestSampledCandidatesMakeAnotherBookOfAcceptedLines(t *testing.T) {
	const lines = 2
	sampled := testRecipe
	sampled.CandidateNodes = testCandidateNodes
	one, two := makeLines(t, sampled, lines, 1), makeLines(t, sampled, lines, testWorkers)
	if !slices.Equal(one, two) {
		t.Fatalf("one worker made %q, two made %q", one, two)
	}
	if slices.Equal(one, makeLines(t, testRecipe, lines, testWorkers)) {
		t.Errorf("sampled candidates made the same book as every move searched: %q", one)
	}
	a := newAnalyst(draftHashMB)
	for _, l := range one {
		moves, err := parseLine(l.UCI)
		if err != nil {
			t.Fatal(err)
		}
		p := finalPosition(moves)
		if verdict, score := a.judge(&p, testFinalNodes); verdict != Accepted {
			t.Errorf("%q is judged %q at %d", l.UCI, verdict, score)
		}
	}
}
