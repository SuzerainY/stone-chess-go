package board

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

func (p *Position) IsCapture(m chess.Move) bool {
	return p.colors[p.side.Other()].Has(m.To()) || m.Kind() == chess.EnPassant
}
