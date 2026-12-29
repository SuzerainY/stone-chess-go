package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

var (
	forward  = [chess.NumColors]chess.Direction{chess.White: chess.North, chess.Black: chess.South}
	backward = [chess.NumColors]chess.Direction{chess.White: chess.South, chess.Black: chess.North}
	epRank   = [chess.NumColors]chess.Rank{chess.White: chess.Rank6, chess.Black: chess.Rank3}
)

func (p *Position) epCaptureLegal(ep chess.Square) bool {
	us, them := p.side, p.side.Other()
	target := ep.Bitboard()
	pushed := target.Shift(backward[us])
	start := target.Shift(forward[us])
	if p.pieces[chess.NewPiece(them, chess.Pawn)]&pushed == 0 || p.occupied()&(target|start) != 0 {
		return false
	}
	for capturers := p.epCapturers(ep); capturers != 0; {
		if p.epCaptureKeepsKingSafe(capturers.PopLSB(), ep) {
			return true
		}
	}
	return false
}

func (p *Position) epCapturers(ep chess.Square) chess.Bitboard {
	return chess.PawnAttacks(p.side.Other(), ep) & p.pieces[chess.NewPiece(p.side, chess.Pawn)]
}

func (p *Position) epCaptureKeepsKingSafe(from, ep chess.Square) bool {
	us, them := p.side, p.side.Other()
	target := ep.Bitboard()
	pushed := target.Shift(backward[us])
	king := p.pieces[chess.NewPiece(us, chess.King)].LSB()
	occ := p.occupied() ^ from.Bitboard() ^ pushed | target
	return p.AttackersTo(king, occ)&p.colors[them]&^pushed == 0
}
