package openings

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	ruyLopez = "e2e4 e7e5 g1f3 b8c6 f1b5 a7a6 b5a4 g8f6 e1g1 f8e7"
	sicilian = "e2e4 c7c5"
)

func lineOf(t *testing.T, uci string) Line {
	t.Helper()
	moves, err := parseLine(uci)
	if err != nil {
		t.Fatal(err)
	}
	return newLine(moves)
}

func TestALineHoldsItsMovesAndFinalPosition(t *testing.T) {
	want := Line{
		UCI: ruyLopez,
		SAN: "1. e4 e5 2. Nf3 Nc6 3. Bb5 a6 4. Ba4 Nf6 5. O-O Be7",
		EPD: "r1bqk2r/1pppbppp/p1n2n2/4p3/B3P3/5N2/PPPP1PPP/RNBQ1RK1 w kq -",
	}
	if got := lineOf(t, ruyLopez); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatWritesOneLineARowInOrder(t *testing.T) {
	first, second := lineOf(t, ruyLopez), lineOf(t, sicilian)
	f := Format([]Line{first, second})
	if want := ruyLopez + "\n" + sicilian + "\n"; f.UCI != want {
		t.Errorf("UCI text %q, want %q", f.UCI, want)
	}
	if want := first.EPD + "\n" + second.EPD + "\n"; f.EPD != want {
		t.Errorf("EPD text %q, want %q", f.EPD, want)
	}
}

func TestThePGNReadsBackAsTheSameLines(t *testing.T) {
	want := []string{ruyLopez, sicilian}
	games, err := notation.ParseGames(Format([]Line{lineOf(t, ruyLopez), lineOf(t, sicilian)}).PGN)
	if err != nil || len(games) != len(want) {
		t.Fatalf("read %d games, %v, want %d", len(games), err, len(want))
	}
	for i := range games {
		moves := make([]string, len(games[i].Plies))
		for j := range moves {
			moves[j] = games[i].Plies[j].Move.String()
		}
		if got := strings.Join(moves, " "); got != want[i] || games[i].Result != "*" {
			t.Errorf("game %d is %q with result %q, want %q with *", i+1, got, games[i].Result, want[i])
		}
	}
}

func TestThePGNNamesNoPlayer(t *testing.T) {
	games, err := notation.ParseGames(Format([]Line{lineOf(t, ruyLopez)}).PGN)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{"White", "Black", "Site", "Round"} {
		if got := games[0].Tags[tag]; got != "?" {
			t.Errorf("tag %s is %q, want ?", tag, got)
		}
	}
}

func TestBadBooksAreRejected(t *testing.T) {
	tests := []struct {
		name, uci string
		want      error
	}{
		{"empty", "", errNoLines},
		{"blank row", ruyLopez + "\n\n" + ruyLopez + "\n", notation.ErrNoSuchMove},
		{"illegal move", "e2e4 e7e5 e4e5\n", notation.ErrNoSuchMove},
		{"two spaces", "e2e4  e7e5\n", notation.ErrNoSuchMove},
		{"carriage return", "e2e4 e7e5\r\n", notation.ErrNoSuchMove},
		{"king takes rook", "e2e4 e7e5 g1f3 b8c6 f1b5 a7a6 e1h1\n", notation.ErrNoSuchMove},
	}
	for _, tt := range tests {
		if _, err := ParseBook(tt.uci); !errors.Is(err, tt.want) {
			t.Errorf("%s: ParseBook = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func FuzzParsedBooksFormatToThemselves(f *testing.F) {
	for _, seed := range []string{"", "\n", ruyLopez, ruyLopez + "\n" + sicilian + "\n", "e2e4 e7e5 e1e2 e8e7\n"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, uci string) {
		parsed, err := ParseBook(uci)
		if err != nil {
			return
		}
		lines := make([]Line, len(parsed))
		for i, moves := range parsed {
			lines[i] = newLine(moves)
		}
		if got, want := Format(lines).UCI, strings.TrimSuffix(uci, "\n")+"\n"; got != want {
			t.Fatalf("%q is written back as %q", want, got)
		}
	})
}
