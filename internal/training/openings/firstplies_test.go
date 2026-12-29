package openings

import (
	"reflect"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	testWindow        = 30
	testFirstPlyNodes = 1_000
	startMoves        = 20
)

func startMovesNamed(t *testing.T, names ...string) []chess.Move {
	t.Helper()
	moves := make([]chess.Move, len(names))
	for i, name := range names {
		line, err := parseLine(name)
		if err != nil {
			t.Fatal(err)
		}
		moves[i] = line[0]
	}
	return moves
}

func TestAMoveWeighsTheWindowLessHowFarItIsBehindTheBest(t *testing.T) {
	moves := startMovesNamed(t, "e2e4", "d2d4", "c2c4", "g2g4")
	got := weigh(moves, []int{10, -5, -19, -20}, testWindow)
	want := weighted{moves: moves[:3], bounds: []uint64{30, 45, 46}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("weigh = %+v, want %+v", got, want)
	}
}

func TestDrawsFollowTheWeights(t *testing.T) {
	const draws = 46_000
	moves := startMovesNamed(t, "e2e4", "d2d4", "c2c4")
	w := weighted{moves: moves, bounds: []uint64{30, 45, 46}}
	source := chess.SplitMix(testSeed)
	counts := map[chess.Move]int{}
	for range draws {
		counts[w.draw(&source)]++
	}
	for i, want := range []int{30_000, 15_000, 1_000} {
		if got := counts[moves[i]]; got < want*9/10 || got > want*11/10 {
			t.Errorf("%v was drawn %d times in %d, want about %d", moves[i], got, draws, want)
		}
	}
}

func TestTheFirstPliesAreEveryMoveFromTheStartAndEveryReply(t *testing.T) {
	branches, lines := branchesFromTheStart()
	if len(branches) != startMoves || len(lines) != startMoves+startMoves*startMoves {
		t.Fatalf("%d first moves and %d lines, want %d and %d",
			len(branches), len(lines), startMoves, startMoves+startMoves*startMoves)
	}
	for i, b := range branches {
		if !slices.Equal(lines[i], []chess.Move{b.move}) {
			t.Errorf("line %d is %v, want the first move %v", i, lines[i], b.move)
		}
		for j, reply := range b.replies {
			if got := lines[b.repliesAt+j]; !slices.Equal(got, []chess.Move{b.move, reply}) {
				t.Errorf("line %d is %v, want %v %v", b.repliesAt+j, got, b.move, reply)
			}
		}
	}
}

func TestTheFirstPliesDoNotDependOnTheWorkers(t *testing.T) {
	one, three := scoreFirstPlies(testRecipe, 1), scoreFirstPlies(testRecipe, 3)
	if !reflect.DeepEqual(one, three) {
		t.Fatalf("one worker weighs the first plies %+v, three %+v", one, three)
	}
}

func TestTheBestFirstMoveWeighsTheWholeWindow(t *testing.T) {
	plies := scoreFirstPlies(testRecipe, testWorkers)
	a := newAnalyst(firstPlyHashMB)
	start := board.StartPosition()
	best, bestScore := chess.Move(0), 0
	for i, m := range legalMoves(&start) {
		if score := a.scoreLine([]chess.Move{m}, testFirstPlyNodes); i == 0 || score > bestScore {
			best, bestScore = m, score
		}
	}
	i := slices.Index(plies.first.moves, best)
	if i < 0 || plies.first.bounds[i]-lowerBound(plies.first.bounds, i) != testWindow {
		t.Fatalf("the best first move %v is not weighed %d in %+v", best, testWindow, plies.first)
	}
}

func lowerBound(bounds []uint64, i int) uint64 {
	if i == 0 {
		return 0
	}
	return bounds[i-1]
}
