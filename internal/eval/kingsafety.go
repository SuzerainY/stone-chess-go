package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	dangerCap       = 20
	dangerEntries   = dangerCap + 1
	dangerRow       = 32
	dangerMask      = dangerRow - 1
	attackersNeeded = 2
	knightZoneUnits = 2
	bishopZoneUnits = 2
	rookZoneUnits   = 3
	queenZoneUnits  = 5
	checkTypeSets   = 1 << chess.NumPieceTypes
	checkTypeMask   = checkTypeSets - 1
)

var (
	kingZones       = newKingZones()
	checkUnits      = [chess.NumPieceTypes]int{chess.Knight: 2, chess.Bishop: 1, chess.Rook: 2, chess.Queen: 3}
	checkUnitTotals = newCheckUnitTotals()
	dangerValues    = newDangerValues(&weights)
)

type dangerTable [dangerEntries]int

type DangerTally [dangerEntries]int

type kingAttack struct {
	zone, queens                 chess.Bitboard
	targets                      [chess.NumPieceTypes]chess.Bitboard
	attackers, units, checkTypes int
}

func newKingZones() [chess.NoSquare + 1]chess.Bitboard {
	var zones [chess.NoSquare + 1]chess.Bitboard
	for sq := range chess.NoSquare {
		f := min(max(sq.File(), chess.FileB), chess.FileG)
		r := min(max(sq.Rank(), chess.Rank2), chess.Rank7)
		centre := chess.NewSquare(f, r)
		zones[sq] = chess.KingAttacks(centre) | centre.Bitboard()
	}
	return zones
}

func dangerWeight(units int) weight {
	return firstDanger + weight(units)
}

func newCheckUnitTotals() [checkTypeSets]int {
	var totals [checkTypeSets]int
	for types := range checkTypeSets {
		for pt, units := range checkUnits {
			totals[types] += units * (types >> pt & 1)
		}
	}
	return totals
}

func newDangerValues(w *Weights) [dangerRow]packedScore {
	var v [dangerRow]packedScore
	for units := range dangerEntries {
		v[units] = pack(w[dangerWeight(units)], 0)
	}
	return v
}

func aimAtKing(p *board.Position, c chess.Color, occupied, area chess.Bitboard) kingAttack {
	king := p.Pieces(chess.NewPiece(c.Other(), chess.King)).LSB()
	safe := area &^ p.Occupancy(c)
	diagonal := chess.BishopAttacks(king, occupied) & safe
	straight := chess.RookAttacks(king, occupied) & safe
	return kingAttack{
		zone: kingZones[king],
		targets: [chess.NumPieceTypes]chess.Bitboard{
			chess.Knight: chess.KnightAttacks(king) & safe,
			chess.Bishop: diagonal,
			chess.Rook:   straight,
			chess.Queen:  diagonal | straight,
		},
	}
}

func (k *kingAttack) tally(pt chess.PieceType, attacks chess.Bitboard, units int) {
	hit := indicator(attacks&k.zone != 0)
	k.attackers += hit
	k.units += hit * units
	k.checkTypes |= indicator(attacks&k.targets[pt] != 0) << pt
}

func (k *kingAttack) dangerUnits() int {
	units := k.units*indicator(k.attackers >= attackersNeeded) + checkUnitTotals[k.checkTypes&checkTypeMask]
	return min(units, dangerCap) * indicator(k.queens != 0)
}

func (k *kingAttack) danger() packedScore {
	return dangerValues[k.dangerUnits()&dangerMask]
}

func DangerEntries() int {
	return dangerEntries
}

func DangerWeight(units int) int {
	return int(dangerWeight(units))
}
