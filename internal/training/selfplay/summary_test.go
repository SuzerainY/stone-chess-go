package selfplay

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const knightShuffle = "g1f3 g8f6 f3g1 f6g8 "

func shuffleOf(t *testing.T, plies int, ending Ending, starts int) Game {
	t.Helper()
	moves := testMoves(t, strings.Repeat(knightShuffle, plies/4+1))[:plies]
	return Game{Starts: starts, Moves: moves, Ending: ending}
}

func TestTheSummaryCountsResultsEndingsStartsLengthsAndRepeats(t *testing.T) {
	r := testRecipe()
	s := NewSummary(&r)
	s.Add([]Game{
		shuffleOf(t, 41, Checkmate, 1),
		shuffleOf(t, 40, Checkmate, 2),
		shuffleOf(t, 100, Repetition, 1),
	})
	s.Add([]Game{shuffleOf(t, 41, Checkmate, 1), shuffleOf(t, 60, PlyCap, 4)})
	want := []string{
		"games 5\n",
		"results 1-0 2 0-1 1 1/2-1/2 1 * 1\n",
		"white score 62.5% of the games with a result\n",
		"endings checkmate 3 stalemate 0 repetition 1 fifty-moves 0 material 0 ply-cap 1\n",
		"starts rejected 44.4%, 4 of 9\n",
		"starts rejected by kind standard 44.4% 4 of 9 book 0.0% 0 of 0 attacking 0.0% 0 of 0 locked 0.0% 0 of 0\n",
		"standard starts rejected by random plies 8 44.4% 4 of 9\n",
		"plies 50.0% 41, 90.0% 100, 99.0% 100, 99.9% 100, longest 100\n",
		"identical games 1, 20.00%\n",
		"mix standard 5 100.0% book 0 0.0% attacking 0 0.0% locked 0 0.0%\n",
		"attacking branches: qualifying 0 of 5 games 0.00%, rate for 10% none; " +
			"planned 0, written 0, dropped 0, redraws 0\n",
		"locked branches: qualifying 0 of 5 games 0.00%, rate for 5% none; " +
			"planned 0, written 0, dropped 0, redraws 0\n",
	}
	if got := s.Text(); got != strings.Join(want, "") {
		t.Fatalf("summary:\n%s\nwant:\n%s", got, strings.Join(want, ""))
	}
}

func TestTheSummaryCountsQualifyingGamesThePlannedBranchesAndThoseWritten(t *testing.T) {
	r := branchRecipe()
	s := NewSummary(&r)
	locked := testMoves(t, lockedAtSeventeen)
	branch := func(number uint64, starts int) Game {
		return Game{Number: number, Kind: startkinds.Locked, Starts: starts, Moves: locked, Ending: PlyCap}
	}
	shuffle := shuffleOf(t, len(locked), PlyCap, 1)
	shuffle.Number = 1
	s.Add([]Game{
		{Number: 0, Starts: 1, Moves: locked, Ending: PlyCap},
		branch(0, 3),
		shuffle,
		{Number: 2, Starts: 1, Moves: locked, Ending: PlyCap},
		branch(2, MaxBranchDraws+2),
		branch(2, 1),
	})
	want := "mix standard 3 50.0% book 0 0.0% attacking 0 0.0% locked 3 50.0%\n" +
		"attacking branches: qualifying 0 of 3 games 0.00%, rate for 10% none; " +
		"planned 0, written 0, dropped 0, redraws 0\n" +
		"locked branches: qualifying 2 of 3 games 66.67%, rate for 5% 882; " +
		"planned 4, written 3, dropped 1, redraws 13\n"
	if got := s.Text(); !strings.HasSuffix(got, want) {
		t.Fatalf("summary:\n%s\nwant it to end:\n%s", got, want)
	}
}

const mixParents = 40_000

