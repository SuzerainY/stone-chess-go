package netdata

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const numRookFiles = 2

type rookCorner struct {
	file        chess.Bitboard
	cornerZone  chess.Bitboard
	cornerShade chess.Bitboard
}

var (
	rookFiles      = [numRookFiles]chess.File{chess.FileA, chess.FileH}
	promotionRanks = [chess.NumColors]chess.Rank{chess.White: chess.Rank8, chess.Black: chess.Rank1}
	forwards       = [chess.NumColors]chess.Direction{chess.White: chess.North, chess.Black: chess.South}
	captureSides   = [chess.NumColors][2]chess.Direction{
		chess.White: {chess.NorthEast, chess.NorthWest},
		chess.Black: {chess.SouthEast, chess.SouthWest},
	}
	rookCorners = newRookCorners()
)

func newRookCorners() [chess.NumColors][numRookFiles]rookCorner {
	var corners [chess.NumColors][numRookFiles]rookCorner
	for c := range chess.NumColors {
		for i, f := range rookFiles {
			corner := chess.NewSquare(f, promotionRanks[c])
			corners[c][i] = rookCorner{
				file:        f.Bitboard(),
				cornerZone:  corner.Bitboard() | chess.KingAttacks(corner),
				cornerShade: shadeOf(corner),
			}
		}
	}
	return corners
}

func shadeOf(sq chess.Square) chess.Bitboard {
	if chess.DarkSquares.Has(sq) {
		return chess.DarkSquares
	}
	return ^chess.DarkSquares
}

type rookPawnSides struct {
	strong    chess.Color
	pawns     chess.Bitboard
	bishops   chess.Bitboard
	king      chess.Bitboard
	weakKing  chess.Bitboard
	weakPawns chess.Bitboard
}

func sidesOf(p *board.Position, strong chess.Color) rookPawnSides {
	weak := strong.Other()
	return rookPawnSides{
		strong:    strong,
		pawns:     p.Pieces(chess.NewPiece(strong, chess.Pawn)),
		bishops:   p.Pieces(chess.NewPiece(strong, chess.Bishop)),
		king:      p.Pieces(chess.NewPiece(strong, chess.King)),
		weakKing:  p.Pieces(chess.NewPiece(weak, chess.King)),
		weakPawns: p.Pieces(chess.NewPiece(weak, chess.Pawn)),
	}
}

func deadRookPawnDraw(p *board.Position) bool {
	return deadRookPawnDrawFor(p, chess.White) || deadRookPawnDrawFor(p, chess.Black)
}

func deadRookPawnDrawFor(p *board.Position, strong chess.Color) bool {
	s := sidesOf(p, strong)
	return s.materialFits(p) && s.noPawnToCapture() && s.heldCorner()
}

func (s *rookPawnSides) materialFits(p *board.Position) bool {
	return s.pawns != 0 &&
		p.Occupancy(s.strong) == s.king|s.pawns|s.bishops &&
		p.Occupancy(s.strong.Other()) == s.weakKing|s.weakPawns
}

func (s *rookPawnSides) noPawnToCapture() bool {
	return s.weakPawns&captureSpan(s.strong, s.pawns) == 0
}

func (s *rookPawnSides) heldCorner() bool {
	for _, corner := range rookCorners[s.strong] {
		if s.pawns&^corner.file == 0 && s.bishops&corner.cornerShade == 0 && s.weakKing&corner.cornerZone != 0 {
			return true
		}
	}
	return false
}

func captureSpan(c chess.Color, pawns chess.Bitboard) chess.Bitboard {
	var span chess.Bitboard
	for ahead := pawns; ahead != 0; ahead = ahead.Shift(forwards[c]) {
		span |= ahead.Shift(captureSides[c][0]) | ahead.Shift(captureSides[c][1])
	}
	return span
}
