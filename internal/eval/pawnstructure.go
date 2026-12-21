package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

type PawnDefect uint8

const (
	IsolatedOpposed PawnDefect = iota
	IsolatedUnopposed
	BackwardOpposed
	BackwardUnopposed
	Doubled
	NumPawnDefects
)

type PawnDefects [NumPawnDefects]int

var (
	pawnDefectWeights = [numPlacedHalves][NumPawnDefects]weight{
		middlegame: {
			IsolatedOpposed: isolatedOpposedMG, IsolatedUnopposed: isolatedUnopposedMG,
			BackwardOpposed: backwardOpposedMG, BackwardUnopposed: backwardUnopposedMG, Doubled: doubledMG,
		},
		endgame: {
			IsolatedOpposed: isolatedOpposedEG, IsolatedUnopposed: isolatedUnopposedEG,
			BackwardOpposed: backwardOpposedEG, BackwardUnopposed: backwardUnopposedEG, Doubled: doubledEG,
		},
	}
	pawnDefectValues = newPawnDefectValues(&weights)
)

var pawnDefectNames = [NumPawnDefects]string{
	IsolatedOpposed:   "isolated opposed",
	IsolatedUnopposed: "isolated unopposed",
	BackwardOpposed:   "backward opposed",
	BackwardUnopposed: "backward unopposed",
	Doubled:           "doubled",
}

func (d PawnDefect) String() string {
	return pawnDefectNames[d]
}

func northFill(b chess.Bitboard) chess.Bitboard {
	b |= b << rankShift
	b |= b << (2 * rankShift)
	return b | b<<(4*rankShift)
}

func southFill(b chess.Bitboard) chess.Bitboard {
	b |= b >> rankShift
	b |= b >> (2 * rankShift)
	return b | b>>(4*rankShift)
}

func sideways(b chess.Bitboard) chess.Bitboard {
	return b.Shift(chess.East) | b.Shift(chess.West)
}

type weakPawns struct {
	isolated, backward, opposed, doubled chess.Bitboard
}

func weakPawnsOf(own, enemy chess.Bitboard) weakPawns {
	north := northFill(own)
	besideOrBehind := sideways(north)
	isolated := own &^ (besideOrBehind | sideways(southFill(own)))
	return weakPawns{
		isolated: isolated,
		backward: own &^ isolated &^ besideOrBehind & sideways(enemy>>(2*rankShift)),
		opposed:  southSpan(enemy),
		doubled:  own & (north << rankShift),
	}
}

func (w weakPawns) counts() PawnDefects {
	return PawnDefects{
		IsolatedOpposed:   (w.isolated & w.opposed).Count(),
		IsolatedUnopposed: (w.isolated &^ w.opposed).Count(),
		BackwardOpposed:   (w.backward & w.opposed).Count(),
		BackwardUnopposed: (w.backward &^ w.opposed).Count(),
		Doubled:           w.doubled.Count(),
	}
}

func countDifference(own, other chess.Bitboard) packedScore {
	return packedScore(own.Count() - other.Count())
}

func (w weakPawns) scoreAgainst(o weakPawns) packedScore {
	v := &pawnDefectValues
	isolated := countDifference(w.isolated&w.opposed, o.isolated&o.opposed)*v[IsolatedOpposed] +
		countDifference(w.isolated&^w.opposed, o.isolated&^o.opposed)*v[IsolatedUnopposed]
	backward := countDifference(w.backward&w.opposed, o.backward&o.opposed)*v[BackwardOpposed] +
		countDifference(w.backward&^w.opposed, o.backward&^o.opposed)*v[BackwardUnopposed]
	return isolated + backward + countDifference(w.doubled, o.doubled)*v[Doubled]
}

func newPawnDefectValues(w *Weights) [NumPawnDefects]packedScore {
	var v [NumPawnDefects]packedScore
	for d := range NumPawnDefects {
		v[d] = pack(w[pawnDefectWeights[middlegame][d]], w[pawnDefectWeights[endgame][d]])
	}
	return v
}

func pawnStructure(p *board.Position) (int, int) {
	white, black := p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn)
	blackWeak := weakPawnsOf(whiteViewOf(black, chess.Black), whiteViewOf(white, chess.Black))
	return weakPawnsOf(white, black).scoreAgainst(blackWeak).unpack()
}

func CountPawnDefects(p *board.Position, c chess.Color) PawnDefects {
	own := whiteViewOf(p.Pieces(chess.NewPiece(c, chess.Pawn)), c)
	enemy := whiteViewOf(p.Pieces(chess.NewPiece(c.Other(), chess.Pawn)), c)
	return weakPawnsOf(own, enemy).counts()
}
