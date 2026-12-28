package notation

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const lichessBotGame = `[Event "casual blitz game"]
[Site "https://lichess.org/game/abcdefgh"]
[White "Alpha"]
[Black "Beta"]
[Result "1-0"]

1. e4 { [%clk 0:03:00] } 1... e5 { [%clk 0:03:00] } ( 1... e5 2. Nf3 Nc6
{ [%eval 0.10,7] } ) 2. Qh5 { [%clk 0:02:58] } 2... Nc6 { [%clk 0:02:57] }
3. Bc4 Nf6 4. Qxf7# 1-0
`

var sentinels = []error{
	ErrNoSuchMove, ErrUnterminatedComment, ErrMalformedTag, ErrStrayCharacter,
	ErrUnbalancedVariation, ErrVariationBeforeMove,
	board.ErrFieldCount, board.ErrPlacement, board.ErrSideToMove, board.ErrCastling, board.ErrEnPassant,
	board.ErrClock, board.ErrIllegalPosition,
}

func parseOne(t *testing.T, text string) Game {
	t.Helper()
	games, err := ParseGames(text)
	if err != nil {
		t.Fatalf("ParseGames: %v", err)
	}
	if len(games) != 1 {
		t.Fatalf("ParseGames read %d games, want 1", len(games))
	}
	return games[0]
}

func sans(g *Game) []string {
	var out []string
	for _, ply := range g.Plies {
		out = append(out, ply.SAN)
	}
	return out
}

func equalVariations(a, b *Variation) bool {
	return slices.Equal(a.SAN, b.SAN) && slices.Equal(a.Comments, b.Comments)
}

func movesOf(t *testing.T, text string) []string {
	t.Helper()
	g := parseOne(t, text)
	return sans(&g)
}

func TestParseGamesReadsALichessBotGamesMovesTagsAndResult(t *testing.T) {
	g := parseOne(t, lichessBotGame)
	if want := []string{"e4", "e5", "Qh5", "Nc6", "Bc4", "Nf6", "Qxf7#"}; !slices.Equal(sans(&g), want) {
		t.Errorf("moves %q, want %q", sans(&g), want)
	}
	if g.Tags["White"] != "Alpha" || g.Tags["Site"] != "https://lichess.org/game/abcdefgh" {
		t.Errorf("tags %v", g.Tags)
	}
	if g.Result != "1-0" || g.StartFEN != startFEN {
		t.Errorf("result %q from %q", g.Result, g.StartFEN)
	}
}

func TestParseGamesKeepsEachMovesComments(t *testing.T) {
	g := parseOne(t, lichessBotGame)
	want := [][]string{{"[%clk 0:03:00]"}, {"[%clk 0:03:00]"}, {"[%clk 0:02:58]"}, {"[%clk 0:02:57]"}, nil, nil, nil}
	for i, ply := range g.Plies {
		if !slices.Equal(ply.Comments, want[i]) {
			t.Errorf("ply %d comments %q, want %q", i+1, ply.Comments, want[i])
		}
	}
}

func TestAVariationBelongsToTheMoveBeforeIt(t *testing.T) {
	g := parseOne(t, lichessBotGame)
	want := Variation{SAN: []string{"e5", "Nf3", "Nc6"}, Comments: []string{"[%eval 0.10,7]"}}
	if got := g.Plies[1].Variations; len(got) != 1 || !equalVariations(&got[0], &want) {
		t.Errorf("second move's variations %+v, want %+v", got, want)
	}
	if got := g.Plies[0].Variations; len(got) != 0 {
		t.Errorf("first move's variations %+v, want none", got)
	}
}

func TestParseGamesPlaysTheMovesItReads(t *testing.T) {
	g := parseOne(t, lichessBotGame)
	p := position(t, g.StartFEN)
	for _, ply := range g.Plies {
		if want := legalMove(t, &p, ply.Move.String()); want != ply.Move {
			t.Fatalf("%s: move %v", ply.SAN, ply.Move)
		}
		p.Make(ply.Move)
	}
	if want := "r1bqkb1r/pppp1Qpp/2n2n2/4p3/2B1P3/8/PPPP1PPP/RNB1K1NR b KQkq - 0 4"; p.FEN() != want {
		t.Errorf("final position %s, want %s", p.FEN(), want)
	}
}

