package shelter

import (
	"math"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const testK = 0.00692053

func TestResidualIsTheResultLessTheExpectedScore(t *testing.T) {
	cases := []struct {
		result float64
		score  int
		want   float64
	}{
		{1, 0, 0.5},
		{0.5, 0, 0},
		{0, 0, -0.5},
		{1, 100, 1 - 1/(1+math.Exp(-100*testK))},
		{0, -100, -1 / (1 + math.Exp(100*testK))},
	}
	for _, c := range cases {
		if got := Residual(c.result, c.score, testK); got != c.want {
			t.Errorf("Residual(%v, %d) = %v, want %v", c.result, c.score, got, c.want)
		}
	}
}

func TestAddPositionJudgesEachSideFromItsOwnView(t *testing.T) {
	p, err := board.ParseFEN(fenOf(t, middlePieces+"Kg1 Pf2 Pg2 Ph3 kg8 pf7 pg7 ph7", "-"))
	if err != nil {
		t.Fatal(err)
	}
	p.MakeNull()
	score := eval.Evaluate(&p)
	var s Stats
	s.AddPosition(&p, 0.5, testK)
	white, black := Residual(0.5, -score, testK), Residual(0.5, score, testK)
	if got, want := s.Showing[AdvancedOne], (Tally{white, 1}); got != want {
		t.Errorf("a1 = %+v, want White's side %+v", got, want)
	}
	if got, want := s.Without[AdvancedOne], (Tally{black, 1}); got != want {
		t.Errorf("without a1 = %+v, want Black's side %+v", got, want)
	}
	if got, want := s.Population, (Tally{white + black, 2}); got != want {
		t.Errorf("population = %+v, want %+v", got, want)
	}
	if got := s.Overlaps[AdvancedOne][AdvancedOne]; got != 1 {
		t.Errorf("a1 with a1 = %d, want 1", got)
	}
	if s.Lines != 1 {
		t.Errorf("%d lines, want 1", s.Lines)
	}
}

func TestAddCountsOverlapsOnlyInThePopulation(t *testing.T) {
	var s Stats
	s.Add(Side{true, patternsOf(MissingShield, OpenFile)}, -0.5)
	s.Add(Side{Shows: patternsOf(UncastledCentre)}, 0.25)
	want := Stats{Population: Tally{-0.5, 1}}
	want.Showing[MissingShield] = Tally{-0.5, 1}
	want.Showing[OpenFile] = Tally{-0.5, 1}
	want.Showing[UncastledCentre] = Tally{0.25, 1}
	for _, p := range []Pattern{AdvancedOne, AdvancedTwo, Storm} {
		want.Without[p] = Tally{-0.5, 1}
	}
	for _, p := range []Pattern{MissingShield, OpenFile} {
		for _, q := range []Pattern{MissingShield, OpenFile} {
			want.Overlaps[p][q] = 1
		}
	}
	if s != want {
		t.Fatalf("Stats = %+v, want %+v", s, want)
	}
}

func TestMergeAddsEveryTallyAndOverlap(t *testing.T) {
	a, b := Stats{Lines: 2}, Stats{Lines: 3}
	a.Add(Side{true, patternsOf(AdvancedOne, Storm)}, -0.5)
	b.Add(Side{true, patternsOf(Storm)}, 0.25)
	b.Add(Side{Shows: patternsOf(UncastledCentre)}, -0.25)
	want := Stats{Lines: 5}
	want.Add(Side{true, patternsOf(AdvancedOne, Storm)}, -0.5)
	want.Add(Side{true, patternsOf(Storm)}, 0.25)
	want.Add(Side{Shows: patternsOf(UncastledCentre)}, -0.25)
	a.Merge(&b)
	if a != want {
		t.Fatalf("merged %+v, want %+v", a, want)
	}
}

func TestEverySideOfAPositionIsJudged(t *testing.T) {
	p := board.StartPosition()
	var s Stats
	s.AddPosition(&p, 1, testK)
	if got := s.Population.Count; got != 0 {
		t.Fatalf("start position: %d sides in the population, want 0 with both kings on e", got)
	}
	for d := range chess.Color(chess.NumColors) {
		if got := Judge(&p, d, eval.Phase(&p)); got != (Side{}) {
			t.Fatalf("start position, %v: Judge = %+v, want nothing while castling rights remain", d, got)
		}
	}
}
