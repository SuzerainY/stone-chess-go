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

func CountPawnDefects(p *board.Position, c chess.Color) PawnDefects {
	own := whiteViewOf(p.Pieces(chess.NewPiece(c, chess.Pawn)), c)
	enemy := whiteViewOf(p.Pieces(chess.NewPiece(c.Other(), chess.Pawn)), c)
	return weakPawnsOf(own, enemy).counts()
}
