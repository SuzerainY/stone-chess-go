package drawnendings

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
)

func constant(score int) imbalance.Evaluator {
	return func(*board.Position) int { return score }
}

func labelledOf(positions ...[]Position) *File {
	f := &File{Labelled: true}
	for _, p := range positions {
		f.Positions = append(f.Positions, p...)
	}
	return f
}

func TestScoreRefusesAnUnlabelledFile(t *testing.T) {
	if _, err := Score(&File{}, constant(0)); !errors.Is(err, ErrUnlabelled) {
		t.Fatalf("got %v, want %v", err, ErrUnlabelled)
	}
}

func TestTheReportScoresOnlyTheSelectionsDraws(t *testing.T) {
	f := labelledOf(
		repeated(endingAt(t, rookPawnFEN, 0, Draw, -40), 4),
		repeated(endingAt(t, rookPawnFEN, 0, CursedWin, 900), 2),
		repeated(endingAt(t, rooksFEN, 0, Draw, 10), TrivialTypeCap+3),
	)
	r, err := Score(f, constant(-30))
	if err != nil {
		t.Fatal(err)
	}
	section := &r.sections[UpToFiveMen]
	if section.queried[Draw] != 4+TrivialTypeCap+3 || section.queried[CursedWin] != 2 {
		t.Fatalf("queried %v", section.queried)
	}
	kept := &section.kept
	if kept.positions != 4+TrivialTypeCap {
		t.Fatalf("kept %d, want %d", kept.positions, 4+TrivialTypeCap)
	}
	wantBaseline := float64(4*40+TrivialTypeCap*10) / float64(kept.positions)
	if kept.meanAbsolute(Baseline) != wantBaseline || kept.signedPositions != 4 || kept.meanSigned(Baseline) != -40 ||
		kept.meanAbsolute(Net) != 30 || kept.meanSigned(Net) != -30 {
		t.Fatalf("means %+v, want baseline %g and -40 over the 4 unequal positions, net 30 and -30", kept,
			wantBaseline)
	}
}

func TestEachTypeCountsItsQueriesAndThoseThatAreNotDraws(t *testing.T) {
	f := labelledOf(
		repeated(endingAt(t, rookPawnFEN, 0, Draw, 0), 4),
		repeated(endingAt(t, rookPawnFEN, 0, CursedWin, 0), 2),
		repeated(endingAt(t, rooksFEN, 0, Draw, 0), TrivialTypeCap+3),
	)
	r, err := Score(f, constant(0))
	if err != nil {
		t.Fatal(err)
	}
	types := r.sections[UpToFiveMen].types
	pawn, rooks := types[f.Positions[0].Signature], types[f.Positions[len(f.Positions)-1].Signature]
	if pawn.queried != 6 || pawn.notDraw != 2 || rooks.queried != TrivialTypeCap+3 || rooks.notDraw != 0 {
		t.Fatalf("types %+v and %+v, want 6 queried with 2 not draws, and %d with none", pawn, rooks,
			TrivialTypeCap+3)
	}
}

func TestTheReportFlagsAWorseNetAShortSectionAndATypeAboveTheLimit(t *testing.T) {
	few := labelledOf(repeated(endingAt(t, rookPawnFEN, 0, Draw, 0), ReportedAt-1))
	r, err := Score(few, constant(FlagAbove+1))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Short(UpToFiveMen) || !r.Worse(UpToFiveMen) || r.Worse(SixOrSevenMen) || !r.Short(SixOrSevenMen) {
		t.Fatalf("short %v %v, worse %v %v", r.Short(UpToFiveMen), r.Short(SixOrSevenMen), r.Worse(UpToFiveMen),
			r.Worse(SixOrSevenMen))
	}
	if r.Flags() != 3 {
		t.Fatalf("%d flags, want 3: two short sections and one worse, the type too small to flag", r.Flags())
	}
	for _, c := range []struct {
		score, flags int
	}{{FlagAbove, 0}, {FlagAbove + 1, 1}, {-FlagAbove - 1, 1}} {
		f := labelledOf(repeated(endingAt(t, sevenMenFEN, 0, Draw, 200), ReportedAt))
		r, err := Score(f, constant(c.score))
		if err != nil {
			t.Fatal(err)
		}
		if typeFlags := r.Flags() - 2; typeFlags != c.flags {
			t.Errorf("net %d: %d type flags, want %d", c.score, typeFlags, c.flags)
		}
	}
}

