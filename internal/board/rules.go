package board

import (
	"errors"
	"fmt"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

var ErrIllegalPosition = errors.New("illegal position")

const (
	maxPawns    = 8
	maxCheckers = 2
)

var initialCounts = [chess.NumPieceTypes]int{
	chess.Knight: 2,
	chess.Bishop: 2,
	chess.Rook:   2,
	chess.Queen:  1,
}

func (p *Position) checkRules() error {
	for _, rule := range []func(*Position) error{
		(*Position).oneKingPerSide,
		(*Position).noPawnsOnTheBackRanks,
		(*Position).materialCanArise,
		(*Position).sideNotToMoveIsNotInCheck,
		(*Position).atMostTwoCheckers,
	} {
		if err := rule(p); err != nil {
			return fmt.Errorf("%w: %w", ErrIllegalPosition, err)
		}
	}
	return nil
}

func (p *Position) oneKingPerSide() error {
	for c := range chess.Color(chess.NumColors) {
		if n := p.pieces[chess.NewPiece(c, chess.King)].Count(); n != 1 {
			return fmt.Errorf("%v has %d kings", c, n)
		}
	}
	return nil
}

func (p *Position) noPawnsOnTheBackRanks() error {
	backRanks := chess.Rank1.Bitboard() | chess.Rank8.Bitboard()
	if pawns := p.both(chess.WhitePawn, chess.BlackPawn) & backRanks; pawns != 0 {
		return fmt.Errorf("pawn on %v", pawns.LSB())
	}
	return nil
}

func (p *Position) materialCanArise() error {
	for c := range chess.Color(chess.NumColors) {
		pawns := p.pieces[chess.NewPiece(c, chess.Pawn)].Count()
		if promoted := p.promotedPieces(c); pawns+promoted > maxPawns {
			return fmt.Errorf("%v has %d pawns and at least %d promoted pieces", c, pawns, promoted)
		}
	}
	return nil
}

func (p *Position) promotedPieces(c chess.Color) int {
	promoted := 0
	for t := chess.Knight; t < chess.King; t++ {
		promoted += max(0, p.pieces[chess.NewPiece(c, t)].Count()-initialCounts[t])
	}
	return promoted
}

func (p *Position) sideNotToMoveIsNotInCheck() error {
	them := p.side.Other()
	if p.checkers(them) != 0 {
		return fmt.Errorf("%v is not to move but is in check", them)
	}
	return nil
}

func (p *Position) atMostTwoCheckers() error {
	if n := p.checkers(p.side).Count(); n > maxCheckers {
		return fmt.Errorf("%v is checked by %d pieces", p.side, n)
	}
	return nil
}

func (p *Position) checkers(c chess.Color) chess.Bitboard {
	king := p.pieces[chess.NewPiece(c, chess.King)].LSB()
	return p.attackersTo(king, p.occupied()) & p.colors[c.Other()]
}
