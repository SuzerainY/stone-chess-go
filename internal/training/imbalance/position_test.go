package imbalance

import (
	"errors"
	"reflect"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	unlabelledFile = "queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\n" +
		"queen-vs-three-minors\tgauntlet\t" + queenVsThreeMinorsFEN + "\n"
	labelledFile = "evaluation " + BaselineEvaluation + "\n" +
		"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t1000 0 0\t-35\n" +
		"queen-vs-three-minors\tgauntlet\t" + queenVsThreeMinorsFEN + "\t120 700 180\t412\n"
	labelledLine = "queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN
)

func TestAProbeFileReadsBackAsWritten(t *testing.T) {
	for _, c := range []struct {
		text string
		want File
	}{
		{unlabelledFile, File{Positions: []Position{
			{Class: netdata.QueenVsTwoRooks, Source: SelfPlaySource, FEN: queenVsTwoRooksFEN},
			{Class: netdata.QueenVsThreeMinors, Source: testSource, FEN: queenVsThreeMinorsFEN},
		}}},
		{labelledFile, File{Evaluation: BaselineEvaluation, Positions: []Position{
			{
				Class: netdata.QueenVsTwoRooks, Source: SelfPlaySource, FEN: queenVsTwoRooksFEN,
				WDL: uciclient.WDL{Win: 1000}, Baseline: -35,
			},
			{
				Class: netdata.QueenVsThreeMinors, Source: testSource, FEN: queenVsThreeMinorsFEN,
				WDL: uciclient.WDL{Win: 120, Draw: 700, Loss: 180}, Baseline: 412,
			},
		}}},
	} {
		f, err := Parse(c.text)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(f, c.want) {
			t.Fatalf("read %+v, want %+v", f, c.want)
		}
		if got := f.Format(); got != c.text {
			t.Fatalf("wrote %q, want %q", got, c.text)
		}
	}
}

func TestParseRefusesAMalformedLine(t *testing.T) {
	header := "evaluation " + BaselineEvaluation + "\n"
	for _, c := range []struct {
		text string
		want error
	}{
		{"queen-vs-two-rooks\tself-play\n", ErrCells},
		{labelledLine + "\t1000 0 0\t0\n", ErrCells},
		{header + labelledLine + "\n", ErrCells},
		{header + labelledLine + "\t1000 0 0\n", ErrCells},
		{"none\tself-play\t" + queenVsTwoRooksFEN + "\n", ErrClass},
		{"queen-vs-two-rooks\t\t" + queenVsTwoRooksFEN + "\n", ErrSource},
		{"queen-vs-two-rooks\tself play\t" + queenVsTwoRooksFEN + "\n", ErrSource},
		{"queen-vs-two-rooks\tself-play\t1r2k2r/ppp5/8/8/8/8/PPP5/3QK3 w - - 00 1\n", ErrFEN},
		{"queen-vs-three-minors\tself-play\t" + queenVsTwoRooksFEN + "\n", ErrNotInIt},
		{header + labelledLine + "\t1000 0\t0\n", ErrWDL},
		{header + labelledLine + "\t999 0 0\t0\n", ErrWDL},
		{header + labelledLine + "\t+1000 0 0\t0\n", ErrWDL},
		{header + labelledLine + "\t1000 0 00\t0\n", ErrWDL},
		{header + labelledLine + "\t1000 0 0\t+5\n", ErrScore},
		{header + labelledLine + "\t1000 0 0\t2147483648\n", ErrScore},
		{"evaluation \n" + labelledLine + "\t1000 0 0\t0\n", ErrEvaluation},
		{"evaluation a b\n" + labelledLine + "\t1000 0 0\t0\n", ErrEvaluation},
	} {
		if _, err := Parse(c.text); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.text, err, c.want)
		}
	}
}

func FuzzAProbeFileThatParsesFormatsToItself(f *testing.F) {
	f.Add(unlabelledFile)
	f.Add(labelledFile)
	f.Add("evaluation x\nrook-vs-bishop-and-knight\tsprt\t2b1k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1" +
		"\t65535 0 0\t-2147483648\n")
	f.Add("exchange-for-a-pawn\tltc\t4kn2/pppp4/8/8/8/8/PPP5/R3K3 b - - 99 200\r\n")
	f.Add("evaluation x\n")
	f.Add("\n\n")
	f.Fuzz(func(t *testing.T, text string) {
		file, err := Parse(text)
		if err != nil {
			return
		}
		again, err := Parse(file.Format())
		if err != nil || !reflect.DeepEqual(again, file) {
			t.Fatalf("%q parses to %+v, which formats and parses to %+v, %v", text, file, again, err)
		}
	})
}