func TestTheReportTextNamesEveryCountAndFlag(t *testing.T) {
	f := labelledOf(
		repeated(endingAt(t, rookPawnFEN, 0, Draw, 20), ReportedAt),
		repeated(endingAt(t, rookPawnFEN, 0, Win, 20), 2),
		repeated(endingAt(t, rooksFEN, 0, Draw, 0), ReportedAt),
		repeated(endingAt(t, bishopsFEN, 0, Draw, 0), 2),
		repeated(endingAt(t, sevenMenFEN, 0, Loss, 0), 1),
	)
	r, err := Score(f, constant(160))
	if err != nil {
		t.Fatal(err)
	}
	text := r.Text()
	for _, want := range []string{
		"baseline " + imbalance.BaselineEvaluation + "\n",
		"type-cap 60 trivial-type-cap 20 reported-at 5 flag-above 150\n" +
			"scores in centipawns, signed from the stronger side's view, n/a for equal material\n",
		"up-to-5-men queried unknown 0 win 2 syzygy-win 0 maybe-win 0 cursed-win 0 draw 12 ",
		"up-to-5-men kept 12 cap 500 minimum 200 FLAG too-few\n",
		"up-to-5-men all kept 12 baseline-mean-absolute 8.3 baseline-mean-signed +20.0 " +
			"net-mean-absolute 160.0 net-mean-signed +160.0 FLAG worse\n",
		"up-to-5-men KBvKB queried 2 not-draw 0 kept 2 below 5\n",
		"up-to-5-men KRPvKR queried 7 not-draw 2 kept 5 baseline-mean-absolute 20.0 baseline-mean-signed +20.0 " +
			"net-mean-absolute 160.0 net-mean-signed +160.0 FLAG\n",
		"up-to-5-men KRvKR queried 5 not-draw 0 kept 5 baseline-mean-absolute 0.0 baseline-mean-signed n/a " +
			"net-mean-absolute 160.0 net-mean-signed n/a FLAG\n",
		"6-or-7-men queried unknown 0 win 0 syzygy-win 0 maybe-win 0 cursed-win 0 draw 0 blessed-loss 0 " +
			"maybe-loss 0 syzygy-loss 0 loss 1\n",
		"6-or-7-men kept 0 cap 300 minimum 100 FLAG too-few\n",
		"6-or-7-men all kept 0 baseline-mean-absolute 0.0 baseline-mean-signed n/a ",
		"6-or-7-men KRPPvKRP queried 1 not-draw 1 kept 0 below 5\n",
		"flags 5\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
}

func TestTheSignedMeanIsFromTheStrongerSidesView(t *testing.T) {
	for _, c := range []struct {
		fen  string
		want float64
	}{
		{"8/8/4k3/8/3P4/8/1R5r/4K3 w - - 0 1", 50},
		{"8/8/4k3/8/3P4/8/1R5r/4K3 b - - 0 1", -50},
		{"4k3/1r5R/8/3p4/8/4K3/8/8 b - - 0 1", 50},
		{"4k3/1r5R/8/3p4/8/4K3/8/8 w - - 0 1", -50},
	} {
		r, err := Score(labelledOf([]Position{endingAt(t, c.fen, 0, Draw, 50)}), constant(50))
		if err != nil {
			t.Fatal(err)
		}
		kept := &r.sections[UpToFiveMen].kept
		if got := kept.meanSigned(Baseline); got != c.want || kept.meanSigned(Net) != c.want {
			t.Errorf("%s scored 50 by the side to move: signed %g, want %g", c.fen, got, c.want)
		}
	}
}
