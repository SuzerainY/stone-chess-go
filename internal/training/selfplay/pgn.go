package selfplay

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	pgnHead = `[Event "Stone self-play"]
[Site "?"]
[Date "????.??.??"]
[Round "%d%s"]
[White "Stone"]
[Black "Stone"]
[Result "%v"]
[Ending "%v"]

`
	centipawns = 100.0
)

var whiteSign = [chess.NumColors]int{chess.White: 1, chess.Black: -1}

func PGN(games []Game) string {
	var b strings.Builder
	for i := range games {
		g := &games[i]
		fmt.Fprintf(&b, pgnHead, g.Number, kindLetters[g.Kind], g.Result(), g.Ending)
		b.WriteString(movetext(g))
		fmt.Fprintf(&b, " %v\n\n", g.Result())
	}
	return b.String()
}

func movetext(g *Game) string {
	p := board.StartPosition()
	prefix := g.Prefix()
	words := make([]string, 0, 2*len(g.Moves))
	for i, m := range g.Moves {
		if p.Side() == chess.White {
			words = append(words, fmt.Sprintf("%d.", i/chess.NumColors+1))
		}
		words = append(words, notation.SAN(&p, m))
		if i >= prefix {
			words = append(words, "{"+scoreText(g.Labels[i-prefix].Score*whiteSign[p.Side()])+"}")
		}
		p.Make(m)
	}
	return strings.Join(words, " ")
}

func scoreText(white int) string {
	size := max(white, -white)
	if size >= search.MateBound {
		moves := (search.Mate - size + 1) / chess.NumColors
		return fmt.Sprintf("#%d", white/size*moves)
	}
	return fmt.Sprintf("%+.2f", float64(white)/centipawns)
}