func TestParseGamesReadsEveryGameInTheText(t *testing.T) {
	games, err := ParseGames("[Event \"a\"]\n\n1. e4 e5 1/2-1/2\n\n[Event \"b\"]\n\n1. d4 *\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 2 || games[0].Tags["Event"] != "a" || games[1].Tags["Event"] != "b" {
		t.Fatalf("games %+v", games)
	}
	if games[0].Result != "1/2-1/2" || games[1].Result != "*" || len(games[1].Plies) != 1 {
		t.Errorf("results %q and %q, second game %d plies", games[0].Result, games[1].Result, len(games[1].Plies))
	}
}

func TestATagAfterMovesStartsTheNextGame(t *testing.T) {
	games, err := ParseGames("[Event \"a\"]\n1. e4\n[Event \"b\"]\n1. d4\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 2 || games[0].Plies[0].SAN != "e4" || games[1].Plies[0].SAN != "d4" {
		t.Errorf("games %+v", games)
	}
}

func TestParseGamesStartsFromTheFENTag(t *testing.T) {
	g := parseOne(t, "[SetUp \"1\"]\n[FEN \""+enPassantFEN+"\"]\n\n1. exd6 *")
	if g.StartFEN != enPassantFEN || g.Plies[0].Move.String() != "e5d6" {
		t.Errorf("start %q, move %v", g.StartFEN, g.Plies[0].Move)
	}
}

func TestMoveNumbersNeedNoSpaceAndMayStartWithBlack(t *testing.T) {
	if got := movesOf(t, "1.e4 e5 2.Nf3 Nc6 *"); !slices.Equal(got, []string{"e4", "e5", "Nf3", "Nc6"}) {
		t.Errorf("moves %q", got)
	}
	g := parseOne(t, "[FEN \""+foolsMateFEN+"\"]\n2...Qh4# 0-1")
	if got := sans(&g); !slices.Equal(got, []string{"Qh4#"}) {
		t.Errorf("moves %q", got)
	}
}

func TestGlyphsEscapesAndLineCommentsAreRead(t *testing.T) {
	g := parseOne(t, "%escaped line 1. d4\n1. e4 $1 e5 ; a line comment\n2. Nf3 *")
	if got := sans(&g); !slices.Equal(got, []string{"e4", "e5", "Nf3"}) {
		t.Errorf("moves %q", got)
	}
	if got := g.Plies[1].Comments; !slices.Equal(got, []string{"a line comment"}) {
		t.Errorf("comments %q", got)
	}
}

func TestCommentsBeforeTheFirstMoveBelongToTheGame(t *testing.T) {
	g := parseOne(t, "{ opening remark } 1. e4 *")
	if !slices.Equal(g.Comments, []string{"opening remark"}) || len(g.Plies[0].Comments) != 0 {
		t.Errorf("game comments %q, first move's %q", g.Comments, g.Plies[0].Comments)
	}
}

func TestNestedVariationsAreSkipped(t *testing.T) {
	g := parseOne(t, "1. e4 ( 1. d4 { kept } ( 1. c4 { dropped } ) d5 ) e5 *")
	got := g.Plies[0].Variations
	want := Variation{SAN: []string{"d4", "d5"}, Comments: []string{"kept"}}
	if len(got) != 1 || !equalVariations(&got[0], &want) {
		t.Errorf("variations %+v", got)
	}
	if !slices.Equal(sans(&g), []string{"e4", "e5"}) {
		t.Errorf("moves %q", sans(&g))
	}
}

func TestTagValuesUnescapeQuotesAndKeepBrackets(t *testing.T) {
	g := parseOne(t, `[Event "a \"b\" c"] [Site "x]y\\z"]`)
	if g.Tags["Event"] != `a "b" c` || g.Tags["Site"] != `x]y\z` {
		t.Errorf("tags %q", g.Tags)
	}
}

