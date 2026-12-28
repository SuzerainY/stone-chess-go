package labelstats

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const queenCheckLine = "e2e4 f7f6 d1h5 g7g6"

func testMoves(t *testing.T, line string) []chess.Move {
	t.Helper()
	p := board.StartPosition()
	var moves []chess.Move
	for text := range strings.FieldsSeq(line) {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			t.Fatal(err)
		}
		moves = append(moves, m)
		p.Make(m)
	}
	return moves
}

func newTestStats(t *testing.T) *Stats {
	t.Helper()
	s, err := NewStats(&selfplay.Recipe{Nodes: 20, SoftNodes: 10})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestNewStatsRefusesARunWithoutLabels(t *testing.T) {
	if _, err := NewStats(&selfplay.Recipe{Nodes: 20}); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("err = %v, want %v", err, ErrUnlabelled)
	}
}

func TestEachLabelAfterTheStartCountsInItsGroups(t *testing.T) {
	s := newTestStats(t)
	s.Add(&selfplay.Game{
		Moves: testMoves(t, queenCheckLine),
		Labels: []selfplay.Label{
			{Depth: 3, Cut: true}, {Depth: 4, Repetition: true}, {Depth: 5, Repetition: true},
		},
	})
	want := map[Group]Counts{
		All:         {Labels: 3, Cut: 1, Repetition: 2, Depths: []int{0, 0, 0, 1, 1, 1}},
		Phase18To24: {Labels: 3, Cut: 1, Repetition: 2, Depths: []int{0, 0, 0, 1, 1, 1}},
		InCheck:     {Labels: 1, Repetition: 1, Depths: []int{0, 0, 0, 0, 0, 1}},
		CheckRich:   {Labels: 1, Repetition: 1, Depths: []int{0, 0, 0, 0, 0, 1}},
	}
	for g := range NumGroups {
		got, w := s.Groups[g], want[g]
		if got.Labels != w.Labels || got.Cut != w.Cut || got.Repetition != w.Repetition ||
			!equalDepths(got.Depths, w.Depths) {
			t.Errorf("%v: %+v, want %+v", g, got, w)
		}
	}
}

func equalDepths(a, b []int) bool {
	for len(a) < len(b) {
		a = append(a, 0)
	}
	for len(b) < len(a) {
		b = append(b, 0)
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestChecksAheadCountsTheGamesChecksInTheNextPlies(t *testing.T) {
	s := &Stats{checked: []bool{false, true, false, true, false, true, false, true, true}}
	for ply, want := range []int{3, 3, 4, 3, 3, 2, 2, 1} {
		if got := s.checksAhead(ply); got != want {
			t.Errorf("ply %d: %d checks ahead, want %d", ply, got, want)
		}
	}
}

func TestTheDepthsGiveTheMedianAndTheTenthPercentile(t *testing.T) {
	c := Counts{Labels: 10, Depths: []int{0, 0, 0, 0, 1, 0, 4, 0, 5}}
	if median, tenth := c.depthAt(medianRank), c.depthAt(decileRank); median != 6 || tenth != 4 {
		t.Fatalf("median %d and tenth percentile %d, want 6 and 4", median, tenth)
	}
}

func TestTheTextGivesEveryGroupItsCountsAndDepths(t *testing.T) {
	s := newTestStats(t)
	s.Groups[InCheck] = Counts{Labels: 8, Cut: 2, Repetition: 1, Depths: []int{0, 0, 0, 0, 1, 0, 3, 0, 4}}
	lines := strings.Split(strings.TrimSuffix(s.Text(), "\n"), "\n")
	if len(lines) != int(NumGroups) {
		t.Fatalf("%d lines, want one for each of %d groups", len(lines), NumGroups)
	}
	want := "in check: labels 8, cut 2 25.00%, repetition 1 12.50%, depth median 6, tenth percentile 4"
	if lines[InCheck] != want {
		t.Fatalf("line %q, want %q", lines[InCheck], want)
	}
}
