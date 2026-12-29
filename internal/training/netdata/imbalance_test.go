package netdata

import (
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	rateGroups    = 200000
	rateTolerance = 0.1
	reachingScan  = 2000
)

func TestImbalanceOfNamesEachClassForEitherSide(t *testing.T) {
	cases := []struct {
		name, fen string
		want      Imbalance
	}{
		{"the start position", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", NoImbalance},
		{"White's queen against two rooks", "1r2k2r/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1", QueenVsTwoRooks},
		{"Black's queen against two rooks", "3qk3/ppp5/8/8/8/8/PPP5/1R2K2R w - - 0 1", QueenVsTwoRooks},
		{"queen against two rooks a pawn down", "1r2k2r/ppp5/8/8/8/8/PP6/3QK3 w - - 0 1", QueenVsTwoRooks},
		{"queen against two rooks two pawns down", "1r2k2r/ppp5/8/8/8/8/P7/3QK3 w - - 0 1", NoImbalance},
		{"rook against bishop and knight", "2b1k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1", RookVsBishopAndKnight},
		{
			"rook against bishop and knight, queens on", "2bqk1n1/ppp5/8/8/8/8/PPP5/R2QK3 w - - 0 1",
			RookVsBishopAndKnight,
		},
		{"rook against two bishops", "2b1kb2/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1", NoImbalance},
		{"rook against two knights", "1n2k1n1/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1", NoImbalance},
		{"the exchange for a pawn", "4kn2/pppp4/8/8/8/8/PPP5/R3K3 w - - 0 1", ExchangeForAPawn},
		{"the exchange for a pawn, Black's rook", "r3k3/ppp5/8/8/8/8/PPPP4/4KN2 w - - 0 1", ExchangeForAPawn},
		{"the exchange for nothing", "4kn2/ppp5/8/8/8/8/PPP5/R3K3 w - - 0 1", NoImbalance},
		{"the exchange for two pawns", "4kn2/ppppp3/8/8/8/8/PPP5/R3K3 w - - 0 1", NoImbalance},
		{"queen against three minors", "1nb1kb2/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1", QueenVsThreeMinors},
		{"queen against two minors", "2b1kb2/ppp5/8/8/8/8/PPP5/3QK3 w - - 0 1", NoImbalance},
	}
	for _, c := range cases {
		p, err := board.ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		if got := ImbalanceOf(&p); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEachImbalanceHoldsOutItsShareOfTheGroups(t *testing.T) {
	for i := range NumImbalances {
		held := 0
		for group := range uint64(rateGroups) {
			held += indicator(heldOutForImbalance(i, group))
		}
		oneIn := imbalanceHeldOutOneIn[i]
		if oneIn == 0 {
			if held != 0 {
				t.Errorf("%v holds out %d groups, want none", i, held)
			}
			continue
		}
		want := float64(rateGroups) / float64(oneIn)
		if got := float64(held); got < want*(1-rateTolerance) || got > want*(1+rateTolerance) {
			t.Errorf("%v holds out %d of %d groups, want about %.0f", i, held, rateGroups, want)
		}
	}
}

func reachingGames(t *testing.T, s *Selector) []selfplay.Game {
	t.Helper()
	var games []selfplay.Game
	for n := range uint64(reachingScan) {
		g := walkGame(n, nil)
		if s.Imbalances(&g) != [NumImbalances]int(noPlies[:NumImbalances]) {
			games = append(games, g)
		}
	}
	if len(games) == 0 {
		t.Fatalf("no walk of %d reaches an imbalance", reachingScan)
	}
	return games
}

func TestTheFirstImbalancePlyFollowsFourPliesInTheClassAndPasses(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	for _, g := range reachingGames(t, s) {
		positions := positionsOf(&g)
		for i, ply := range s.Imbalances(&g) {
			if ply != NoPly {
				checkFirstImbalancePly(t, &g, positions, Imbalance(i), ply)
			}
		}
	}
}

func checkFirstImbalancePly(t *testing.T, g *selfplay.Game, positions []board.Position, i Imbalance, ply int) {
	t.Helper()
	for back := range ImbalancePlies + 1 {
		if got := ImbalanceOf(&positions[ply-back]); got != i {
			t.Fatalf("game %d: ply %d is %v's first, but ply %d is %v", g.Number, ply, i, ply-back, got)
		}
	}
	label := &g.Labels[ply-g.Prefix()]
	if v := verdictOf(&played{&positions[ply], g.Moves[ply], label.Score, label.Cut}); v != Passed {
		t.Fatalf("game %d: ply %d is %v's first but its verdict is %v", g.Number, ply, i, v)
	}
}

func positionsOf(g *selfplay.Game) []board.Position {
	p := board.StartPosition()
	positions := make([]board.Position, 0, len(g.Moves))
	for _, m := range g.Moves {
		positions = append(positions, p)
		p.Make(m)
	}
	return positions
}

func heldOutNumber(t *testing.T, i Imbalance) uint64 {
	t.Helper()
	for n := range uint64(rateGroups) {
		if SetOf(n) == Train && heldOutForImbalance(i, n) {
			return n
		}
	}
	t.Fatalf("no training group below %d is held out for %v", rateGroups, i)
	return 0
}

func TestAGameHeldOutForAnImbalanceGivesTrainingNothingAndValidationItsPositions(t *testing.T) {
	train := newTestSelector(t, &testRecipe)
	var g selfplay.Game
	for _, reaching := range reachingGames(t, train) {
		if train.Imbalances(&reaching)[QueenVsTwoRooks] != NoPly {
			g = reaching
			break
		}
	}
	if g.Moves == nil {
		t.Fatalf("no walk of %d reaches %v", reachingScan, QueenVsTwoRooks)
	}
	g.Number = heldOutNumber(t, QueenVsTwoRooks)
	games := []selfplay.Game{g}
	if kept := selectAll(train, games); len(kept) != 0 {
		t.Fatalf("training kept %d positions of a game held out for %v", len(kept), QueenVsTwoRooks)
	}
	validation := train.Validation()
	if kept := selectAll(validation, games); len(kept) == 0 || validation.Counts.HeldOutFor[QueenVsTwoRooks] != 1 {
		t.Fatalf("validation kept %d positions, counted %d games held out for %v", len(kept),
			validation.Counts.HeldOutFor[QueenVsTwoRooks], QueenVsTwoRooks)
	}
}

func TestTheImbalanceRuleIsAPureFunctionOfTheGame(t *testing.T) {
	first, second := newTestSelector(t, &testRecipe), newTestSelector(t, &testRecipe)
	for _, g := range reachingGames(t, first) {
		a, ai := first.setOf(&g)
		b, bi := second.setOf(&g)
		if first.Imbalances(&g) != second.Imbalances(&g) || a != b || ai != bi {
			t.Fatalf("game %d: two selectors disagree on its imbalances or set", g.Number)
		}
	}
}

func heldAndPassing(positions []board.Position, moves []chess.Move, i Imbalance, ply int) bool {
	for back := range ImbalancePlies + 1 {
		if ply < back || ImbalanceOf(&positions[ply-back]) != i {
			return false
		}
	}
	return PositionVerdict(&positions[ply], moves[ply]) == Passed
}

func TestAnUnlabelledGameReachesAnImbalanceAtTheFirstHeldPlyThatPassesThePositionRules(t *testing.T) {
	s := newTestSelector(t, &testRecipe)
	for _, g := range reachingGames(t, s) {
		positions := positionsOf(&g)
		start := board.StartPosition()
		reached := ReachedImbalances(&start, g.Moves)
		for i := range NumImbalances {
			want := NoPly
			for ply := OpeningPlies; ply < len(g.Moves) && want == NoPly; ply++ {
				want = [2]int{NoPly, ply}[indicator(heldAndPassing(positions, g.Moves, i, ply))]
			}
			if reached[i] != want {
				t.Fatalf("game %d reaches %v at ply %d, want %d", g.Number, i, reached[i], want)
			}
		}
	}
}

type army struct {
	pawns, knights, bishops, rooks, queens int
}

var (
	armyBackRank  = [...]byte{'R', 'N', 'B', 'Q', 'K', 'B', 'N', 'R'}
	armySquares   = map[byte][]int{'R': {0, 7}, 'N': {1, 6}, 'B': {2, 5}, 'Q': {3}}
	sharedPattern = map[Imbalance]positiontags.Tag{
		QueenVsTwoRooks:       positiontags.QueenVsTwoRooks,
		RookVsBishopAndKnight: positiontags.RookVsBishopAndKnight,
		QueenVsThreeMinors:    positiontags.QueenVsThreeMinors,
	}
)

func armies() []army {
	var all []army
	for pawns := range 5 {
		for knights := range 3 {
			for bishops := range 3 {
				for rooks := range 3 {
					for queens := range 2 {
						all = append(all, army{pawns, knights, bishops, rooks, queens})
					}
				}
			}
		}
	}
	return all
}

func (a army) ranks() (string, string) {
	row := []byte("....K...")
	for piece, n := range map[byte]int{'R': a.rooks, 'N': a.knights, 'B': a.bishops, 'Q': a.queens} {
		for _, file := range armySquares[piece][:n] {
			row[file] = armyBackRank[file]
		}
	}
	return compressRank(row), compressRank([]byte(strings.Repeat("P", a.pawns) + strings.Repeat(".", 8-a.pawns)))
}

func compressRank(row []byte) string {
	var b strings.Builder
	empty := 0
	for _, c := range append(row, '/') {
		if c == '.' {
			empty++
			continue
		}
		if empty > 0 {
			b.WriteString(strconv.Itoa(empty))
			empty = 0
		}
		b.WriteByte(c)
	}
	return strings.TrimSuffix(b.String(), "/")
}

func armiesFEN(white, black army) string {
	whiteBack, whitePawns := white.ranks()
	blackBack, blackPawns := black.ranks()
	return strings.ToLower(blackBack) + "/" + strings.ToLower(blackPawns) + "/8/8/8/8/" + whitePawns + "/" +
		whiteBack + " w - - 0 1"
}

func checkSharedPatterns(t *testing.T, tagger *positiontags.Tagger, fen string) Imbalance {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	class, tags := ImbalanceOf(&p), tagger.Of(&p)
	for i, tag := range sharedPattern {
		if (class == i) != tags.Has(tag) {
			t.Errorf("%s: ImbalanceOf %s, tags %q", fen, class, tags)
		}
	}
	if class == ExchangeForAPawn && !tags.Has(positiontags.Exchange) {
		t.Errorf("%s: exchange-for-a-pawn without imb-exchange (tags %q)", fen, tags)
	}
	return class
}

func TestThePositionTagsAgreeWithEveryImbalancePatternTheyShare(t *testing.T) {
	var tagger positiontags.Tagger
	var seen [NumImbalances + 1]int
	all := armies()
	for _, white := range all {
		for _, black := range all {
			seen[checkSharedPatterns(t, &tagger, armiesFEN(white, black))]++
		}
	}
	for i := range NumImbalances {
		if seen[i] == 0 {
			t.Errorf("no position of %s", i)
		}
	}
}
