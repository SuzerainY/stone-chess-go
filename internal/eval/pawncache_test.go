package eval

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func pawnSets(p *board.Position) [chess.NumColors]chess.Bitboard {
	return [chess.NumColors]chess.Bitboard{p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn)}
}

func checkCachedScores(t *testing.T, c *PawnCache, positions []board.Position) {
	t.Helper()
	for i := range positions {
		if got, want := c.Evaluate(&positions[i]), Evaluate(&positions[i]); got != want {
			t.Fatalf("%s: the pawn cache scores %d, Evaluate %d", positions[i].FEN(), got, want)
		}
	}
}

func TestThePawnCacheScoresEveryPositionAsEvaluateDoes(t *testing.T) {
	positions := tracedPositions(t)
	c := new(PawnCache)
	checkCachedScores(t, c, positions)
	checkCachedScores(t, c, positions)
}

func TestThePawnCacheKeepsTheStructureItLastScoredInItsEntry(t *testing.T) {
	positions := tracedPositions(t)
	c := new(PawnCache)
	for i := range positions {
		c.Evaluate(&positions[i])
		pawns := pawnSets(&positions[i])
		e := &c.entries[pawnIndex(pawns[chess.White], pawns[chess.Black])]
		if [chess.NumColors]chess.Bitboard{e.white, e.black} != pawns {
			t.Fatalf("%s: the entry holds %v, want %v", positions[i].FEN(), [2]chess.Bitboard{e.white, e.black}, pawns)
		}
	}
}

func collidingPawnStructures(t *testing.T) (board.Position, board.Position) {
	t.Helper()
	positions := tracedPositions(t)
	seen := make(map[uint64]int)
	for i := range positions {
		pawns := pawnSets(&positions[i])
		index := pawnIndex(pawns[chess.White], pawns[chess.Black])
		if j, ok := seen[index]; ok && pawnSets(&positions[j]) != pawns {
			return positions[j], positions[i]
		}
		seen[index] = i
	}
	t.Fatal("no two pawn structures of the traced positions share a cache entry")
	return board.Position{}, board.Position{}
}

func TestAPawnCacheEntryTakenByAnotherStructureScoresEachExactly(t *testing.T) {
	a, b := collidingPawnStructures(t)
	c := new(PawnCache)
	checkCachedScores(t, c, []board.Position{a, b, a, b})
}

func TestAFreshPawnCacheScoresAPawnlessPositionFromItsEmptyEntry(t *testing.T) {
	c := new(PawnCache)
	checkCachedScores(t, c, []board.Position{
		mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 0 1"),
		mustParse(t, "4k3/8/8/2b5/8/8/8/4K3 b - - 0 1"),
	})
}

func BenchmarkPawnCacheEvaluate(b *testing.B) {
	positions := positionsTwoPliesDeep(b)
	c := new(PawnCache)
	for b.Loop() {
		for i := range positions {
			c.Evaluate(&positions[i])
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(positions)), "ns/eval")
}
