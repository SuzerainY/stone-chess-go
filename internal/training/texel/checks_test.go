package texel

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	bigShift   = 500
	smallShift = thinDrift + 1
)

func everySquareSeen() *Occupancy {
	var seen Occupancy
	for pt := range seen {
		for sq := range seen[pt] {
			seen[pt][sq] = thinSquare
		}
	}
	return &seen
}

func named(t *testing.T, name string) int {
	t.Helper()
	for k := range eval.NumNamed {
		if eval.WeightIdentifier(k) == name {
			return k
		}
	}
	t.Fatalf("no weight is named %s", name)
	return 0
}

func shiftPlacement(w *eval.Weights, h int, pt chess.PieceType, sq chess.Square, by int) {
	w[placementIndex(h, pt, sq)] += by
}

func TestTheCommittedWeightsPassEveryCheck(t *testing.T) {
	w := eval.CurrentWeights()
	if failed, err := Failures(&w, &w, &Occupancy{}); err != nil || len(failed) != 0 {
		t.Fatalf("the committed weights fail %v, %v", failed, err)
	}
}

func TestEachCheckCatchesItsOwnFault(t *testing.T) {
	tests := []struct {
		name  string
		fault func(t *testing.T, w *eval.Weights)
		seen  *Occupancy
		want  []string
	}{
		{"a king on f1 made best", func(_ *testing.T, w *eval.Weights) {
			shiftPlacement(w, middlegame, chess.King, chess.F1, bigShift)
		}, everySquareSeen(), []string{"chess truth"}},
		{"a rarely seen square moved", func(_ *testing.T, w *eval.Weights) {
			shiftPlacement(w, endgame, chess.Queen, chess.A8, smallShift)
		}, &Occupancy{}, []string{"thin squares"}},
		{"a rook worth a minor", func(t *testing.T, w *eval.Weights) {
			w[named(t, "rookValueMG")] = w[named(t, "knightValueMG")]
		}, everySquareSeen(), []string{"material"}},
		{"a knight on d4 made worst", func(_ *testing.T, w *eval.Weights) {
			shiftPlacement(w, middlegame, chess.Knight, chess.D4, -bigShift)
		}, everySquareSeen(), []string{"knight centre"}},
		{"a rook on a7 worth a minor more", func(_ *testing.T, w *eval.Weights) {
			shiftPlacement(w, endgame, chess.Rook, chess.A7, bigShift)
		}, everySquareSeen(), []string{"rook seventh"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := eval.CurrentWeights()
			fitted := start
			tt.fault(t, &fitted)
			if got, err := Failures(&fitted, &start, tt.seen); err != nil || !slices.Equal(got, tt.want) {
				t.Fatalf("fails %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestAKingTableMovedAsAWholeStaysNearItsStart(t *testing.T) {
	start := eval.CurrentWeights()
	fitted := start
	for sq := range chess.NoSquare {
		shiftPlacement(&fitted, middlegame, chess.King, sq, bigShift)
	}
	if got, err := Failures(&fitted, &start, &Occupancy{}); err != nil || len(got) != 0 {
		t.Fatalf("a king table shifted by a constant fails %v, %v", got, err)
	}
}

func TestEveryTruthPairIsAPositionTheWeightsScore(t *testing.T) {
	w := eval.CurrentWeights()
	for _, pair := range truthPairs {
		for _, fen := range []string{pair.better, pair.worse} {
			if _, err := whiteScore(fen, &w); err != nil {
				t.Errorf("%s: %v", pair.name, err)
			}
		}
	}
}

func TestEveryPieceOfEveryPositionIsSeenFromItsOwnSide(t *testing.T) {
	s, err := ReadSet(strings.NewReader(italian + " 1-0\n" + italian + " 0-1\n"))
	if err != nil {
		t.Fatal(err)
	}
	seen := s.Occupancy()
	if seen[chess.King][chess.E1] != 4 || seen[chess.Knight][chess.C3] != 2 || seen[chess.Knight][chess.F3] != 2 {
		t.Errorf("kings on e1 %d, knights on c3 %d and f3 %d times, want 4, 2 and 2",
			seen[chess.King][chess.E1], seen[chess.Knight][chess.C3], seen[chess.Knight][chess.F3])
	}
	total := 0
	for pt := range seen {
		for _, n := range seen[pt] {
			total += n
		}
	}
	if total != 2*32 {
		t.Errorf("%d pieces seen, want %d", total, 2*32)
	}
}
