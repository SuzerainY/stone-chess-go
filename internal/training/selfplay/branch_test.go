package selfplay

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	planDraws     = 20_000
	planTolerance = 0.015
	branchGames   = 12
)

const lockedAtSeventeen = "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8 " +
	"e2e4 e7e6 d2d4 d7d5 e4e5 g8e7 g1f3 e7g8 f3g1 g8e7 g1f3 e7g8 f3g1 g8e7 g1f3 e7g8 f3g1 g8e7 g1f3 e7g8"

func TestQualifyingPliesAreThePositionsOfEachKindBeforePliesSixteenToThirty(t *testing.T) {
	moves := testMoves(t, lockedAtSeventeen)
	plies := QualifyingPlies(moves)
	want := [startkinds.NumKinds][]int{startkinds.Ordinary: {16}, startkinds.Locked: pliesFrom(17, LastForkPly)}
	if !reflect.DeepEqual(plies, want) {
		t.Errorf("qualifying plies %v, want %v", plies, want)
	}
	short := QualifyingPlies(moves[:20])
	if want := pliesFrom(17, 19); !slices.Equal(short[startkinds.Locked], want) {
		t.Errorf("a game of 20 plies qualifies at %v, want %v", short[startkinds.Locked], want)
	}
}

func pliesFrom(first, last int) []int {
	var plies []int
	for ply := first; ply <= last; ply++ {
		plies = append(plies, ply)
	}
	return plies
}

func TestEachKindBranchesOnceAtItsRateAndTwiceOnlyAboveOne(t *testing.T) {
	plies := pliesFrom(FirstForkPly, LastForkPly)
	for _, rate := range []int{0, 2_500, RateScale, 15_000, MaxBranchRate} {
		r := testRecipe()
		r.BranchRates[startkinds.Locked] = rate
		var counts [forksPerBranch + 1]int
		for n := range uint64(planDraws) {
			source := chess.NumberedSplitMix(r.Seed^branchSalt, n)
			plan := r.planKind(nil, startkinds.Locked, plies, &source)
			counts[len(plan)]++
			if len(plan) == 2 && plan[0].forks[0] == plan[1].forks[0] {
				t.Fatalf("rate %d: two branches at ply %d", rate, plan[0].forks[0])
			}
		}
		once := float64(counts[1]+counts[2]) / planDraws
		twice := float64(counts[2]) / planDraws
		wantOnce, wantTwice := min(float64(rate)/RateScale, 1), max(float64(rate)/RateScale-1, 0)
		if !near(once, wantOnce) || !near(twice, wantTwice) {
			t.Errorf("rate %d: %.3f branch at least once and %.3f twice, want %.3f and %.3f", rate, once, twice,
				wantOnce, wantTwice)
		}
	}
}

func near(got, want float64) bool {
	return got >= want-planTolerance && got <= want+planTolerance
}

func TestBranchesOfOneKindNeverShareAQualifyingPosition(t *testing.T) {
	r := testRecipe()
	r.BranchRates[startkinds.Attacking] = MaxBranchRate
	for _, plies := range [][]int{{FirstForkPly}, {20, 21}, {20, 21, 22}, pliesFrom(FirstForkPly, LastForkPly)} {
		for n := range uint64(testGames) {
			source := chess.NumberedSplitMix(r.Seed^branchSalt, n)
			plan := r.planKind(nil, startkinds.Attacking, plies, &source)
			used := slices.Concat(planForks(plan)...)
			slices.Sort(used)
			if len(slices.Compact(used)) != len(slices.Concat(planForks(plan)...)) || len(plan) == 0 {
				t.Fatalf("qualifying plies %v planned as %v", plies, planForks(plan))
			}
		}
	}
}

func planForks(plan []plannedBranch) [][]int {
	forks := make([][]int, len(plan))
	for i := range plan {
		forks[i] = plan[i].forks
	}
	return forks
}

func branchRecipe() Recipe {
	r := testRecipe()
	r.BranchRates = [startkinds.NumKinds]int{startkinds.Attacking: MaxBranchRate, startkinds.Locked: MaxBranchRate}
	return r
}

func TestABranchFollowsItsParentFromAPlannedForkThenSearchesAfterTwoRandomPlies(t *testing.T) {
	r := branchRecipe()
	games := playGames(&r, nil, 0, branchGames, 3)
	branches := 0
	var parent *Game
	for i := range games {
		g := &games[i]
		if g.Kind == startkinds.Ordinary {
			parent = g
			continue
		}
		branches++
		if g.Number != parent.Number || g.Prefix() != g.Fork+BranchPlies ||
			!slices.Equal(g.Moves[:g.Fork], parent.Moves[:g.Fork]) || !plannedFor(&r, parent, g) {
			t.Errorf("branch %d%s at ply %d after %d starts does not follow game %d's plan", g.Number,
				kindLetters[g.Kind], g.Fork, g.Starts, parent.Number)
		}
	}
	if ordinary := len(games) - branches; ordinary != branchGames || branches == 0 {
		t.Errorf("%d games and %d branches from %d games", ordinary, branches, branchGames)
	}
}

