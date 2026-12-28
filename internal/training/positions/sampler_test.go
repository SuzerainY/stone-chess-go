package positions

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

const (
	testGames      = 60
	testGamePlies  = 160
	testWalkSeed   = 7
	shuffleKnights = "g1f3 g8f6 f3g1 f6g8 "
)

var (
	testRecipe   = selfplay.Recipe{Seed: 1, RandomPlies: selfplay.PlyRange{Min: 8, Max: 8}}
	scorePattern = []int{0, search.MateBound, 35, -search.MateBound, -12}
)

func walkGame(number uint64) selfplay.Game {
	source := chess.NumberedSplitMix(testWalkSeed, number)
	p := board.StartPosition()
	g := selfplay.Game{Number: number, Starts: 1, Ending: selfplay.Checkmate}
	for range testGamePlies {
		var legal board.MoveList
		p.GenerateLegal(&legal)
		if legal.Len() == 0 {
			break
		}
		m := legal.Moves()[source.Below(legal.Len())]
		g.Moves = append(g.Moves, m)
		p.Make(m)
	}
	for i := range max(len(g.Moves)-testRecipe.RandomPlies.Min, 0) {
		g.Labels = append(g.Labels, selfplay.Label{Score: scorePattern[i%len(scorePattern)]})
	}
	return g
}

func gameOf(t *testing.T, number uint64, moves string) selfplay.Game {
	t.Helper()
	p := board.StartPosition()
	g := selfplay.Game{Number: number, Starts: 1, Ending: selfplay.Repetition}
	for i, text := range strings.Fields(moves) {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			t.Fatal(err)
		}
		g.Moves = append(g.Moves, m)
		p.Make(m)
		if i >= testRecipe.RandomPlies.Min {
			g.Labels = append(g.Labels, selfplay.Label{})
		}
	}
	return g
}

func walkGames() []selfplay.Game {
	games := make([]selfplay.Game, testGames)
	for i := range games {
		games[i] = walkGame(uint64(i))
	}
	return games
}

func lines(s *Sampler, games []selfplay.Game) []string {
	var out []string
	for i := range games {
		for _, l := range s.Sample(&games[i]) {
			out = append(out, l.Line())
		}
	}
	return out
}

func playedAt(g *selfplay.Game, ply int) played {
	p := board.StartPosition()
	for _, m := range g.Moves[:ply] {
		p.Make(m)
	}
	return played{position: &p, move: g.Moves[ply], score: g.Labels[ply-testRecipe.RandomPlies.Min].Score}
}

func TestADrawTakesPassedPositionsAfterTheOpeningAtLeastTheGapApart(t *testing.T) {
	s := NewSampler(&testRecipe)
	for _, g := range walkGames() {
		drawn := s.draw(g.Number, s.candidates(&g), len(g.Moves))
		if len(drawn) > PerGame {
			t.Fatalf("game %d: %d drawn, want at most %d", g.Number, len(drawn), PerGame)
		}
		for i, c := range drawn {
			x := playedAt(&g, c.ply)
			if c.ply < OpeningPlies || verdictOf(&x) != Passed {
				t.Fatalf("game %d: drew ply %d, which is in the opening or refused", g.Number, c.ply)
			}
			if i > 0 && c.ply-drawn[i-1].ply < MinPlyGap {
				t.Fatalf("game %d: drew plies %d and %d", g.Number, drawn[i-1].ply, c.ply)
			}
		}
	}
}

func TestAGameWithThreeCandidatesForEachSlotFillsEverySlot(t *testing.T) {
	s := NewSampler(&testRecipe)
	filled := 0
	for _, g := range walkGames() {
		candidates := s.candidates(&g)
		if len(candidates) < 3*PerGame {
			continue
		}
		if drawn := s.draw(g.Number, candidates, len(g.Moves)); len(drawn) != PerGame {
			t.Fatalf("game %d: %d of %d candidates drawn, want %d", g.Number, len(drawn), len(candidates), PerGame)
		}
		filled++
	}
	if filled == 0 {
		t.Fatal("no game had enough candidates to test")
	}
}

