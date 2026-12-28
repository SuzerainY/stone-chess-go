package eval

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	pawnCacheBits  = 12
	pawnIndexShift = 64 - pawnCacheBits
	mixWhitePawns  = 0x9e3779b97f4a7c15
	mixBlackPawns  = 0xc2b2ae3d27d4eb4f
)

type pawnEntry struct {
	white, black chess.Bitboard
	score        packedScore
	passed       [chess.NumColors]chess.Bitboard
}

type PawnCache struct {
	entries [1 << pawnCacheBits]pawnEntry
}

func pawnIndex(white, black chess.Bitboard) uint64 {
	return (uint64(white)*mixWhitePawns + uint64(black)*mixBlackPawns) >> pawnIndexShift
}

func (e *pawnEntry) fill(white, black chess.Bitboard) {
	e.white, e.black = white, black
	e.score = tables.of(chess.WhitePawn, white) + tables.of(chess.BlackPawn, black) + pawnStructure(white, black)
	e.passed[chess.White] = passedPawnSet(white, black)
	e.passed[chess.Black] = passedPawnSet(whiteViewOf(black, chess.Black), whiteViewOf(white, chess.Black))
}

func (c *PawnCache) entry(p *board.Position) *pawnEntry {
	white, black := p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn)
	e := &c.entries[pawnIndex(white, black)]
	if e.white != white || e.black != black {
		e.fill(white, black)
	}
	return e
}

func (c *PawnCache) Evaluate(p *board.Position) int {
	return evaluate(p, c.entry(p))
}
