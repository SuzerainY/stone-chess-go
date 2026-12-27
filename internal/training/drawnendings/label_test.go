package drawnendings

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/imbalance"
)

const testBaseline = 42

type judged struct {
	asked  []string
	answer func(fen string) Category
}

func (j *judged) judge(_ context.Context, fen string) (Category, error) {
	j.asked = append(j.asked, fen)
	return j.answer(fen), nil
}

func alwaysDraw(string) Category { return Draw }

func testLabeller(j *judged, progress *strings.Builder) *Labeller {
	return &Labeller{Judge: j.judge, Baseline: func(*board.Position) int { return testBaseline }, Progress: progress}
}

func unlabelled(positions ...[]Position) *File {
	f := &File{}
	for _, p := range positions {
		f.Positions = append(f.Positions, p...)
	}
	for i := range f.Positions {
		f.Positions[i].Category, f.Positions[i].Baseline = Unknown, 0
	}
	return f
}

func TestTheLabellerRefusesAnotherEvaluationAndALabelledFile(t *testing.T) {
	j := &judged{answer: alwaysDraw}
	var progress strings.Builder
	if _, err := testLabeller(j, &progress).Label(context.Background(), unlabelled(), "00"); !errors.Is(err,
		ErrNotBaseline) {
		t.Errorf("another evaluation: %v, want %v", err, ErrNotBaseline)
	}
	f := &File{Labelled: true}
	if _, err := testLabeller(j, &progress).Label(context.Background(), f, imbalance.BaselineEvaluation); !errors.Is(
		err, ErrLabelled) {
		t.Errorf("a labelled file: %v, want %v", err, ErrLabelled)
	}
}

func TestTheLabellerAsksOnlyAboutPositionsTheSelectionCouldTakeAndStoresTheirLabels(t *testing.T) {
	rooks := repeated(endingAt(t, rooksFEN, 0, Draw, 0), EqualPawnlessCap+5)
	pawn := repeated(endingAt(t, rookPawnFEN, 0, Draw, 0), 3)
	j := &judged{answer: alwaysDraw}
	var progress strings.Builder
	f := unlabelled(rooks, pawn)
	got, err := testLabeller(j, &progress).Label(context.Background(), f, imbalance.BaselineEvaluation)
	if !errors.Is(err, ErrShort) {
		t.Fatalf("got %v, want %v", err, ErrShort)
	}
	if len(j.asked) != EqualPawnlessCap+len(pawn) || len(got.Positions) != len(j.asked) || !got.Labelled {
		t.Fatalf("asked %d times and wrote %d, want %d", len(j.asked), len(got.Positions), EqualPawnlessCap+len(pawn))
	}
	for _, p := range got.Positions {
		if p.Category != Draw || p.Baseline != testBaseline {
			t.Fatalf("labelled %+v", p)
		}
	}
}

func TestALossDoesNotFillItsType(t *testing.T) {
	rooks := repeated(endingAt(t, rooksFEN, 0, Draw, 0), EqualPawnlessCap+5)
	answers := 0
	j := &judged{answer: func(string) Category {
		answers++
		return [2]Category{Loss, Draw}[indicator(answers > 5)]
	}}
	var progress strings.Builder
	got, _ := testLabeller(j, &progress).Label(context.Background(), unlabelled(rooks), imbalance.BaselineEvaluation)
	if len(got.Positions) != EqualPawnlessCap+5 {
		t.Fatalf("labelled %d, want every position: 5 losses and %d draws", len(got.Positions), EqualPawnlessCap)
	}
}

func TestTheLabellerStopsWhenEverySectionIsFull(t *testing.T) {
	var all []Position
	for s := range NumSections {
		for _, p := range distinctTypes(t, s, SectionCaps[s]/TypeCap+1) {
			all = append(all, repeated(p, TypeCap)...)
		}
	}
	j := &judged{answer: alwaysDraw}
	var progress strings.Builder
	got, err := testLabeller(j, &progress).Label(context.Background(), unlabelled(all), imbalance.BaselineEvaluation)
	if err != nil {
		t.Fatal(err)
	}
	want := SectionCaps[UpToFiveMen] + SectionCaps[SixOrSevenMen]
	if len(j.asked) != want || len(got.Positions) != want {
		t.Fatalf("asked %d and wrote %d, want %d", len(j.asked), len(got.Positions), want)
	}
	lines := strings.Split(strings.TrimSuffix(progress.String(), "\n"), "\n")
	if len(lines) != want/progressEvery || lines[0] != "queried 50 kept up-to-5-men 50/500 6-or-7-men 0/300" {
		t.Fatalf("progress %q", lines)
	}
}

func TestAJudgesErrorStopsTheLabeller(t *testing.T) {
	refusal := errors.New("refused")
	l := &Labeller{
		Judge:    func(context.Context, string) (Category, error) { return Unknown, refusal },
		Baseline: func(*board.Position) int { return 0 },
	}
	f := unlabelled([]Position{endingAt(t, rookPawnFEN, 1, Draw, 0)})
	if _, err := l.Label(context.Background(), f, imbalance.BaselineEvaluation); !errors.Is(err, refusal) {
		t.Fatalf("got %v, want %v", err, refusal)
	}
	if f.Positions[0].Category != Unknown {
		t.Fatalf("the input was changed to %+v", f.Positions[0])
	}
}