func TestTheSampleIsAPureFunctionOfTheGames(t *testing.T) {
	games := walkGames()
	first, second := lines(NewSampler(&testRecipe), games), lines(NewSampler(&testRecipe), games)
	if len(first) == 0 || !slices.Equal(first, second) {
		t.Fatalf("%d and %d lines from the same games, or none", len(first), len(second))
	}
}

func TestTheGamesNumberChoosesItsDraw(t *testing.T) {
	g := walkGame(0)
	s := NewSampler(&testRecipe)
	draws := map[string]bool{}
	for number := range uint64(testGames) {
		var plies []byte
		for _, c := range s.draw(number, s.candidates(&g), len(g.Moves)) {
			plies = append(plies, byte(c.ply))
		}
		draws[string(plies)] = true
	}
	if len(draws) < testGames/2 {
		t.Errorf("%d games numbered differently gave %d draws", testGames, len(draws))
	}
}

func TestEveryLineIsAFENAndTheGamesResult(t *testing.T) {
	games := walkGames()
	s := NewSampler(&testRecipe)
	for i := range games {
		for _, l := range s.Sample(&games[i]) {
			fen, result, ok := strings.Cut(strings.TrimSuffix(l.Line(), "\n"), " "+games[i].Result().String())
			if _, err := board.ParseFEN(fen); err != nil || !ok || result != "" {
				t.Fatalf("line %q: want a FEN and %v, %v", l.Line(), games[i].Result(), err)
			}
		}
	}
}

func TestNoPositionOrColourFlipIsKeptTwice(t *testing.T) {
	games := append(walkGames(), walkGames()...)
	for i := range games {
		games[i].Number = uint64(i)
	}
	s := NewSampler(&testRecipe)
	keys := map[string]bool{}
	for _, line := range lines(s, games) {
		key := lineKey(t, line)
		if keys[key] {
			t.Fatalf("%q kept twice", key)
		}
		keys[key] = true
	}
	if s.Counts.Repeated == 0 {
		t.Error("games played twice repeated no position")
	}
}

func TestAPositionMetAgainInAGameIsOneCandidate(t *testing.T) {
	g := gameOf(t, 1, strings.Repeat(shuffleKnights, 2*OpeningPlies/len(strings.Fields(shuffleKnights))))
	s := NewSampler(&testRecipe)
	candidates := s.candidates(&g)
	keys := map[string]bool{}
	for _, c := range candidates {
		keys[c.key] = true
	}
	if len(keys) != len(candidates) || s.Counts.Repeated == 0 {
		t.Errorf("%d candidates with %d keys, %d repeated", len(candidates), len(keys), s.Counts.Repeated)
	}
}

func TestAGameWithNoResultGivesNoPositions(t *testing.T) {
	g := walkGame(1)
	g.Ending = selfplay.PlyCap
	s := NewSampler(&testRecipe)
	if kept := s.Sample(&g); len(kept) != 0 || s.Counts.Unfinished != 1 {
		t.Errorf("%d positions from an unfinished game, %d unfinished", len(kept), s.Counts.Unfinished)
	}
}

func TestEveryTenthGameByNumberIsHeldOut(t *testing.T) {
	for number := range uint64(3 * HeldOutEvery) {
		want := Train
		if number%HeldOutEvery == 0 {
			want = HeldOut
		}
		if got := SetOf(&selfplay.Game{Number: number}); got != want {
			t.Errorf("game %d in %v, want %v", number, got, want)
		}
	}
}

func TestTheCountsAddUp(t *testing.T) {
	games := walkGames()
	s := NewSampler(&testRecipe)
	kept := len(lines(s, games))
	considered := 0
	for _, g := range games {
		considered += max(len(g.Moves)-OpeningPlies, 0)
	}
	c := s.Counts
	verdicts := 0
	for _, n := range c.Verdicts {
		verdicts += n
	}
	sets := c.Kept[Train] + c.Kept[HeldOut]
	if c.Games != len(games) || verdicts != considered || sets != kept || c.Kept[HeldOut] == 0 {
		t.Errorf("counts %+v for %d games, %d positions considered and %d kept", c, len(games), considered, kept)
	}
}

