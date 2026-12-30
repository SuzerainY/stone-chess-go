package positiontypes

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

func TestANumbersLimitsAreWrittenAsTheRuleStatesThem(t *testing.T) {
	cases := []struct {
		n    Number
		want string
	}{
		{Number{What: "men", Value: 28, Min: 8, Max: NoMax}, "men 28 (at least 8)"},
		{Number{What: "legal moves", Value: 9, Min: NoMin, Max: 12}, "legal moves 9 (at most 12)"},
		{Number{What: "phase", Value: 24, Min: 17, Max: 24}, "phase 24 (17 to 24)"},
		{Number{What: "pawns", Value: 0, Min: 0, Max: 0}, "pawns 0 (exactly 0)"},
		{
			Number{What: "phase", Value: 22, Min: 17, Max: 24, Scale: "rooks count 2"},
			"phase 22 (17 to 24; rooks count 2)",
		},
		{
			Number{What: "pawns", Value: -1, Min: -1, Max: 1, Sides: &Sides{White: 5, Black: 6, Of: "white"}},
			"pawns: white 5, black 6; white's less black's -1 (-1 to 1)",
		},
		{
			Number{What: "points", Value: 1, Min: NoMin, Max: 1, Sides: &Sides{White: 39, Black: 38}},
			"points: white 39, black 38; difference 1 (at most 1)",
		},
	}
	for _, c := range cases {
		if got := c.n.Text(); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}

func TestATypesProofIsWrittenAfterItsNameWithEachSideNamed(t *testing.T) {
	var tagger Tagger
	a := tagger.Answer(sampleFEN, true)
	var b strings.Builder
	if err := writeText(&b, &a, nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(b.String(), "\n")
	want := "  isolated-queen-pawn: phase 24 (at least 9) | black: own d-pawns 1 (at least 1); " +
		"own pawns on files c and e 0 (exactly 0); pawn d5; no own pawn on c-file e-file"
	if !slices.Contains(lines, want) {
		t.Errorf("no line %q in\n%q", want, lines)
	}
}

func TestEachProofSaysWhatItsRuleChecked(t *testing.T) {
	text, err := os.ReadFile(filepath.Join("testdata", "proof-says.txt"))
	if err != nil {
		t.Fatal(err)
	}
	tags := make(map[string]Tag, NumTags)
	for tag := range NumTags {
		tags[tag.String()] = tag
	}
	for line := range strings.Lines(string(text)) {
		cells := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		tag, known := tags[cells[0]]
		if len(cells) != 3 || !known {
			t.Fatalf("malformed line %q", line)
		}
		if pr := proofOf(t, cells[1], tag); !strings.Contains(pr.Text(), cells[2]) {
			t.Errorf("%s on %s: %q does not say %q", tag, cells[1], pr.Text(), cells[2])
		}
	}
}

func TestAPromotingCheckNamesThePieceItBecomes(t *testing.T) {
	p := mustParse(t, "7k/1P6/8/8/8/8/8/K7 w - - 0 1")
	var list board.MoveList
	p.GenerateLegal(&list)
	e := evidence{position: &p}
	var named []string
	for _, m := range list.Moves() {
		move := e.move(m)
		named = append(named, move.Text())
	}
	if !slices.Contains(named, "pawn b7-b8 promoting to queen") || !slices.Contains(named, "king a1-a2") {
		t.Errorf("moves named %q", named)
	}
}
