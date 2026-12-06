package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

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
	return p.anyEPCaptureKeepsKingSafe(target, pushed)
}

func (p *Position) anyEPCaptureKeepsKingSafe(target, pushed chess.Bitboard) bool {
	us, them := p.side, p.side.Other()
	king := p.pieces[chess.NewPiece(us, chess.King)].LSB()
	for capturers := chess.PawnAttacks(them, target.LSB()) & p.pieces[chess.NewPiece(us, chess.Pawn)]; capturers != 0; {
		from := capturers.PopLSB().Bitboard()
		occ := p.occupied() ^ from ^ pushed | target
		if p.attackersTo(king, occ)&p.colors[them]&^pushed == 0 {
			return true
		}
	}
	return false
}