func plannedFor(r *Recipe, parent, branch *Game) bool {
	plan, _ := r.branchPlan(parent)
	return slices.ContainsFunc(plan, func(b plannedBranch) bool {
		return b.allows(branch.Kind, branch.Fork, branch.Starts)
	})
}

const queenLostAtSix = "e2e4 e7e5 d1h5 b8c6 h5f7 e8f7 g1f3 g8f6"

func TestABranchRedrawsItsPliesThenTriesItsNextForkThenIsDropped(t *testing.T) {
	r := testRecipe()
	parent := Game{Moves: testMoves(t, queenLostAtSix)}
	pl := newPlayer(r.HashMB)
	source := chess.NumberedSplitMix(r.Seed, 0)
	lost := plannedBranch{kind: startkinds.Attacking, forks: []int{6, 1}}
	g, ok := pl.playBranch(&r, &parent, &lost, &source)
	if !ok || g.Fork != 1 || !lost.allows(g.Kind, g.Fork, g.Starts) {
		t.Errorf("a branch from a lost position then an even one: fork %d after %d starts, played %t", g.Fork,
			g.Starts, ok)
	}
	dropped, ok := pl.playBranch(&r, &parent, &plannedBranch{kind: startkinds.Attacking, forks: []int{6}}, &source)
	if ok || dropped.Starts != MaxBranchDraws {
		t.Errorf("a branch from only a lost position: played %t after %d starts", ok, dropped.Starts)
	}
}

func TestABranchMayFillOnlyTheStartsOfItsFork(t *testing.T) {
	b := plannedBranch{kind: startkinds.Locked, forks: []int{20, 24}}
	tests := []struct {
		kind         startkinds.Kind
		fork, starts int
		allowed      bool
		name         string
	}{
		{startkinds.Locked, 20, 1, true, "the first fork's first draw"},
		{startkinds.Locked, 20, MaxBranchDraws, true, "the first fork's last draw"},
		{startkinds.Locked, 20, MaxBranchDraws + 1, false, "the first fork after its draws"},
		{startkinds.Locked, 24, MaxBranchDraws + 1, true, "the second fork's first draw"},
		{startkinds.Locked, 24, MaxBranchDraws, false, "the second fork before the first's draws ran out"},
		{startkinds.Locked, 24, 2*MaxBranchDraws + 1, false, "the second fork after its draws"},
		{startkinds.Locked, 22, 1, false, "a fork not planned"},
		{startkinds.Attacking, 20, 1, false, "another kind"},
	}
	for _, tt := range tests {
		if b.allows(tt.kind, tt.fork, tt.starts) != tt.allowed {
			t.Errorf("%s: allowed %t", tt.name, !tt.allowed)
		}
	}
}

const shortGame = "%d 1 1-0 checkmate e2e4 e7e5 f1c4 b8c6 d1h5 a7a6 a2a3 g8f6 h5f7:31999"

func branchChunk(t *testing.T, r *Recipe) []Game {
	t.Helper()
	games := playGames(r, nil, 0, branchGames, 3)
	short, err := parseGame(fmt.Sprintf(shortGame, 0), r)
	if err != nil {
		t.Fatal(err)
	}
	return append(games, copiesNumbered([]Game{short}, GamesPerChunk-branchGames, branchGames)...)
}

func TestAChunkWithBranchesReadsBackAsWritten(t *testing.T) {
	r := branchRecipe()
	games := branchChunk(t, &r)
	got, err := ParseChunk(FormatChunk(games), &r, 0)
	if err != nil || !reflect.DeepEqual(got, games) {
		t.Fatalf("the chunk read back differs from the games written: %v", err)
	}
	dropped := slices.DeleteFunc(slices.Clone(games), func(g Game) bool { return g.Kind != startkinds.Ordinary })
	if _, err := ParseChunk(FormatChunk(dropped), &r, 0); err != nil {
		t.Errorf("the chunk without its branches: %v", err)
	}
}

