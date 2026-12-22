package texel

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	bigShift     = 500
	smallShift   = thinDrift + 1
	cageReversal = 60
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
	for units := range seen.Danger {
		seen.Danger[units] = thinSquare
	}
	return &seen
}

func setDanger(w *eval.Weights, units, to int) {
	w[eval.DangerWeight(units)] = to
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
	if failed, err := Failures(&w, &w, &Occupancy{}, everyWeight); err != nil || len(failed) != 0 {
		t.Fatalf("the committed weights fail %v, %v", failed, err)
	}
}

type checkFault struct {
	name  string
	fault func(t *testing.T, w *eval.Weights)
	seen  *Occupancy
	want  []string
}

func placementFaults() []checkFault {
	return []checkFault{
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
}

func tableFaults() []checkFault {
	return []checkFault{
		{"a rarely seen count moved", func(_ *testing.T, w *eval.Weights) {
			setMobility(w, middlegame, chess.Queen, 27, mobility(w, middlegame, chess.Queen, 27)+thinCountDrift+1)
		}, &Occupancy{}, []string{"thin counts"}},
		{"a dip between well seen counts", func(_ *testing.T, w *eval.Weights) {
			setMobility(w, endgame, chess.Rook, 10, mobility(w, endgame, chess.Rook, 9)-1)
		}, everySquareSeen(), []string{"mobility rises"}},
		{"a caged knight scored above a free one", func(_ *testing.T, w *eval.Weights) {
			for h := range numHalves {
				setMobility(w, h, chess.Knight, 0, mobility(w, h, chess.Knight, 2)+cageReversal)
			}
		}, everySquareSeen(), []string{"chess truth", "mobility rises"}},
		{"a queen table too steep", func(_ *testing.T, w *eval.Weights) {
			steep := mobility(w, middlegame, chess.Queen, 0) + mobilitySpans[chess.Queen][middlegame] + 1
			setMobility(w, middlegame, chess.Queen, 27, steep)
		}, everySquareSeen(), []string{"mobility spans"}},
		{"a rarely seen danger count moved", func(_ *testing.T, w *eval.Weights) {
			setDanger(w, 20, danger(w, 20)+thinDangerDrift+1)
		}, &Occupancy{}, []string{"thin danger"}},
		{"more danger scored as safer", func(_ *testing.T, w *eval.Weights) {
			setDanger(w, 10, danger(w, 9)-1)
		}, everySquareSeen(), []string{"danger rises"}},
		{"the greatest danger above the ceiling", func(_ *testing.T, w *eval.Weights) {
			setDanger(w, 20, dangerCeiling+1)
		}, everySquareSeen(), []string{"danger ceiling"}},
	}
}

func pawnStructureFaults() []checkFault {
	return []checkFault{
		{"the pawn-structure term zeroed", func(_ *testing.T, w *eval.Weights) {
			*w = WithTerm(w, &eval.Weights{}, PawnStructure)
		}, everySquareSeen(), []string{"pawn-structure truth"}},
		{"a doubled pawn scored as a bonus", func(t *testing.T, w *eval.Weights) {
			w[named(t, "doubledEG")] = 1
		}, everySquareSeen(), []string{"pawn defects"}},
		{"an unopposed backward pawn above an opposed one", func(t *testing.T, w *eval.Weights) {
			w[named(t, "backwardUnopposedMG")] = w[named(t, "backwardOpposedMG")] + 1
		}, everySquareSeen(), []string{"pawn defects"}},
	}
}

func rookFileFaults() []checkFault {
	return []checkFault{
		{"a rook on a half-open file above one on an open file", func(t *testing.T, w *eval.Weights) {
			w[named(t, "rookHalfOpenEG")] = w[named(t, "rookOpenEG")] + 1
		}, everySquareSeen(), []string{"rook files"}},
		{"a rook on a half-open file scored below 0", func(t *testing.T, w *eval.Weights) {
			w[named(t, "rookHalfOpenMG")] = -1
		}, everySquareSeen(), []string{"rook files"}},
	}
}

func TestEachCheckCatchesItsOwnFault(t *testing.T) {
	tests := slices.Concat(placementFaults(), tableFaults(), pawnStructureFaults(), rookFileFaults())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := eval.CurrentWeights()
			fitted := start
			tt.fault(t, &fitted)
			if got, err := Failures(&fitted, &start, tt.seen, everyWeight); err != nil || !slices.Equal(got, tt.want) {
				t.Fatalf("fails %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestASmallDipAtARarelySeenCountPasses(t *testing.T) {
	start := eval.CurrentWeights()
	fitted := start
	setMobility(&fitted, endgame, chess.Queen, 27, mobility(&fitted, endgame, chess.Queen, 26)-mobilityDip)
	if got, err := Failures(&fitted, &start, &Occupancy{}, everyWeight); err != nil || len(got) != 0 {
		t.Fatalf("a dip of %d at a thin count fails %v, %v", mobilityDip, got, err)
	}
}

func TestASmallDipAtARarelySeenDangerCountPasses(t *testing.T) {
	start := eval.CurrentWeights()
	fitted := start
	setDanger(&fitted, 1, danger(&fitted, 0)-dangerDip)
	if got, err := Failures(&fitted, &start, &Occupancy{}, everyWeight); err != nil || len(got) != 0 {
		t.Fatalf("a dip of %d at a thin danger count fails %v, %v", dangerDip, got, err)
	}
}

func TestOnlyDangerCountsEightToFifteenCutBelowHalfAreSentForReview(t *testing.T) {
	start := eval.CurrentWeights()
	fitted := start
	for _, units := range []int{firstReviewed - 1, firstReviewed, lastReviewed, lastReviewed + 1} {
		setDanger(&fitted, units, danger(&start, units)/reviewShare-1)
	}
	setDanger(&fitted, 12, danger(&start, 12)/reviewShare+1)
	want := fmt.Sprintf("review danger#%d: %d from %d, below half\n", firstReviewed,
		danger(&fitted, firstReviewed), danger(&start, firstReviewed)) +
		fmt.Sprintf("review danger#%d: %d from %d, below half\n", lastReviewed,
			danger(&fitted, lastReviewed), danger(&start, lastReviewed))
	if got := DangerReviews(&fitted, &start); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

func TestTheDangerDescriptionListsHowOftenEachCountIsSeen(t *testing.T) {
	var seen Occupancy
	seen.Danger[0], seen.Danger[20] = 7, 2
	var want strings.Builder
	want.WriteString("danger seen 0:7")
	for units := 1; units < eval.DangerEntries()-1; units++ {
		fmt.Fprintf(&want, " %d:0", units)
	}
	want.WriteString(" 20:2\n")
	if got := DescribeDanger(&seen); got != want.String() {
		t.Errorf("got %q, want %q", got, want.String())
	}
}

func TestTheRookFileDescriptionListsHowManySidesHaveARookOnEach(t *testing.T) {
	var seen Occupancy
	seen.Rooks[eval.OpenFile], seen.Rooks[eval.HalfOpenFile] = 5, 3
	want := "sides with a rook on each kind of file, open 5, half-open 3\n"
	if got := DescribeRookFiles(&seen); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestThePawnDefectDescriptionListsHowManySidesShowEach(t *testing.T) {
	var seen Occupancy
	seen.Weak[eval.IsolatedUnopposed], seen.Weak[eval.Doubled] = 7, 2
	want := "sides showing each pawn defect, isolated opposed 0, isolated unopposed 7, backward opposed 0, " +
		"backward unopposed 0, doubled 2\n"
	if got := DescribePawnDefects(&seen); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheInformationPairsAreReportedWithTheirMargins(t *testing.T) {
	w := eval.CurrentWeights()
	got, err := InformationMargins(&w)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != len(informationPairs) {
		t.Fatalf("%d lines for %d pairs: %q", len(lines), len(informationPairs), got)
	}
	for i, line := range lines {
		m, err := informationPairs[i].margin(&w)
		if err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("information: %s, margin %d", informationPairs[i].name, m); line != want {
			t.Errorf("line %q, want %q", line, want)
		}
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
	if got, err := Failures(&fitted, &start, &Occupancy{}, everyWeight); err != nil || len(got) != 0 {
		t.Fatalf("a king table shifted by a constant fails %v, %v", got, err)
	}
}

func TestEveryTruthPairIsAPositionTheWeightsScore(t *testing.T) {
	w := eval.CurrentWeights()
	for _, pair := range slices.Concat(truthPairs[:], kingSafetyPairs[:], pawnStructurePairs[:], informationPairs[:]) {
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
