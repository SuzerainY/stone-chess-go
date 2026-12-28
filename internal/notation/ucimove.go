package notation

import (
	"fmt"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func ParseUCI(p *board.Position, text string) (chess.Move, error) {
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if m.String() == text {
			return m, nil
		}
	}
	return 0, fmt.Errorf("uci move %q: %w", text, ErrNoSuchMove)
}
