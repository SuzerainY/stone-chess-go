package board

import "github.com/SuzerainY/stone-chess-go/internal/chess"

const castlingRightsPerColor = 2

var (
	pushedOnce = [chess.NumColors]chess.Bitboard{
		chess.White: chess.Rank3.Bitboard(),
		chess.Black: chess.Rank6.Bitboard(),
	}
	promotionRank = [chess.NumColors]chess.Bitboard{
		chess.White: chess.Rank8.Bitboard(),
		chess.Black: chess.Rank1.Bitboard(),
	}
	promotionTypes = [...]chess.PieceType{chess.Queen, chess.Rook, chess.Bishop, chess.Knight}
)

type sliderAttacks func(chess.Square, chess.Bitboard) chess.Bitboard

type kingSafety struct {
	king      chess.Square
	checkers  chess.Bitboard
	pinned    chess.Bitboard
	checkMask chess.Bitboard
}

func (p *Position) kingSafety() kingSafety {
	king := p.pieces[chess.NewPiece(p.side, chess.King)].LSB()
	checkers := p.checkers(p.side)
	return kingSafety{king: king, checkers: checkers, pinned: p.pinned(p.side), checkMask: checkMask(king, checkers)}
}

func checkMask(king chess.Square, checkers chess.Bitboard) chess.Bitboard {
	switch checkers.Count() {
	case 0:
		return ^chess.Bitboard(0)
	case 1:
		return checkers | chess.Between(king, checkers.LSB())
	}
	return 0
}

func (p *Position) pinned(c chess.Color) chess.Bitboard {
	king := p.pieces[chess.NewPiece(c, chess.King)].LSB()
	occ := p.occupied()
	var pinned chess.Bitboard
	for snipers := p.snipers(king, c.Other()); snipers != 0; {
		if blockers := chess.Between(king, snipers.PopLSB()) & occ; blockers.Count() == 1 {
			pinned |= blockers
		}
	}
	return pinned
}

func (p *Position) snipers(king chess.Square, them chess.Color) chess.Bitboard {
	enemies := p.colors[them]
	diagonal := chess.BishopAttacks(king, enemies) & p.diagonalSliders()
	straight := chess.RookAttacks(king, enemies) & p.straightSliders()
	return (diagonal | straight) & enemies
}

func (ks *kingSafety) pinRay(from chess.Square) chess.Bitboard {
	unpinned := ks.pinned>>from&1 - 1
	return chess.Line(ks.king, from) | unpinned
}

func (p *Position) GenerateLegal(list *MoveList) {
	list.count = 0
	p.generate(list, ^p.colors[p.side])
}

func (p *Position) GenerateNoisy(list *MoveList) {
	list.count = 0
	ks := p.kingSafety()
	enemies := p.colors[p.side.Other()]
	captures := enemies & ks.checkMask
	p.addKingMoves(list, &ks, enemies)
	p.addNoisyPawnMoves(list, &ks, captures)
	p.addKnightMoves(list, &ks, captures)
	p.addSliderMoves(list, &ks, captures)
	p.addEnPassant(list)
}

func (p *Position) generate(list *MoveList, targets chess.Bitboard) {
	ks := p.kingSafety()
	p.addKingMoves(list, &ks, targets)
	nonKingTargets := targets & ks.checkMask
	p.addPawnMoves(list, &ks, nonKingTargets)
	p.addKnightMoves(list, &ks, nonKingTargets)
	p.addSliderMoves(list, &ks, nonKingTargets)
	p.addEnPassant(list)
	p.addCastling(list, &ks, targets)
}

func (p *Position) addKingMoves(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	them := p.colors[p.side.Other()]
	withoutKing := p.occupied() ^ ks.king.Bitboard()
	for to := chess.KingAttacks(ks.king) & targets; to != 0; {
		if sq := to.PopLSB(); p.attackersTo(sq, withoutKing)&them == 0 {
			list.add(chess.NewMove(ks.king, sq, chess.Normal))
		}
	}
}

func (p *Position) addPawnMoves(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	promotions := promotionRank[p.side]
	for pawns := p.pieces[chess.NewPiece(p.side, chess.Pawn)]; pawns != 0; {
		from := pawns.PopLSB()
		to := p.pawnTargets(from) & targets & ks.pinRay(from)
		addMoves(list, from, to&^promotions)
		addPromotions(list, from, to&promotions)
	}
}