func TestAPositionHeldOutIsNeverKeptForTraining(t *testing.T) {
	var games []selfplay.Game
	for _, g := range walkGames() {
		heldOut, train := g, g
		heldOut.Number, train.Number = g.Number*HeldOutEvery, g.Number*HeldOutEvery+1
		games = append(games, heldOut, train)
	}
	s := NewSampler(&testRecipe)
	var sets [NumSets]map[string]bool
	for i := range sets {
		sets[i] = map[string]bool{}
	}
	for i := range games {
		for _, l := range s.Sample(&games[i]) {
			p := positionOf(t, l.FEN)
			sets[SetOf(&games[i])][keyOf(p.FEN(), p.Side())] = true
		}
	}
	for key := range sets[Train] {
		if sets[HeldOut][key] {
			t.Fatalf("%q is in both sets", key)
		}
	}
	if len(sets[HeldOut]) == 0 || s.Counts.Repeated == 0 {
		t.Fatal("no held-out position was met again in training")
	}
}

func startsRecipe() selfplay.Recipe {
	r := testRecipe
	r.Starts = selfplay.StartSet{SHA256: strings.Repeat("0f", 32), Count: testGames}
	return r
}

func TestAnAttackingGameIsSampledFromTwoPliesAfterItsStart(t *testing.T) {
	const attackPrefix = 20
	r := startsRecipe()
	attacking := walkGame(selfplay.HalfBlock + 1)
	attacking.Labels = attacking.Labels[attackPrefix-r.RandomPlies.Min:]
	for _, tt := range []struct {
		g     selfplay.Game
		first int
	}{{walkGame(1), OpeningPlies}, {attacking, attackPrefix + AfterStartPlies}} {
		s := NewSampler(&r)
		s.candidates(&tt.g)
		judged := 0
		for _, n := range s.Counts.Verdicts {
			judged += n
		}
		if len(tt.g.Moves) <= tt.first || judged != len(tt.g.Moves)-tt.first {
			t.Errorf("game %d: %d of %d plies judged, want those from ply %d",
				tt.g.Number, judged, len(tt.g.Moves), tt.first)
		}
	}
}

func TestEachHalfOfAStartsRunHoldsOutOneGameInTenAndItsStarts(t *testing.T) {
	const games = 2000
	r := startsRecipe()
	var sets [2][NumSets]int
	for n := range uint64(games) {
		g := selfplay.Game{Number: n}
		half := indicatorOf(r.Attacking(n))
		sets[half][SetOf(&g)]++
		if r.Attacking(n) && (SetOf(&g) == HeldOut) != (selfplay.StartIndex(n)%HeldOutEvery == 0) {
			t.Fatalf("attacking game %d, start %d, is in the %v set", n, selfplay.StartIndex(n), SetOf(&g))
		}
	}
	for half, s := range sets {
		if s[HeldOut]*HeldOutEvery != games/2 || s[Train]+s[HeldOut] != games/2 {
			t.Errorf("half %d: %v", half, s)
		}
	}
}

func indicatorOf(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestAFollowingSamplerKeepsNoPositionAnEarlierRunKept(t *testing.T) {
	games := walkGames()
	first := NewSampler(&testRecipe)
	kept := lines(first, games)
	before := first.Counts
	next := first.Following(&testRecipe)
	again := lines(next, games)
	if len(kept) == 0 || len(again) == 0 || next.Counts.Repeated == 0 {
		t.Errorf("%d kept, then %d with %d repeated", len(kept), len(again), next.Counts.Repeated)
	}
	keys := map[string]bool{}
	for _, line := range kept {
		keys[lineKey(t, line)] = true
	}
	for _, line := range again {
		if keys[lineKey(t, line)] {
			t.Errorf("%q, or its colour flip, kept by both runs", line)
		}
	}
	if first.Counts != before || next.Counts.Games != len(games) {
		t.Errorf("the runs' counts are not their own: %+v and %+v", first.Counts, next.Counts)
	}
}

func lineKey(t *testing.T, line string) string {
	t.Helper()
	p := positionOf(t, strings.Join(strings.Fields(line)[:6], " "))
	return keyOf(p.FEN(), p.Side())
}