func TestParseGamesReportsWhereAndWhyItStopped(t *testing.T) {
	cases := []struct {
		name, text, where string
		want              error
	}{
		{"illegal move", "1. e4 e5 2. Ke3 *", "game 1, ply 3", ErrNoSuchMove},
		{"illegal move in the second game", "1. e4 *\n1. e5 *", "game 2, ply 1", ErrNoSuchMove},
		{"unterminated comment", "1. e4 { no end", "offset 6", ErrUnterminatedComment},
		{"tag without a value", "[Event]\n1. e4 *", "offset 0", ErrMalformedTag},
		{"unterminated tag", "[Event \"a", "offset 0", ErrMalformedTag},
		{"escape mark inside a line", "1. e4 %x\n *", "game 1, ply 2", ErrNoSuchMove},
		{"stray closing brace", "1. e4 } *", "offset 6", ErrStrayCharacter},
		{"stray closing bracket", "]", "offset 0", ErrStrayCharacter},
		{"unopened variation", "1. e4 ) *", "game 1, ply 2", ErrUnbalancedVariation},
		{"unclosed variation", "1. e4 ( 1. d4", "game 1", ErrUnbalancedVariation},
		{"tag inside a variation", "1. e4 ( 1. d4 [Event \"a\"] ) *", "game 1, ply 2", ErrUnbalancedVariation},
		{"variation before a move", "( 1. e4 ) 1. d4 *", "game 1, ply 1", ErrVariationBeforeMove},
		{"bad FEN tag", "[FEN \"8/8/8 w - - 0 1\"]\n1. e4 *", "game 1, ply 1", board.ErrPlacement},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseGames(c.text)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.where) {
				t.Errorf("ParseGames(%q) = %v, want %v at %q", c.text, err, c.want, c.where)
			}
		})
	}
}

func TestEmptyTextHasNoGames(t *testing.T) {
	if games, err := ParseGames(" \n\n"); err != nil || len(games) != 0 {
		t.Errorf("ParseGames = %v, %v", games, err)
	}
}

func FuzzParseGames(f *testing.F) {
	for _, s := range []string{
		lichessBotGame,
		"[Event \"a\"]\n\n1. e4 e5 1/2-1/2\n\n[Event \"b\"]\n\n1. d4 *\n",
		"[FEN \"" + underpromoFEN + "\"]\n1... gxf1=Q+ 2. Kxf1 Kd6 *",
		"1.e4 $1 e5 ; c\n%x\n2.Nf3 ( 2. Nc3 ( 2. f4 ) Nc6 ) Nc6 { [%clk 0:01:00] } *",
		`[Event "a \"b\""]` + "\n1. d4 d5 2. c4 dxc4 3. e4 b5 4. a4 c6 5. axb5 cxb5 6. Qf3 *",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		games, err := ParseGames(s)
		if err != nil {
			checkWrapsASentinel(t, s, err)
			return
		}
		for i := range games {
			checkReplays(t, &games[i])
		}
	})
}

func checkWrapsASentinel(t *testing.T, s string, err error) {
	t.Helper()
	for _, sentinel := range sentinels {
		if errors.Is(err, sentinel) {
			return
		}
	}
	t.Fatalf("ParseGames(%q) = %v, which wraps no sentinel", s, err)
}

func checkReplays(t *testing.T, g *Game) {
	t.Helper()
	if len(g.Plies) == 0 {
		return
	}
	p := position(t, g.StartFEN)
	for i, ply := range g.Plies {
		if m, err := ParseSAN(&p, ply.SAN); err != nil || m != ply.Move {
			t.Fatalf("ply %d: ParseSAN(%q) = %v, %v; want %v", i+1, ply.SAN, m, err, ply.Move)
		}
		if m, err := ParseSAN(&p, SAN(&p, ply.Move)); err != nil || m != ply.Move {
			t.Fatalf("ply %d: SAN of %v does not parse back: %v, %v", i+1, ply.Move, m, err)
		}
		p.Make(ply.Move)
	}
}