func (p *Position) addNoisyPawnMoves(list *MoveList, ks *kingSafety, captures chess.Bitboard) {
	promotions := promotionRank[p.side]
	for pawns := p.pieces[chess.NewPiece(p.side, chess.Pawn)]; pawns != 0; {
		from := pawns.PopLSB()
		to := p.pawnTargets(from) & ks.checkMask & ks.pinRay(from)
		addMoves(list, from, to&captures&^promotions)
		addQueenPromotions(list, from, to&promotions)
	}
}

func (p *Position) pawnTargets(from chess.Square) chess.Bitboard {
	us, empty := p.side, ^p.occupied()
	single := from.Bitboard().Shift(forward[us]) & empty
	double := (single & pushedOnce[us]).Shift(forward[us]) & empty
	return single | double | chess.PawnAttacks(us, from)&p.colors[us.Other()]
}

func (p *Position) addKnightMoves(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	for knights := p.pieces[chess.NewPiece(p.side, chess.Knight)] &^ ks.pinned; knights != 0; {
		from := knights.PopLSB()
		addMoves(list, from, chess.KnightAttacks(from)&targets)
	}
}

func (p *Position) addSliderMoves(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	queens := p.pieces[chess.NewPiece(p.side, chess.Queen)]
	diagonal := p.pieces[chess.NewPiece(p.side, chess.Bishop)] | queens
	straight := p.pieces[chess.NewPiece(p.side, chess.Rook)] | queens
	p.addRayMoves(list, ks, targets, diagonal, chess.BishopAttacks)
	p.addRayMoves(list, ks, targets, straight, chess.RookAttacks)
}

func (p *Position) addRayMoves(list *MoveList, ks *kingSafety, targets, movers chess.Bitboard, attacks sliderAttacks) {
	occ := p.occupied()
	for movers != 0 {
		from := movers.PopLSB()
		addMoves(list, from, attacks(from, occ)&targets&ks.pinRay(from))
	}
}

func (p *Position) addEnPassant(list *MoveList) {
	for capturers := p.epCapturers(p.ep); capturers != 0; {
		if from := capturers.PopLSB(); p.epCaptureKeepsKingSafe(from, p.ep) {
			list.add(chess.NewMove(from, p.ep, chess.EnPassant))
		}
	}
}

func (p *Position) addCastling(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	if ks.checkers != 0 {
		return
	}
	first := castlingRightsPerColor * int(p.side)
	for _, c := range castlingRightsInFENOrder[first : first+castlingRightsPerColor] {
		if p.castlingAllowed(&c, targets) {
			list.add(chess.NewMove(c.kingSquare, c.kingTarget, chess.Castling))
		}
	}
}

func (p *Position) castlingAllowed(c *castlingRight, targets chess.Bitboard) bool {
	occ := p.occupied()
	return p.castling&c.right != 0 && targets.Has(c.kingTarget) &&
		chess.Between(c.kingSquare, c.rookSquare)&occ == 0 && !p.kingPathAttacked(c, occ)
}

func (p *Position) kingPathAttacked(c *castlingRight, occ chess.Bitboard) bool {
	them := p.colors[p.side.Other()]
	for path := chess.Between(c.kingSquare, c.kingTarget) | c.kingTarget.Bitboard(); path != 0; {
		if p.attackersTo(path.PopLSB(), occ)&them != 0 {
			return true
		}
	}
	return false
}

func addMoves(list *MoveList, from chess.Square, targets chess.Bitboard) {
	for targets != 0 {
		list.add(chess.NewMove(from, targets.PopLSB(), chess.Normal))
	}
}

func addPromotions(list *MoveList, from chess.Square, targets chess.Bitboard) {
	for targets != 0 {
		to := targets.PopLSB()
		for _, t := range promotionTypes {
			list.add(chess.NewPromotion(from, to, t))
		}
	}
}

func addQueenPromotions(list *MoveList, from chess.Square, targets chess.Bitboard) {
	for targets != 0 {
		list.add(chess.NewPromotion(from, targets.PopLSB(), chess.Queen))
	}
}
