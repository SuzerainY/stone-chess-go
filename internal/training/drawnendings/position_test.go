package drawnendings

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
)

const (
	rookPawnFEN  = "8/8/4k3/8/3P4/8/1R6/4K2r w - - 0 1"
	rooksFEN     = "8/8/4k3/8/8/8/1r6/4K2R w - - 0 1"
	sevenMenFEN  = "8/5p2/4k3/8/3P4/1P6/1R6/4K2r w - - 0 1"
	labelledHead = "evaluation " + imbalance.BaselineEvaluation + "\n"
)

func endingAt(t testing.TB, fen string, game uint64, c Category, baseline int) Position {
	t.Helper()
	p := mustParse(t, fen)
	return Position{Signature: SignatureOf(&p), Game: game, FEN: fen, Category: c, Baseline: baseline}
}

func TestAFileReadBackIsTheFileWritten(t *testing.T) {
	labelled := []Position{
		endingAt(t, rookPawnFEN, 7, Draw, -12),
		endingAt(t, sevenMenFEN, 1<<40, CursedWin, 431),
	}
	unlabelledPositions := []Position{
		endingAt(t, rookPawnFEN, 7, Unknown, 0),
		endingAt(t, sevenMenFEN, 1<<40, Unknown, 0),
	}
	for _, f := range []File{{Positions: unlabelledPositions}, {Labelled: true, Positions: labelled}} {
		got, err := Parse(f.Format())
		if err != nil {
			t.Fatal(err)
		}
		if got.Format() != f.Format() || got.Labelled != f.Labelled || len(got.Positions) != len(f.Positions) {
			t.Fatalf("read back %+v from\n%s", got, f.Format())
		}
		for i := range got.Positions {
			if got.Positions[i] != f.Positions[i] {
				t.Errorf("read back %+v, want %+v", got.Positions[i], f.Positions[i])
			}
		}
	}
}

func TestParseRefusesAnyOtherLine(t *testing.T) {
	for _, c := range []struct {
		text string
		want error
	}{
		{"KRPvKR\t7\n", ErrCells},
		{"KRPvKR\t7\t" + rookPawnFEN + "\tdraw\t0\n", ErrCells},
		{"KRPvKR\t07\t" + rookPawnFEN + "\n", ErrGame},
		{"KRPvKR\t-1\t" + rookPawnFEN + "\n", ErrGame},
		{"KRvKR\t7\t" + rookPawnFEN + "\n", ErrSignature},
		{"KRPvKR\t7\t8/8/4k3/8/3P4/8/1R6/4K2r w - - 0  1\n", ErrFEN},
		{"KRvK\t7\t4k3/8/8/8/8/8/8/R3K3 w Q - 0 1\n", ErrNotEnding},
		{labelledHead + "KRPvKR\t7\t" + rookPawnFEN + "\tsure-draw\t0\n", ErrCategory},
		{labelledHead + "KRPvKR\t7\t" + rookPawnFEN + "\tdraw\t+3\n", ErrScore},
		{labelledHead + "KRPvKR\t7\t" + rookPawnFEN + "\tdraw\n", ErrCells},
		{"evaluation 00\nKRPvKR\t7\t" + rookPawnFEN + "\tdraw\t0\n", ErrEvaluation},
	} {
		if _, err := Parse(c.text); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.text, err, c.want)
		}
	}
}

func FuzzParseReadsBackWhatItWrites(f *testing.F) {
	f.Add("KRPvKR\t7\t" + rookPawnFEN + "\n")
	f.Add(labelledHead + "KRvKR\t3\t" + rooksFEN + "\tdraw\t-5\n")
	f.Add(labelledHead + "KRPPvKRP\t9\t" + sevenMenFEN + "\tblessed-loss\t120\n")
	f.Add("evaluation \n")
	f.Add("")
	f.Fuzz(func(t *testing.T, text string) {
		file, err := Parse(text)
		if err != nil {
			return
		}
		again, err := Parse(file.Format())
		if err != nil || again.Format() != file.Format() {
			t.Fatalf("%q read as %q, which reads back as %q, %v", text, file.Format(), again.Format(), err)
		}
	})
}
