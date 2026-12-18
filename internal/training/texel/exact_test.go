package texel

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func TestTheExactLossScoresEachPositionAsEvaluateDoes(t *testing.T) {
	fens, total := []string{italian, rookEnding, pawnRace}, 0.0
	for i, fen := range fens {
		p, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		miss := sigmoid(trueK, float64(eval.Evaluate(&p))*whiteSigns[p.Side()]) - []float64{1, 0, 0.5}[i]
		total += miss * miss
	}
	want := total / float64(len(fens))
	w := eval.CurrentWeights()
	got, err := ExactLoss(strings.NewReader(positionsText), eval.NewTracer(), &w, trueK)
	if err != nil || got != want {
		t.Errorf("exact loss %v, %v, want %v", got, err, want)
	}
}

func TestTheExactLossUsesTheWeightsGiven(t *testing.T) {
	current, doubled := eval.CurrentWeights(), eval.CurrentWeights()
	for k := range eval.NumTuned {
		doubled[k] *= 2
	}
	tr := eval.NewTracer()
	before, err := ExactLoss(strings.NewReader(positionsText), tr, &current, trueK)
	if err != nil {
		t.Fatal(err)
	}
	after, err := ExactLoss(strings.NewReader(positionsText), tr, &doubled, trueK)
	if err != nil || after == before {
		t.Errorf("doubled weights give %v, %v; the current ones %v", after, err, before)
	}
}

func TestTheExactLossRefusesWhatReadSetRefuses(t *testing.T) {
	w := eval.CurrentWeights()
	if _, err := ExactLoss(strings.NewReader(""), eval.NewTracer(), &w, trueK); !errors.Is(err, errEmpty) {
		t.Errorf("no positions: %v, want %v", err, errEmpty)
	}
}
