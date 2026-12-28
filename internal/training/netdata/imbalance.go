package netdata

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

type Imbalance uint8

const (
	QueenVsTwoRooks Imbalance = iota
	RookVsBishopAndKnight
	ExchangeForAPawn
	QueenVsThreeMinors
	NumImbalances
	NoImbalance = NumImbalances
)

const (
	ImbalancePlies = 4
	NoPly          = -1
	imbalanceSalt  = 0x6e65742d696d6261
)

var (
	imbalanceTexts = [NumImbalances + 1]string{
		"queen-vs-two-rooks", "rook-vs-bishop-and-knight", "exchange-for-a-pawn", "queen-vs-three-minors", "none",
	}
	imbalancePatterns = [NumImbalances]materialPattern{
		QueenVsTwoRooks:       {queens: 1, rooks: -2, pawnsLow: -1, pawnsHigh: 1},
		RookVsBishopAndKnight: {rooks: 1, minors: -2, split: 1, knights: -1, bishops: -1, pawnsLow: -1, pawnsHigh: 1},
		ExchangeForAPawn:      {rooks: 1, minors: -1, pawnsLow: -1, pawnsHigh: -1},
		QueenVsThreeMinors:    {queens: 1, minors: -3, pawnsLow: -1, pawnsHigh: 1},
	}
	imbalanceHeldOutOneIn = [NumImbalances]int{QueenVsTwoRooks: 32, QueenVsThreeMinors: 8}
	noPlies               = [NumImbalances + 1]int{NoPly, NoPly, NoPly, NoPly, NoPly}
)

func (i Imbalance) String() string {
	return imbalanceTexts[i]
}

type material struct {
	pawns, knights, bishops, rooks, queens int
}

type materialPattern struct {
	queens, rooks, minors int
	split                 int
	knights, bishops      int
	pawnsLow, pawnsHigh   int
}

func materialOf(p *board.Position, c chess.Color) material {
	count := func(t chess.PieceType) int { return p.Pieces(chess.NewPiece(c, t)).Count() }
	return material{count(chess.Pawn), count(chess.Knight), count(chess.Bishop), count(chess.Rook), count(chess.Queen)}
}

func (m material) minus(o material) material {
	return material{
		pawns: m.pawns - o.pawns, knights: m.knights - o.knights, bishops: m.bishops - o.bishops,
		rooks: m.rooks - o.rooks, queens: m.queens - o.queens,
	}
}

func (pt *materialPattern) matches(d material) bool {
	return d.queens == pt.queens && d.rooks == pt.rooks && d.knights+d.bishops == pt.minors &&
		d.knights*pt.split == pt.knights && d.bishops*pt.split == pt.bishops &&
		d.pawns >= pt.pawnsLow && d.pawns <= pt.pawnsHigh
}

func ImbalanceOf(p *board.Position) Imbalance {
	white, black := materialOf(p, chess.White), materialOf(p, chess.Black)
	for _, d := range [chess.NumColors]material{white.minus(black), black.minus(white)} {
		for i := range NumImbalances {
			if imbalancePatterns[i].matches(d) {
				return i
			}
		}
	}
	return NoImbalance
}

func heldOutForImbalance(i Imbalance, group uint64) bool {
	oneIn := imbalanceHeldOutOneIn[i]
	source := chess.NumberedSplitMix(imbalanceSalt^uint64(i), group)
	return oneIn > 0 && source.Below(oneIn) == 0
}

type passesAt func(ply int, p *board.Position, m chess.Move) bool

func (s *Selector) Imbalances(g *selfplay.Game) [NumImbalances]int {
	prefix := g.Prefix()
	passes := func(ply int, p *board.Position, m chess.Move) bool {
		label := &g.Labels[ply-prefix]
		return verdictOf(&played{p, m, label.Score, label.Cut}) == Passed
	}
	start := board.StartPosition()
	return reachedPlies(&start, g.Moves, s.firstPly(g), passes)
}

func ReachedImbalances(start *board.Position, moves []chess.Move) [NumImbalances]int {
	return reachedPlies(start, moves, OpeningPlies, positionPasses)
}

func positionPasses(_ int, p *board.Position, m chess.Move) bool {
	return PositionVerdict(p, m) == Passed
}

func reachedPlies(start *board.Position, moves []chess.Move, first int, passes passesAt) [NumImbalances]int {
	p := *start
	firsts := noPlies
	held, last := 0, NoImbalance
	for ply, m := range moves {
		i := ImbalanceOf(&p)
		held = (held + 1) * indicator(i == last)
		last = i
		if ply >= first && held >= ImbalancePlies && firsts[i] == NoPly {
			firsts[i] = [2]int{NoPly, ply}[indicator(passes(ply, &p, m))]
		}
		p.Make(m)
	}
	return [NumImbalances]int(firsts[:NumImbalances])
}

func (s *Selector) heldOutImbalance(g *selfplay.Game, group uint64) Imbalance {
	for i, ply := range s.Imbalances(g) {
		if ply != NoPly && heldOutForImbalance(Imbalance(i), group) {
			return Imbalance(i)
		}
	}
	return NoImbalance
}
