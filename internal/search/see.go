package search

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	pawnExchangeValue  = 100
	minorExchangeValue = 300
	rookExchangeValue  = 500
	queenExchangeValue = 900
)

type exchangeShift struct {
	gain, risk int
}

var (
	exchangeValues = [chess.NoPieceType + 1]int{
		chess.Pawn:   pawnExchangeValue,
		chess.Knight: minorExchangeValue,
		chess.Bishop: minorExchangeValue,
		chess.Rook:   rookExchangeValue,
		chess.Queen:  queenExchangeValue,
	}
	exchangeShifts = newExchangeShifts()
	enPassantMasks = [chess.NumMoveKinds]chess.Bitboard{chess.EnPassant: ^chess.Bitboard(0)}
)

func newExchangeShifts() [chess.NumMoveKinds][chess.NoPieceType + 1]exchangeShift {
	var shifts [chess.NumMoveKinds][chess.NoPieceType + 1]exchangeShift
	for promoted := chess.Knight; promoted <= chess.Queen; promoted++ {
		promotion := exchangeValues[promoted] - pawnExchangeValue
		shifts[chess.Promotion][promoted] = exchangeShift{gain: promotion, risk: promotion}
	}
	for promoted := range chess.NoPieceType + 1 {
		shifts[chess.EnPassant][promoted] = exchangeShift{gain: pawnExchangeValue}
		shifts[chess.Castling][promoted] = exchangeShift{gain: -rookExchangeValue}
	}
	return shifts
}

func see(p *board.Position, m chess.Move, threshold int) bool {
	from, to := m.From(), m.To()
	shift := exchangeShifts[m.Kind()][m.Promotion()]
	balance := exchangeValues[p.PieceOn(to).Type()] + shift.gain - threshold
	if balance < 0 {
		return false
	}
	balance = exchangeValues[p.PieceOn(from).Type()] + shift.risk - balance
	if balance <= 0 {
		return true
	}
	return exchangeHolds(p, m, balance)
}

func exchangeHolds(p *board.Position, m chess.Move, balance int) bool {
	from, to := m.From(), m.To()
	victim := chess.NewSquare(to.File(), from.Rank()).Bitboard() & enPassantMasks[m.Kind()]
	occ := (p.Occupancy(chess.White) | p.Occupancy(chess.Black)) &^ from.Bitboard() &^ victim
	side, holds := p.Side(), 1
	for {
		side = side.Other()
		attackers := p.AttackersTo(to, occ) & occ
		ours := attackers & p.Occupancy(side)
		if ours == 0 {
			return holds == 1
		}
		holds ^= 1
		piece, sq := leastValuableAttacker(p, ours, side)
		if piece == chess.King {
			return (holds == 1) == (attackers == ours)
		}
		if balance = exchangeValues[piece] - balance; balance < holds {
			return holds == 1
		}
		occ &^= sq.Bitboard()
	}
}

func leastValuableAttacker(p *board.Position, ours chess.Bitboard, side chess.Color) (chess.PieceType, chess.Square) {
	for piece := range chess.King {
		if found := ours & p.Pieces(chess.NewPiece(side, piece)); found != 0 {
			return piece, found.LSB()
		}
	}
	return chess.King, ours.LSB()
}
