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

func (pl *player) play(r *Recipe, starts []Start, number uint64) Game {
	g := Game{Number: number}
	p := pl.begin(r, starts, &g)
	limits := search.Limits{Depth: search.MaxPly, Nodes: r.Nodes, SoftNodes: r.SoftNodes}
	for {
		if ending, over := endingOf(&p); over {
			g.Ending = ending
			return g
		}
		if len(g.Moves) == r.PlyCap {
			g.Ending = PlyCap
			return g
		}
		result := pl.searchAfresh(&p, &limits)
		g.Moves = append(g.Moves, result.Best)
		g.Labels = append(g.Labels, r.label(&result))
		p.Make(result.Best)
	}
}

func (pl *player) begin(r *Recipe, starts []Start, g *Game) board.Position {
	if r.Attacking(g.Number) {
		return fromStart(starts[StartIndex(g.Number)], g)
	}
	source := chess.NumberedSplitMix(r.Seed, g.Number)
	return pl.start(r, &source, g)
}

func fromStart(moves Start, g *Game) board.Position {
	g.Starts = 1
	g.Moves = slices.Clone(moves)
	p := board.StartPosition()
	for _, m := range moves {
		p.Make(m)
	}
	return p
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
	score := pl.searchAfresh(p, &search.Limits{Depth: search.MaxPly, Nodes: r.StartNodes}).Score
	return score >= -r.StartMaxScore && score <= r.StartMaxScore
}

func (pl *player) searchAfresh(p *board.Position, limits *search.Limits) search.Result {
	pl.searcher.NewGame()
	return pl.searcher.Search(p, limits)
}
