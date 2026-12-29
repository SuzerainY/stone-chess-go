package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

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
	king, them := p.pieces[chess.NewPiece(c, chess.King)].LSB(), c.Other()
	return soleBlockers(king, p.snipers(king, them, p.colors[them]), p.occupied())
}

func soleBlockers(king chess.Square, snipers, occ chess.Bitboard) chess.Bitboard {
	var sole chess.Bitboard
	for snipers != 0 {
		if blockers := chess.Between(king, snipers.PopLSB()) & occ; blockers.Count() == 1 {
			sole |= blockers
		}
	}
	return sole
}

func (p *Position) snipers(king chess.Square, side chess.Color, screen chess.Bitboard) chess.Bitboard {
	diagonal := chess.BishopAttacks(king, screen) & p.diagonalSliders()
	straight := chess.RookAttacks(king, screen) & p.straightSliders()
	return (diagonal | straight) & p.colors[side]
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

func (p *Position) GenerateQuiet(list *MoveList) {
	list.count = 0
	ks := p.kingSafety()
	empty := ^p.occupied()
	quiet := empty & ks.checkMask
	p.addKingMoves(list, &ks, empty)
	p.addQuietPawnMoves(list, &ks, quiet)
	p.addKnightMoves(list, &ks, quiet)
	p.addSliderMoves(list, &ks, quiet)
	p.addCastling(list, &ks)
}

func (p *Position) generate(list *MoveList, targets chess.Bitboard) {
	ks := p.kingSafety()
	p.addKingMoves(list, &ks, targets)
	nonKingTargets := targets & ks.checkMask
	p.addPawnMoves(list, &ks, nonKingTargets)
	p.addKnightMoves(list, &ks, nonKingTargets)
	p.addSliderMoves(list, &ks, nonKingTargets)
	p.addEnPassant(list)
	p.addCastling(list, &ks)
}

func (p *Position) addKingMoves(list *MoveList, ks *kingSafety, targets chess.Bitboard) {
	them := p.colors[p.side.Other()]
	withoutKing := p.occupied() ^ ks.king.Bitboard()
	for to := chess.KingAttacks(ks.king) & targets; to != 0; {
		if sq := to.PopLSB(); p.AttackersTo(sq, withoutKing)&them == 0 {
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

func (p *Position) addQuietPawnMoves(list *MoveList, ks *kingSafety, quiet chess.Bitboard) {
	promotions := promotionRank[p.side]
	for pawns := p.pieces[chess.NewPiece(p.side, chess.Pawn)]; pawns != 0; {
		from := pawns.PopLSB()
		to := p.pawnTargets(from) & ks.checkMask & ks.pinRay(from)
		addMoves(list, from, to&quiet&^promotions)
		addUnderpromotions(list, from, to&promotions)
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

func (p *Position) addCastling(list *MoveList, ks *kingSafety) {
	if ks.checkers != 0 {
		return
	}
	occ := p.occupied()
	first := castlingRightsPerColor * int(p.side)
	for i := first; i < first+castlingRightsPerColor; i++ {
		if r := &p.layout.rules[i]; p.castling&(1<<i) != 0 && p.castlingAllowed(r, occ) {
			list.add(chess.NewMove(r.king, r.rook, chess.Castling))
		}
	}
}

func (p *Position) castlingAllowed(r *castlingRule, occ chess.Bitboard) bool {
	return r.mustBeEmpty&occ == 0 && !p.kingPathAttacked(r, occ^r.rook.Bitboard())
}

func (p *Position) kingPathAttacked(r *castlingRule, occ chess.Bitboard) bool {
	them := p.colors[p.side.Other()]
	for path := r.kingPath; path != 0; {
		if p.AttackersTo(path.PopLSB(), occ)&them != 0 {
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

func addUnderpromotions(list *MoveList, from chess.Square, targets chess.Bitboard) {
	for targets != 0 {
		to := targets.PopLSB()
		list.add(chess.NewPromotion(from, to, chess.Rook))
		list.add(chess.NewPromotion(from, to, chess.Bishop))
		list.add(chess.NewPromotion(from, to, chess.Knight))
	}
}
