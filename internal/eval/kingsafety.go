package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
)

var (
	kingZones    = newKingZones()
	dangerValues = newDangerValues(&weights)
)

type dangerTable [dangerEntries]int

type DangerTally [dangerEntries]int

type kingAttack struct {
	zone             chess.Bitboard
	attackers, units int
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

func newDangerValues(w *Weights) [dangerRow]packedScore {
	var v [dangerRow]packedScore
	for units := range dangerEntries {
		v[units] = pack(w[dangerWeight(units)], 0)
	}
	return v
}

func aimAtKing(p *board.Position, c chess.Color, queens chess.Bitboard) kingAttack {
	if queens == 0 {
		return kingAttack{}
	}
	return kingAttack{zone: kingZones[p.Pieces(chess.NewPiece(c.Other(), chess.King)).LSB()]}
}

func (k *kingAttack) tally(attacks chess.Bitboard, units int) {
	hit := indicator(attacks&k.zone != 0)
	k.attackers += hit
	k.units += hit * units
}

func (k *kingAttack) dangerUnits() int {
	return min(k.units*indicator(k.attackers >= attackersNeeded), dangerCap)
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

func KingZone(king chess.Square) chess.Bitboard {
	return kingZones[king]
}

func ZoneAttackers(p *board.Position, c chess.Color) int {
	var k kingAttack
	mobilityValues.sum(p, c, &k)
	return k.attackers
}
