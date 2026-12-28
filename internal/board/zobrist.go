package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	zobristSeed          = 0x2b0b5e7a11c0ffee
	castlingCombinations = 16
)

type zobristKeys struct {
	pieces    [chess.NoPiece + 1][chess.NumSquares]uint64
	castling  [castlingCombinations]uint64
	enPassant [chess.NoSquare + 1]uint64
	side      uint64
}

var keys = newZobristKeys()

func newZobristKeys() zobristKeys {
	rng := chess.SplitMix(zobristSeed)
	var k zobristKeys
	for p := range chess.NoPiece {
		for sq := range chess.NoSquare {
			k.pieces[p][sq] = rng.Next()
		}
	}
	for rights := 1; rights < castlingCombinations; rights++ {
		k.castling[rights] = rng.Next()
	}
	for sq := range chess.NoSquare {
		k.enPassant[sq] = rng.Next()
	}
	k.side = rng.Next()
	return k
}

func (p *Position) computeHash() uint64 {
	h := keys.castling[p.castling] ^ keys.enPassant[p.ep] ^ sideKey(p.side)
	for pc := range chess.NoPiece {
		for b := p.pieces[pc]; b != 0; {
			h ^= keys.pieces[pc][b.PopLSB()]
		}
	}
	return h
}

func sideKey(c chess.Color) uint64 {
	return keys.side * uint64(c)
}

func (p *Position) Key() uint64 {
	return p.hash
}