func TestABranchIsReadOnlyWhereItsParentsPlanAllowsIt(t *testing.T) {
	r := branchRecipe()
	lines := strings.Split(strings.TrimSuffix(FormatChunk(branchChunk(t, &r)), "\n"), "\n")
	at := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(strings.Fields(line)[0], "a") })
	if at < 0 {
		t.Fatal("no attacking branch")
	}
	branch := strings.Fields(lines[at])
	tests := []struct {
		name  string
		lines []string
	}{
		{"before any game", slices.Concat(lines[at:at+1], lines[:at], lines[at+1:])},
		{"twice", slices.Insert(slices.Clone(lines), at, lines[at])},
		{"after another game", slices.Insert(slices.Delete(slices.Clone(lines), at, at+1), len(lines)-1, lines[at])},
		{"numbered as another game", replaced(lines, at, 0, renumbered(branch[0]))},
		{"of another kind", replaced(lines, at, 0, strings.Replace(branch[0], "a", "l", 1))},
		{"of an unknown kind", replaced(lines, at, 0, strings.Replace(branch[0], "a", "x", 1))},
		{"at another fork", replaced(lines, at, 1, "15")},
		{"after too many starts", replaced(lines, at, 2, "21")},
	}
	for _, tt := range tests {
		if _, err := ParseChunk(strings.Join(tt.lines, "\n")+"\n", &r, 0); !errors.Is(err, errBranch) {
			t.Errorf("a branch %s: %v, want %v", tt.name, err, errBranch)
		}
	}
	plain := testRecipe()
	if _, err := ParseChunk(strings.Join(lines, "\n")+"\n", &plain, 0); !errors.Is(err, errBranch) {
		t.Errorf("a branch in a run without branches: %v, want %v", err, errBranch)
	}
}

func renumbered(head string) string {
	number, letter := splitKind(head)
	return number + "1" + letter
}

func replaced(lines []string, at, field int, text string) []string {
	fields := strings.Fields(lines[at])
	fields[field] = text
	changed := slices.Clone(lines)
	changed[at] = strings.Join(fields, " ")
	return changed
}

func FuzzParseChunkWithBranches(f *testing.F) {
	r := branchRecipe()
	games := playGames(&r, nil, 0, 2, 2)
	for i := range games {
		f.Add(games[i].line())
	}
	f.Fuzz(func(t *testing.T, line string) {
		parent := games[0]
		c := chunkReader{recipe: &r, next: 1, games: []Game{parent}, parent: parent}
		c.planned, _ = r.branchPlan(&parent)
		if err := c.read(line); err != nil {
			return
		}
		g := c.games[len(c.games)-1]
		if g.line() != line {
			t.Fatalf("%q read as %q", line, g.line())
		}
	})
}

func TestAHeaderWithBranchRatesReadsBackWithItsLineAfterTheBook(t *testing.T) {
	r := bookRecipe(500)
	r.SoftNodes = 50
	r.BranchRates = [startkinds.NumKinds]int{startkinds.Attacking: 2_500, startkinds.Locked: 12_000}
	h := Header{Recipe: r, Engine: "e", Bench: 1, Evaluation: "ab"}
	text := h.Format()
	if !strings.HasSuffix(text, "\nbranch-rates 2500 12000\n") {
		t.Fatalf("header %q does not end with the branch rates", text)
	}
	if got, err := ParseHeader(text); err != nil || got != h {
		t.Fatalf("ParseHeader(%q) = %+v, %v", text, got, err)
	}
	book := text[strings.Index(text, "book"):strings.Index(text, "branch-rates")]
	swapped := strings.Replace(text, book, "", 1) + book
	if _, err := ParseHeader(swapped); err == nil {
		t.Errorf("ParseHeader(%q) read the branch rates before the book", swapped)
	}
	plain := testHeader()
	zero := strings.Replace(plain.Format(), "evaluation ab12\n", "evaluation ab12\nbranch-rates 0 0\n", 1)
	if _, err := ParseHeader(zero); err == nil {
		t.Errorf("ParseHeader(%q) read rates of zero written out", zero)
	}
}

func TestBranchRatesStayInRangeWithoutStartsAndBelowThePlyCap(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *Recipe)
	}{
		{"a negative rate", func(r *Recipe) { r.BranchRates[startkinds.Locked] = -1 }},
		{"a rate over two", func(r *Recipe) { r.BranchRates[startkinds.Attacking] = MaxBranchRate + 1 }},
		{"a rate for ordinary positions", func(r *Recipe) { r.BranchRates[startkinds.Ordinary] = 1 }},
		{"starts", func(r *Recipe) { r.Starts = startsRecipe(3).Starts }},
		{"a ply cap at the last branch's start", func(r *Recipe) { r.PlyCap = LastForkPly + BranchPlies }},
	}
	for _, tt := range tests {
		r := branchRecipe()
		tt.change(&r)
		if err := r.Validate(); !errors.Is(err, ErrBranchRate) {
			t.Errorf("%s: %v, want %v", tt.name, err, ErrBranchRate)
		}
	}
	r := branchRecipe()
	r.PlyCap = LastForkPly + BranchPlies + 1
	if err := r.Validate(); err != nil {
		t.Errorf("the highest rates and the lowest ply cap: %v", err)
	}
	plain := startsRecipe(3)
	plain.PlyCap = LastForkPly
	if err := plain.Validate(); err != nil {
		t.Errorf("a run with starts and a low ply cap but no branches: %v", err)
	}
}
