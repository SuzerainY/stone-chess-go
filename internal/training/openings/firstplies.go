package openings

import (
	"math/bits"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	weightedPlies  = 2
	firstPlyHashMB = 16
)

type weighted struct {
	moves  []chess.Move
	bounds []uint64
}

type branch struct {
	move      chess.Move
	replies   []chess.Move
	repliesAt int
}

type firstPlies struct {
	first   weighted
	replies map[chess.Move]weighted
}

func weigh(moves []chess.Move, scores []int, window int) weighted {
	best := slices.Max(scores)
	var w weighted
	var total uint64
	for i, m := range moves {
		if weight := window - (best - scores[i]); weight > 0 {
			total += uint64(weight)
			w.moves = append(w.moves, m)
			w.bounds = append(w.bounds, total)
		}
	}
	return w
}

func (w *weighted) draw(source *chess.SplitMix) chess.Move {
	x, _ := bits.Mul64(source.Next(), w.bounds[len(w.bounds)-1])
	i, _ := slices.BinarySearch(w.bounds, x+1)
	return w.moves[i]
}

func scoreFirstPlies(r Recipe, workers int) firstPlies {
	branches, lines := branchesFromTheStart()
	scores := make([]int, len(lines))
	shareOut(workers, len(lines), firstPlyHashMB, func(a *analyst, job int) {
		scores[job] = a.scoreLine(lines[job], r.FirstPlyNodes)
	})
	plies := firstPlies{replies: make(map[chess.Move]weighted, len(branches))}
	firsts := make([]chess.Move, len(branches))
	for i, b := range branches {
		firsts[i] = b.move
		replyScores := scores[b.repliesAt : b.repliesAt+len(b.replies)]
		plies.replies[b.move] = weigh(b.replies, replyScores, r.FirstPlyWindow)
	}
	plies.first = weigh(firsts, scores[:len(firsts)], r.FirstPlyWindow)
	return plies
}

func branchesFromTheStart() ([]branch, [][]chess.Move) {
	start := board.StartPosition()
	firsts := legalMoves(&start)
	branches := make([]branch, len(firsts))
	lines := make([][]chess.Move, len(firsts))
	for i, m := range firsts {
		lines[i] = []chess.Move{m}
	}
	for i, m := range firsts {
		p := finalPosition(lines[i])
		branches[i] = branch{move: m, replies: legalMoves(&p), repliesAt: len(lines)}
		for _, reply := range branches[i].replies {
			lines = append(lines, []chess.Move{m, reply})
		}
	}
	return branches, lines
}

func legalMoves(p *board.Position) []chess.Move {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	return slices.Clone(legal.Moves())
}

func (f *firstPlies) choices(played []chess.Move) weighted {
	if len(played) == 0 {
		return f.first
	}
	return f.replies[played[0]]
}
