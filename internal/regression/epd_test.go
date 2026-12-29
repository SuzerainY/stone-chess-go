package regression

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	startBoard = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq -"
	clocks     = ` hmvc 0; fmvn 1;`
	suitePath  = "testdata/suite.epd"
)

func uciMove(t *testing.T, p *board.Position, text string) chess.Move {
	t.Helper()
	m, err := notation.ParseUCI(p, text)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestParseSuiteReadsEveryField(t *testing.T) {
	suite := parse(t, "\n"+fiftyEPD+` c0 "played Kd6"; c9 "x;y";`+"\r\n\n")
	e := suite[0]
	if e.id != "fifty" || e.tag != fiftyMove || e.kind != avoidMove {
		t.Errorf("id %q, tag %v, kind %v; want fifty, fifty, am", e.id, e.tag, e.kind)
	}
	if got := e.position.FEN(); got != fiftyFEN {
		t.Errorf("position %q, want %q", got, fiftyFEN)
	}
	var texts []string
	for _, m := range e.moves {
		texts = append(texts, m.String())
	}
	if got, want := strings.Join(texts, " "), "e5d6 e5d5 h4g4 h3h2"; got != want {
		t.Errorf("moves %q, want %q", got, want)
	}
}

func TestParseSuiteAcceptsOperationsInAnyOrderAndSpacing(t *testing.T) {
	text := startBoard + `   tag open;id"start";fmvn 1 ;hmvc 0;  bm  e4+ ;`
	if e := parse(t, text)[0]; e.id != "start" || e.kind != bestMove || len(e.moves) != 1 {
		t.Errorf("parsed %+v", e)
	}
}

func TestParseSuiteRejectsMalformedSuites(t *testing.T) {
	full := startBoard + ` bm e4;` + clocks + ` id "a"; tag open;`
	cases := []struct {
		name, text string
		want       error
	}{
		{"empty", "", errEmpty},
		{"blank lines only", "\n \r\n", errEmpty},
		{"three board fields", "8/8/8/8/8/8/8/K6k w -", errBoardFields},
		{"operation without ;", full + " c0 \"x\"", errUnterminated},
		{"unknown opcode", full + " c10 \"x\";", errOpcode},
		{"empty operation", full + " ;", errNoOpcode},
		{"quoted opcode", full + ` "c0" "x";`, errNoOpcode},
		{"unclosed string", full + ` c0 "x;`, errOpenQuote},
		{"bm and am", full + " am d4;", errRepeated},
		{"id twice", full + ` id "b";`, errRepeated},
		{"no tag", startBoard + ` bm e4;` + clocks + ` id "a";`, errMissing},
		{"no clocks", startBoard + ` bm e4; id "a"; tag open;`, errMissing},
		{"no halfmove clock", startBoard + ` bm e4; fmvn 1; id "a"; tag open;`, errMissing},
		{"no fullmove number", startBoard + ` bm e4; hmvc 0; id "a"; tag open;`, errMissing},
		{"no id", startBoard + ` bm e4;` + clocks + ` tag open;`, errMissing},
		{"no move", startBoard + clocks + ` id "a"; tag open;`, errMissing},
		{"bm without moves", startBoard + ` bm;` + clocks + ` id "a"; tag open;`, errOperands},
		{"quoted move", startBoard + ` bm "e4";` + clocks + ` id "a"; tag open;`, errOperands},
		{"bare id", startBoard + ` bm e4;` + clocks + ` id a; tag open;`, errOperands},
		{"two tags", startBoard + ` bm e4;` + clocks + ` id "a"; tag open tac;`, errOperands},
		{"bare comment", full + " c0 x;", errOperands},
		{"empty id", startBoard + ` bm e4;` + clocks + ` id ""; tag open;`, errID},
		{"id with a tab", startBoard + ` bm e4;` + clocks + " id \"a\tb\"; tag open;", errID},
		{"unknown tag", startBoard + ` bm e4;` + clocks + ` id "a"; tag tactics;`, errTag},
		{"move twice", startBoard + ` bm e4 e4+;` + clocks + ` id "a"; tag open;`, errDuplicateMove},
		{"id used twice", full + "\n" + full, errDuplicateID},
		{"illegal move", startBoard + ` bm e5;` + clocks + ` id "a"; tag open;`, notation.ErrNoSuchMove},
		{"long algebraic move", startBoard + ` bm e2e4;` + clocks + ` id "a"; tag open;`, notation.ErrNoSuchMove},
		{"bad halfmove clock", startBoard + ` bm e4; hmvc x; fmvn 1; id "a"; tag open;`, board.ErrClock},
		{"bad board", "8/8/8/8/8/8/8 w - - bm e4;" + clocks + ` id "a"; tag open;`, board.ErrPlacement},
		{"no kings", "8/8/8/8/8/8/8/8 w - - bm e4;" + clocks + ` id "a"; tag open;`, board.ErrIllegalPosition},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if suite, err := ParseSuite(c.text); !errors.Is(err, c.want) {
				t.Errorf("ParseSuite(%q) = %d entries, %v; want %v", c.text, len(suite), err, c.want)
			}
		})
	}
}

