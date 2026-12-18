package texel

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	italian       = "r1bqk1nr/pppp1ppp/2n5/2b1p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4"
	rookEnding    = "8/5k2/8/3R4/8/2r5/5PK1/8 b - - 3 41"
	pawnRace      = "8/p7/8/8/8/8/6Pk/K7 w - - 0 50"
	truncations   = 3
	positionsText = italian + " 1-0\n" + rookEnding + " 0-1\n" + pawnRace + " 1/2-1/2\n"
)

func readText(t *testing.T, text string) *Set {
	t.Helper()
	s, err := ReadSet(strings.NewReader(text), eval.NewTracer())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEachLineGivesItsPositionsScoreAndItsGamesResult(t *testing.T) {
	s := readText(t, positionsText)
	start := eval.CurrentWeights()
	p := ParamsOf(&start)
	for i, fen := range []string{italian, rookEnding, pawnRace} {
		position, err := board.ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		white := float64(eval.Evaluate(&position)) * whiteSigns[position.Side()]
		if got := s.score(i, &p); math.Abs(got-white) >= truncations {
			t.Errorf("%s scores %.2f, Evaluate %v from White's view", fen, got, white)
		}
	}
	if want := []float64{1, 0, 0.5}; !slices.Equal(s.results, want) {
		t.Errorf("results %v, want %v", s.results, want)
	}
}

func TestBadPositionsAreRefused(t *testing.T) {
	tests := []struct {
		name string
		text string
		want error
	}{
		{"no result", italian + "\n", errLine},
		{"an unknown result", italian + " 1-1\n", errLine},
		{"no space", "1-0\n", errLine},
		{"a bad FEN", "8/8/8 w - - 0 1 1-0\n", board.ErrPlacement},
		{"the mop-up", "4k3/8/8/8/8/8/8/R3K3 w Q - 0 1 1-0\n", errMopUp},
		{"no positions", "", errEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ReadSet(strings.NewReader(tt.text), eval.NewTracer()); !errors.Is(err, tt.want) {
				t.Errorf("%v, want %v", err, tt.want)
			}
		})
	}
}

func FuzzReadSet(f *testing.F) {
	for _, seed := range []string{positionsText, italian + " 1-1", "1-0", "", " ", "8/8/8/8/8/8/8/8 w - - 0 1 1-0"} {
		f.Add(seed)
	}
	tr := eval.NewTracer()
	f.Fuzz(func(t *testing.T, text string) {
		s, err := ReadSet(strings.NewReader(text), tr)
		if err != nil {
			return
		}
		for _, r := range s.results {
			if r != 0 && r != 0.5 && r != 1 {
				t.Fatalf("result %v from %q", r, text)
			}
		}
		if s.Len() == 0 || len(s.starts) != s.Len()+1 {
			t.Fatalf("%d positions, %d starts from %q", s.Len(), len(s.starts), text)
		}
	})
}
