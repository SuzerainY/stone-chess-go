package eval

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type pawnEntry struct {
	score  packedScore
	passed [chess.NumColors]chess.Bitboard
}

func (e *pawnEntry) fill(white, black chess.Bitboard) {
	e.score = tables.of(chess.WhitePawn, white) + tables.of(chess.BlackPawn, black) + pawnStructure(white, black)
	e.passed[chess.White] = passedPawnSet(white, black)
	e.passed[chess.Black] = passedPawnSet(whiteViewOf(black, chess.Black), whiteViewOf(white, chess.Black))
}
