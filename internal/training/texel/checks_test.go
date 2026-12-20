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
	for pt := range seen.Squares {
		for sq := range seen.Squares[pt] {
			seen.Squares[pt][sq] = thinSquare
		}
		for count := range seen.Mobility[pt] {
			seen.Mobility[pt][count] = thinSquare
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

func setMobility(w *eval.Weights, h int, pt chess.PieceType, count, to int) {
	w[mobilityIndex(h, pt, count)] = to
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
		{"a rarely seen count moved", func(_ *testing.T, w *eval.Weights) {
			setMobility(w, middlegame, chess.Queen, 27, mobility(w, middlegame, chess.Queen, 27)+thinCountDrift+1)
		}, &Occupancy{}, []string{"thin counts"}},
		{"a dip between well seen counts", func(_ *testing.T, w *eval.Weights) {
			setMobility(w, endgame, chess.Rook, 10, mobility(w, endgame, chess.Rook, 9)-1)
		}, everySquareSeen(), []string{"mobility rises"}},
		{"a knight seeing one square scored nearly as typical", func(_ *testing.T, w *eval.Weights) {
			setMobility(w, middlegame, chess.Knight, 1, -trapGap+1)
		}, everySquareSeen(), []string{"trapped minors"}},
		{"a queen table too steep", func(_ *testing.T, w *eval.Weights) {
			steep := mobility(w, middlegame, chess.Queen, 0) + mobilitySpans[chess.Queen][middlegame] + 1
			setMobility(w, middlegame, chess.Queen, 27, steep)
		}, everySquareSeen(), []string{"mobility spans"}},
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

func TestASmallDipAtARarelySeenCountPasses(t *testing.T) {
	start := eval.CurrentWeights()
	fitted := start
	setMobility(&fitted, endgame, chess.Queen, 27, mobility(&fitted, endgame, chess.Queen, 26)-mobilityDip)
	if got, err := Failures(&fitted, &start, &Occupancy{}); err != nil || len(got) != 0 {
		t.Fatalf("a dip of %d at a thin count fails %v, %v", mobilityDip, got, err)
	}
}

func TestTheMeanMobilityIsTheAverageCountOverThePiecesSeen(t *testing.T) {
	var seen Occupancy
	seen.Mobility[chess.Knight][2], seen.Mobility[chess.Knight][5] = 3, 1
	if got := MeanMobility(&seen, chess.Knight); got != 2.75 {
		t.Errorf("mean knight mobility %v, want 2.75", got)
	}
	if got := MeanMobility(&seen, chess.Queen); got != 0 {
		t.Errorf("mean queen mobility with no queens %v, want 0", got)
	}
}

func TestTheMobilityDescriptionFlagsAMeanFarFromTheReference(t *testing.T) {
	var seen Occupancy
	seen.Mobility[chess.Knight][4] = 1
	seen.Mobility[chess.Bishop][9] = 1
	seen.Mobility[chess.Rook][8] = 1
	seen.Mobility[chess.Queen][12] = 1
	want := "mobility knight mean 4.00 reference 4\n" +
		"mobility bishop mean 9.00 reference 6 far\n" +
		"mobility rook mean 8.00 reference 6\n" +
		"mobility queen mean 12.00 reference 12\n"
	if got := DescribeMobility(&seen); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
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
	for _, pair := range &truthPairs {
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
	seen := &s.Occupancy().Squares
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
