package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	pliesToRepeat       = 4
	sameSideStride      = 2
	earlierForThreefold = 2
	anyPly              = HistoryKeys
)

func (p *Position) IsDraw(ply int) bool {
	if p.halfmove >= FiftyMovePlies {
		return !p.checkmated()
	}
	return p.insufficientMaterial() || p.repetition(ply)
}

func (p *Position) checkmated() bool {
	if !p.InCheck() {
		return false
	}
	var list MoveList
	p.GenerateLegal(&list)
	return list.Len() == 0
}

func (p *Position) insufficientMaterial() bool {
	others := p.occupied() &^ p.both(chess.WhiteKing, chess.BlackKing)
	return onlyBishopsOnOneColour(others, p.both(chess.WhiteBishop, chess.BlackBishop)) ||
		loneKnight(others, p.both(chess.WhiteKnight, chess.BlackKnight))
}

func onlyBishopsOnOneColour(others, bishops chess.Bitboard) bool {
	return others == bishops && (bishops&chess.DarkSquares == 0 || bishops&^chess.DarkSquares == 0)
}

func loneKnight(others, knights chess.Bitboard) bool {
	return others == knights && knights.Count() == 1
}

func (p *Position) repetition(ply int) bool {
	reach := min(int(p.halfmove), int(p.history.plies))
	head := uint8(p.history.plies)
	earlier := 0
	for back := pliesToRepeat; back <= reach; back += sameSideStride {
		if p.history.keys[head-uint8(back)] != p.hash {
			continue
		}
		earlier++
		if back < ply || earlier == earlierForThreefold {
			return true
		}
	}
	return false
}

func (p *Position) Repeated() bool {
	return p.halfmove < FiftyMovePlies && p.repetition(anyPly)
}
