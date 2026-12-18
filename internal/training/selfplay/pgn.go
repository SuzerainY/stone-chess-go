package selfplay

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	pgnHead = `[Event "Stone self-play"]
[Site "?"]
[Date "????.??.??"]
[Round "%d"]
[White "Stone"]
[Black "Stone"]
[Result "%v"]
[Ending "%v"]

`
	centipawns = 100.0
)

var whiteSign = [chess.NumColors]int{chess.White: 1, chess.Black: -1}

func PGN(games []Game, r *Recipe) string {
	var b strings.Builder
	for i := range games {
		g := &games[i]
		fmt.Fprintf(&b, pgnHead, g.Number, g.Result(), g.Ending)
		b.WriteString(movetext(g, r.RandomPlies))
		fmt.Fprintf(&b, " %v\n\n", g.Result())
	}
	return b.String()
}

func movetext(g *Game, randomPlies int) string {
	p := board.StartPosition()
	words := make([]string, 0, 2*len(g.Moves))
	for i, m := range g.Moves {
		if p.Side() == chess.White {
			words = append(words, fmt.Sprintf("%d.", i/chess.NumColors+1))
		}
		words = append(words, notation.SAN(&p, m))
		if i >= randomPlies {
			words = append(words, "{"+scoreText(g.Scores[i-randomPlies]*whiteSign[p.Side()])+"}")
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
