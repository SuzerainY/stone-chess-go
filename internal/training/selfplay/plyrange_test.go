package selfplay

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func rangedRecipe() Recipe {
	r := testRecipe()
	r.RandomPlies = PlyRange{Min: 6, Max: 9}
	return r
}

func TestAPlyRangeReadsBackAsItIsWritten(t *testing.T) {
	for _, tt := range []struct {
		text string
		want PlyRange
	}{
		{"8", PlyRange{Min: 8, Max: 8}},
		{"6-9", PlyRange{Min: 6, Max: 9}},
		{"0", PlyRange{}},
	} {
		var got PlyRange
		if err := got.Set(tt.text); err != nil || got != tt.want || got.String() != tt.text {
			t.Errorf("Set(%q) = %+v, %v, written %q; want %+v", tt.text, got, err, got.String(), tt.want)
		}
	}
}

func TestAPlyRangeIsACountOrTwoCountsJoinedByAHyphen(t *testing.T) {
	for _, text := range []string{"", "x", "6-", "-9", "6-9-10", "6 9", "6..9"} {
		var p PlyRange
		if err := p.Set(text); !errors.Is(err, errPlyRange) {
			t.Errorf("Set(%q) = %v, want %v", text, err, errPlyRange)
		}
	}
}

func TestARangedHeaderNamesItsRangeAndReadsBack(t *testing.T) {
	h := Header{Recipe: rangedRecipe(), Engine: "e", Bench: 1, Evaluation: "ab"}
	text := h.Format()
	if !strings.Contains(text, "\nrandom-plies 6-9\n") {
		t.Fatalf("the header %q doesn't name the range 6-9", text)
	}
	if got, err := ParseHeader(text); err != nil || got != h {
		t.Fatalf("ParseHeader(%q) = %+v, %v", text, got, err)
	}
	single := Header{Recipe: testRecipe(), Engine: "e", Bench: 1, Evaluation: "ab"}
	if strings.Contains(single.Format(), "random-plies 8-8") {
		t.Fatalf("a single count is written as a range: %q", single.Format())
	}
	written := strings.Replace(single.Format(), "random-plies 8\n", "random-plies 8-8\n", 1)
	if _, err := ParseHeader(written); !errors.Is(err, errHeader) {
		t.Fatalf("a single count written as a range reads with %v, want %v", err, errHeader)
	}
}

func TestOrdinaryPliesAreDrawnEquallyFromTheRange(t *testing.T) {
	const games, tolerance = 20_000, 400
	r := rangedRecipe()
	counts := map[int]int{}
	for n := range uint64(games) {
		counts[r.OrdinaryPlies(n)]++
	}
	width := r.RandomPlies.Max - r.RandomPlies.Min + 1
	for plies := r.RandomPlies.Min; plies <= r.RandomPlies.Max; plies++ {
		if want := games / width; counts[plies] < want-tolerance || counts[plies] > want+tolerance {
			t.Errorf("%d plies were drawn %d times in %d, want about %d", plies, counts[plies], games, want)
		}
	}
	if len(counts) != width {
		t.Errorf("counts %v fall outside %v", counts, r.RandomPlies)
	}
}

func TestASingleCountLeavesTheGamesRandomPliesAsTheyWere(t *testing.T) {
	r := testRecipe()
	pl := newPlayer(r.HashMB)
	for n := range uint64(testGames) {
		g := pl.play(&r, nil, n)
		source := chess.NumberedSplitMix(r.Seed, n)
		var moves []chess.Move
		for range g.Starts {
			moves, _, _ = randomPlies(nil, r.RandomPlies.Min, &source)
		}
		if fmt.Sprint(moves) != fmt.Sprint(g.Moves[:r.RandomPlies.Min]) {
			t.Errorf("game %d starts %v, want the game's own draws %v", n, g.Moves[:r.RandomPlies.Min], moves)
		}
	}
}

func TestARangedGameStartsWithItsOwnCountAndReadsBack(t *testing.T) {
	r := rangedRecipe()
	games := playGames(&r, nil, 0, testGames, 3)
	seen := map[int]bool{}
	for i := range games {
		g := &games[i]
		if g.Prefix() != r.OrdinaryPlies(g.Number) {
			t.Errorf("game %d has %d unscored plies, want %d", g.Number, g.Prefix(), r.OrdinaryPlies(g.Number))
		}
		seen[g.Prefix()] = true
	}
	if len(seen) < 2 {
		t.Errorf("%d games all started with the same count of random plies, %v", len(games), seen)
	}
	other := r
	other.Seed++
	refused := 0
	for i := range games {
		if got, err := parseGame(games[i].line(), &r); err != nil || !reflect.DeepEqual(got, games[i]) {
			t.Errorf("game %d reads back as %+v, %v", games[i].Number, got, err)
		}
		if _, err := parseGame(games[i].line(), &other); err != nil {
			refused++
		}
	}
	if refused == 0 {
		t.Error("every game reads back under another seed's counts")
	}
}

func TestStandardStartsRejectedAreCountedByTheirRandomPlies(t *testing.T) {
	r := rangedRecipe()
	s := NewSummary(&r)
	var games []Game
	want := map[int][2]int{}
	for n := range uint64(8) {
		g := shuffleOf(t, 40, Checkmate, int(n%3)+1)
		g.Number = n
		games = append(games, g)
		plies := r.OrdinaryPlies(n)
		want[plies] = [2]int{want[plies][0] + g.Starts - 1, want[plies][1] + g.Starts}
	}
	s.Add(games)
	var line strings.Builder
	line.WriteString("standard starts rejected by random plies")
	for plies := r.RandomPlies.Min; plies <= r.RandomPlies.Max; plies++ {
		w := want[plies]
		fmt.Fprintf(&line, " %d %.1f%% %d of %d", plies, share(w[0], w[1]), w[0], w[1])
	}
	if !strings.Contains(s.Text(), line.String()+"\n") {
		t.Fatalf("summary:\n%s\nwant the line %q", s.Text(), line.String())
	}
}
