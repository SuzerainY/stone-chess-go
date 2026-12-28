package gamereview

import (
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	signatureLetters   = "PNBRQK"
	signatureSeparator = "v"
)

var signatureOrder = []chess.PieceType{chess.King, chess.Queen, chess.Rook, chess.Bishop, chess.Knight, chess.Pawn}

var firstSide = [chess.NumColors + 1]chess.Color{
	chess.White: chess.White, chess.Black: chess.Black, unknownColour: chess.White,
}

func materials(p *board.Position) [chess.NumColors]string {
	var sides [chess.NumColors]string
	for c := range chess.NumColors {
		sides[c] = material(p, chess.Color(c))
	}
	return sides
}

func material(p *board.Position, c chess.Color) string {
	var b strings.Builder
	for _, t := range signatureOrder {
		count := p.Pieces(chess.NewPiece(c, t)).Count()
		b.WriteString(strings.Repeat(signatureLetters[t:t+1], count))
	}
	return b.String()
}

func signature(sides [chess.NumColors]string, stone chess.Color) string {
	first := firstSide[stone]
	return sides[first] + signatureSeparator + sides[first.Other()]
}