func TestRatesFromTheQualifyingShareGiveTheTargetMix(t *testing.T) {
	r := bookRecipe(3)
	qualifying := [startkinds.NumKinds]int{startkinds.Attacking: 20, startkinds.Locked: 4}
	for _, kind := range BranchKinds {
		r.BranchRates[kind] = branchRate(kind, qualifying[kind], percent)
	}
	plies := pliesFrom(FirstForkPly, LastForkPly)
	var origins [numOrigins]int
	for n := range uint64(mixParents) {
		origins[r.originOf(&Game{Number: n})]++
		source := chess.NumberedSplitMix(r.Seed^branchSalt, n)
		for _, kind := range BranchKinds {
			if n%percent < uint64(qualifying[kind]) {
				origins[branchOrigins[kind]] += len(r.planKind(nil, kind, plies, &source))
			}
		}
	}
	want := [numOrigins]int{standardOrigin: 40, bookOrigin: 45, attackingOrigin: 10, lockedOrigin: 5}
	total := origins[standardOrigin] + origins[bookOrigin] + origins[attackingOrigin] + origins[lockedOrigin]
	for o, target := range want {
		if got := share(origins[o], total); got < float64(target)-1 || got > float64(target)+1 {
			t.Errorf("%s %.1f%% of the games, want %d%%", originTexts[o], got, target)
		}
	}
	if r.BranchRates[startkinds.Locked] <= RateScale {
		t.Errorf("locked rate %d, want one above %d so that some games branch twice", r.BranchRates[startkinds.Locked],
			RateScale)
	}
}

func firstNumberFrom(r *Recipe, book bool) uint64 {
	n := uint64(0)
	for _, _, fromBook := r.BookStart(n); fromBook != book; _, _, fromBook = r.BookStart(n) {
		n++
	}
	return n
}

func TestStartsRejectedAreCountedForEachKindOfStart(t *testing.T) {
	r := bookRecipe(3)
	s := NewSummary(&r)
	standard, book := shuffleOf(t, 20, PlyCap, 3), shuffleOf(t, 20, PlyCap, 2)
	standard.Number, book.Number = firstNumberFrom(&r, false), firstNumberFrom(&r, true)
	attacking, locked := shuffleOf(t, 20, PlyCap, 4), shuffleOf(t, 20, PlyCap, 1)
	attacking.Kind, locked.Kind = startkinds.Attacking, startkinds.Locked
	s.Add([]Game{standard, book, attacking, locked})
	want := "starts rejected by kind standard 66.7% 2 of 3 book 50.0% 1 of 2 attacking 75.0% 3 of 4 " +
		"locked 0.0% 0 of 1\n"
	if got := s.Text(); !strings.Contains(got, want) {
		t.Fatalf("summary:\n%s\nwant it to hold:\n%s", got, want)
	}
}

func TestAStartsRunsAttackingGamesCountInTheMixButNeverQualify(t *testing.T) {
	r := startsRecipe(HalfBlock)
	s := NewSummary(&r)
	ordinary, attacking := shuffleOf(t, 20, PlyCap, 1), shuffleOf(t, 21, PlyCap, 1)
	attacking.Number = HalfBlock
	s.Add([]Game{ordinary, attacking})
	want := "mix standard 1 50.0% book 0 0.0% attacking 1 50.0% locked 0 0.0%\n" +
		"attacking branches: qualifying 0 of 1 games"
	if got := s.Text(); !strings.Contains(got, want) {
		t.Fatalf("summary:\n%s\nwant it to hold:\n%s", got, want)
	}
}

func TestTheBranchRateIsTheTargetShareOverTheOrdinaryShareThatQualifiesRounded(t *testing.T) {
	tests := []struct {
		kind              startkinds.Kind
		qualifying, games int
		want              int
	}{
		{startkinds.Attacking, 10, 85, RateScale},
		{startkinds.Attacking, 20, 100, 5_882},
		{startkinds.Locked, 4, 100, 14_706},
		{startkinds.Locked, 2, 3, 882},
	}
	for _, tt := range tests {
		if got := branchRate(tt.kind, tt.qualifying, tt.games); got != tt.want {
			t.Errorf("%v, %d of %d games: rate %d, want %d", tt.kind, tt.qualifying, tt.games, got, tt.want)
		}
	}
}
