package texel

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const frozenTolerance = 1e-9

var (
	withoutDanger = WithoutTerm(Danger)
	dangerAlone   = TermAlone(Danger)
)

func orderedStart(seed uint64) (Params, Params) {
	source := chess.NumberedSplitMix(seed, 2)
	raw := randomParams(&source, weightCap)
	truth := ordered(&raw)
	noisy := plusNoise(&truth, seed)
	return truth, ordered(&noisy)
}

func TestOnlyTheDangerTableBelongsToTheDangerTerm(t *testing.T) {
	inTerm := 0
	for k := range termOf {
		if termOf[k] == Danger {
			inTerm++
		}
	}
	if inTerm != eval.DangerEntries() || termOf[eval.DangerWeight(eval.DangerEntries()-1)] != Danger {
		t.Errorf("%d weights belong to the danger term, want the %d of its table", inTerm, eval.DangerEntries())
	}
}

func TestTheBaseStageNeverMovesTheNewTerm(t *testing.T) {
	truth, start := orderedStart(5)
	f := testFit()
	moving := withoutDanger.moving()
	got := f.Run(syntheticSet(5, &truth), &start, &moving, 0)
	for units := range eval.DangerEntries() {
		if k := eval.DangerWeight(units); got[k] != start[k] {
			t.Errorf("danger#%d moved from %v to %v", units, start[k], got[k])
		}
	}
}

func TestTheNewStageMovesOnlyTheNewTerm(t *testing.T) {
	truth, start := orderedStart(6)
	f := testFit()
	moving := dangerAlone.moving()
	got := f.Run(syntheticSet(6, &truth), &start, &moving, 0)
	moved := 0.0
	for k := range got {
		d := math.Abs(got[k] - start[k])
		if termOf[k] != Danger && d > frozenTolerance {
			t.Errorf("weight %s moved from %v to %v", eval.WeightIdentifier(k), start[k], got[k])
		}
		moved = max(moved, d)
	}
	if moved < recovered {
		t.Errorf("the danger table moved at most %v", moved)
	}
}

func TestTheBaseStageSkipsOnlyTheNewTermsChecks(t *testing.T) {
	start := eval.CurrentWeights()
	noDanger := WithTerm(&start, &eval.Weights{}, Danger)
	falling := start
	setDanger(&falling, 10, danger(&falling, 9)-1)
	knightCaged := start
	setMobility(&knightCaged, middlegame, chess.Knight, 0, mobility(&start, middlegame, chess.Knight, 2)+cageReversal)
	tests := []struct {
		name   string
		fitted *eval.Weights
		scope  Scope
		want   []string
	}{
		{"no danger, in the base stage", &noDanger, withoutDanger, nil},
		{"no danger, with danger alone", &noDanger, dangerAlone, []string{"king-safety truth"}},
		{"no danger, in a whole fit", &noDanger, everyWeight, []string{"king-safety truth"}},
		{"falling danger, in the base stage", &falling, withoutDanger, nil},
		{"falling danger, with danger alone", &falling, dangerAlone, []string{"danger rises"}},
		{"a caged knight, in the base stage", &knightCaged, withoutDanger, []string{"chess truth", "mobility rises"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Failures(tt.fitted, &start, everySquareSeen(), tt.scope); err != nil ||
				!slices.Equal(got, tt.want) {
				t.Fatalf("fails %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestTheBaseStageSkipsOnlyTheRookFileOrderCheck(t *testing.T) {
	start := eval.CurrentWeights()
	reversed := start
	_, openEG := eval.RookFileWeights(eval.OpenFile)
	_, halfOpenEG := eval.RookFileWeights(eval.HalfOpenFile)
	reversed[halfOpenEG] = reversed[openEG] + 1
	tests := []struct {
		scope Scope
		want  []string
	}{
		{WithoutTerm(RookFiles), nil},
		{TermAlone(RookFiles), []string{"rook files"}},
		{Whole(), []string{"rook files"}},
	}
	for _, tt := range tests {
		if got, err := Failures(&reversed, &start, everySquareSeen(), tt.scope); err != nil ||
			!slices.Equal(got, tt.want) {
			t.Errorf("%v: fails %v, %v, want %v", tt.scope, got, err, tt.want)
		}
	}
}

func TestOnlyTheRookFileWeightsBelongToTheRookFilesTerm(t *testing.T) {
	var want [eval.NumTuned]bool
	for f := range eval.NumRookFiles {
		mg, eg := eval.RookFileWeights(f)
		want[mg], want[eg] = true, true
	}
	for k := range termOf {
		if got := termOf[k] == RookFiles; got != want[k] {
			t.Errorf("weight %s in the rook-files term: %v, want %v", eval.WeightIdentifier(k), got, want[k])
		}
	}
}

func TestOnlyThePawnDefectWeightsBelongToThePawnStructureTerm(t *testing.T) {
	var want [eval.NumTuned]bool
	for d := range eval.NumPawnDefects {
		mg, eg := eval.PawnDefectWeights(d)
		want[mg], want[eg] = true, true
	}
	for k := range termOf {
		if got := termOf[k] == PawnStructure; got != want[k] {
			t.Errorf("weight %s in the pawn-structure term: %v, want %v", eval.WeightIdentifier(k), got, want[k])
		}
	}
}

func TestWithTermCopiesOnlyTheTermsWeights(t *testing.T) {
	base := eval.CurrentWeights()
	var from eval.Weights
	for k := range from {
		from[k] = k + 1
	}
	for _, term := range []Term{Danger, PawnStructure, RookFiles} {
		got := WithTerm(&base, &from, term)
		for k := range termOf {
			want := map[bool]int{false: base[k], true: from[k]}[termOf[k] == term]
			if got[k] != want {
				t.Fatalf("%v: weight %s is %d, want %d", termNames[term], eval.WeightIdentifier(k), got[k], want)
			}
		}
	}
}

func TestParseTermKnowsOnlyTheTermsAFitCanAdd(t *testing.T) {
	for _, want := range []Term{Danger, PawnStructure, RookFiles} {
		if got, err := ParseTerm(termNames[want]); err != nil || got != want {
			t.Errorf("%s parses to %v, %v", termNames[want], got, err)
		}
	}
	for _, name := range []string{"", "Danger", "shelter", "base", "pawns"} {
		if _, err := ParseTerm(name); !errors.Is(err, ErrUnknownTerm) {
			t.Errorf("%q: %v, want %v", name, err, ErrUnknownTerm)
		}
	}
}

func TestEachScopeNamesWhatItFits(t *testing.T) {
	for _, tt := range []struct {
		scope Scope
		want  string
	}{
		{everyWeight, "every weight"},
		{withoutDanger, "the base, without danger"},
		{dangerAlone, "danger alone"},
		{WithoutTerm(PawnStructure), "the base, without pawn-structure"},
		{TermAlone(PawnStructure), "pawn-structure alone"},
	} {
		if got := tt.scope.String(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