func TestParseSuiteNamesTheLineOfAnError(t *testing.T) {
	_, err := ParseSuite(startEPD + "\n\n" + startBoard + " bm e5;")
	if err == nil || !strings.HasPrefix(err.Error(), "line 3: ") {
		t.Errorf("error %v, want it to start with line 3", err)
	}
}

func TestCommittedSuiteHasEveryVettedEntry(t *testing.T) {
	text, err := os.ReadFile(suitePath)
	if err != nil {
		t.Fatal(err)
	}
	suite := parse(t, string(text))
	var byKind [kinds]int
	var byTag [tags]int
	for i := range suite {
		byKind[suite[i].kind]++
		byTag[suite[i].tag]++
	}
	if len(suite) != 40 || byKind != [kinds]int{17, 23} || byTag != [tags]int{6, 13, 5, 6, 4, 5, 1} {
		t.Errorf("%d entries, by kind %v, by tag %v; want 40, [17 23], [6 13 5 6 4 5 1]", len(suite), byKind, byTag)
	}
}

func FuzzParseSuite(f *testing.F) {
	for _, seed := range []string{startEPD, fiftyEPD, twoSuite, startEPD + ` c0 "a;b";`, "", startBoard + " bm"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		suite, err := ParseSuite(text)
		if err != nil {
			checkWrapsASentinel(t, text, err)
			return
		}
		checkEntries(t, text, suite)
	})
}

func checkWrapsASentinel(t *testing.T, text string, err error) {
	t.Helper()
	for _, sentinel := range []error{
		errSuite, notation.ErrNoSuchMove, board.ErrFieldCount, board.ErrPlacement, board.ErrSideToMove,
		board.ErrCastling, board.ErrEnPassant, board.ErrClock, board.ErrIllegalPosition,
	} {
		if errors.Is(err, sentinel) {
			return
		}
	}
	t.Fatalf("ParseSuite(%q) error %v wraps no sentinel", text, err)
}

func checkEntries(t *testing.T, text string, suite []Entry) {
	t.Helper()
	ids := map[string]bool{}
	for i := range suite {
		e := &suite[i]
		if e.id == "" || ids[e.id] || len(e.moves) == 0 || e.kind >= kinds || e.tag >= tags {
			t.Fatalf("ParseSuite(%q) gave entry %d: %+v", text, i, e)
		}
		ids[e.id] = true
		for _, m := range e.moves {
			if got, err := notation.ParseUCI(&e.position, m.String()); err != nil || got != m {
				t.Fatalf("ParseSuite(%q) listed %v, not a legal move in %s", text, m, e.position.FEN())
			}
		}
	}
}
