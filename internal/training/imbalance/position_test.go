package imbalance

import (
	"errors"
	"reflect"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

var probeFile = "queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\n" +
	"queen-vs-three-minors\tgauntlet\t" + queenVsThreeMinorsFEN + "\t120 700 180\n"

func TestAProbeFileReadsBackAsWritten(t *testing.T) {
	positions, err := Parse(probeFile)
	if err != nil {
		t.Fatal(err)
	}
	want := []Position{
		{Class: netdata.QueenVsTwoRooks, Source: SelfPlaySource, FEN: queenVsTwoRooksFEN},
		{
			Class: netdata.QueenVsThreeMinors, Source: testSource, FEN: queenVsThreeMinorsFEN,
			WDL: uciclient.WDL{Win: 120, Draw: 700, Loss: 180}, Labelled: true,
		},
	}
	if !reflect.DeepEqual(positions, want) {
		t.Fatalf("read %+v, want %+v", positions, want)
	}
	if got := Format(positions); got != probeFile {
		t.Fatalf("wrote %q, want %q", got, probeFile)
	}
}

func TestParseRefusesAMalformedLine(t *testing.T) {
	for _, c := range []struct {
		line string
		want error
	}{
		{"queen-vs-two-rooks\tself-play", ErrCells},
		{"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t1000 0 0\textra", ErrCells},
		{"none\tself-play\t" + queenVsTwoRooksFEN, ErrClass},
		{"queen-vs-two-rooks\t\t" + queenVsTwoRooksFEN, ErrSource},
		{"queen-vs-two-rooks\tself play\t" + queenVsTwoRooksFEN, ErrSource},
		{"queen-vs-two-rooks\tself-play\t1r2k2r/ppp5/8/8/8/8/PPP5/3QK3 w - - 00 1", ErrFEN},
		{"queen-vs-three-minors\tself-play\t" + queenVsTwoRooksFEN, ErrNotInIt},
		{"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t1000 0", ErrWDL},
		{"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t999 0 0", ErrWDL},
		{"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t+1000 0 0", ErrWDL},
		{"queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t1000 0 00", ErrWDL},
	} {
		if _, err := Parse(c.line + "\n"); !errors.Is(err, c.want) {
			t.Errorf("%q: %v, want %v", c.line, err, c.want)
		}
	}
}

func FuzzAProbeFileThatParsesFormatsToItself(f *testing.F) {
	f.Add(probeFile)
	f.Add("queen-vs-two-rooks\tself-play\t" + queenVsTwoRooksFEN + "\t0 0 1000")
	f.Add("rook-vs-bishop-and-knight\tsprt\t2b1k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1\t65535 0 0\n")
	f.Add("exchange-for-a-pawn\tltc\t4kn2/pppp4/8/8/8/8/PPP5/R3K3 b - - 99 200\r\n")
	f.Add("\n\n")
	f.Fuzz(func(t *testing.T, text string) {
		positions, err := Parse(text)
		if err != nil {
			return
		}
		again, err := Parse(Format(positions))
		if err != nil || !reflect.DeepEqual(again, positions) {
			t.Fatalf("%q parses to %+v, which formats and parses to %+v, %v", text, positions, again, err)
		}
	})
}
