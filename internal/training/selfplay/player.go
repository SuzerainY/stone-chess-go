package selfplay

import (
	"slices"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

type player struct {
	searcher *search.Searcher
}

func newPlayer(hashMB int) *player {
	return &player{searcher: search.NewSearcher(ignoreInfo, time.Now, hashMB)}
}

func ignoreInfo(search.Info) {}

func (pl *player) play(r *Recipe, number uint64) Game {
	source := chess.NumberedSplitMix(r.Seed, number)
	g := Game{Number: number}
	p := pl.start(r, &source, &g)
	pl.searcher.NewGame()
	limits := search.Limits{Depth: search.MaxPly, Nodes: r.Nodes}
	for {
		if ending, over := endingOf(&p); over {
			g.Ending = ending
			return g
		}
		if len(g.Moves) == r.PlyCap {
			g.Ending = PlyCap
			return g
		}
		result := pl.searcher.Search(&p, &limits)
		g.Moves = append(g.Moves, result.Best)
		g.Scores = append(g.Scores, result.Score)
		p.Make(result.Best)
	}
}

func (pl *player) start(r *Recipe, source *chess.SplitMix, g *Game) board.Position {
	for {
		g.Starts++
		moves, p, ok := randomPlies(r.RandomPlies, source)
		if ok && pl.balanced(&p, r) {
			g.Moves = moves
			return p
		}
	}
}

func randomPlies(plies int, source *chess.SplitMix) ([]chess.Move, board.Position, bool) {
	p := board.StartPosition()
	moves := make([]chess.Move, 0, plies)
	for range plies {
		legal := sortedLegal(&p)
		if len(legal) == 0 {
			return nil, p, false
		}
		m := legal[source.Below(len(legal))]
		moves = append(moves, m)
		p.Make(m)
	}
	_, over := endingOf(&p)
	return moves, p, !over
}

func sortedLegal(p *board.Position) []chess.Move {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	moves := slices.Clone(legal.Moves())
	slices.Sort(moves)
	return moves
}

func (pl *player) balanced(p *board.Position, r *Recipe) bool {
	pl.searcher.NewGame()
	score := pl.searcher.Search(p, &search.Limits{Depth: search.MaxPly, Nodes: r.StartNodes}).Score
	return score >= -r.StartMaxScore && score <= r.StartMaxScore
}
