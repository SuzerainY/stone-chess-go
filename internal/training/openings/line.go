package openings

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	epdFields = 4
	pgnGame   = `[Event "Stone opening book, line %d"]
[Site "?"]
[Date "????.??.??"]
[Round "?"]
[White "?"]
[Black "?"]
[Result "*"]

%s *

`
)

var errNoLines = errors.New("the book holds no lines")

type Line struct {
	UCI string
	SAN string
	EPD string
}

type Files struct {
	UCI string
	PGN string
	EPD string
}

func newLine(moves []chess.Move) Line {
	p := board.StartPosition()
	uci, san := make([]string, len(moves)), make([]string, 0, len(moves)+len(moves)/2)
	for i, m := range moves {
		uci[i] = m.String()
		if p.Side() == chess.White {
			san = append(san, fmt.Sprintf("%d.", i/chess.NumColors+1))
		}
		san = append(san, notation.SAN(&p, m))
		p.Make(m)
	}
	return Line{UCI: strings.Join(uci, " "), SAN: strings.Join(san, " "), EPD: epd(&p)}
}

func epd(p *board.Position) string {
	return strings.Join(strings.Fields(p.FEN())[:epdFields], " ")
}

func Format(lines []Line) Files {
	var uci, pgn, positions strings.Builder
	for i, l := range lines {
		uci.WriteString(l.UCI + "\n")
		fmt.Fprintf(&pgn, pgnGame, i+1, l.SAN)
		positions.WriteString(l.EPD + "\n")
	}
	return Files{UCI: uci.String(), PGN: pgn.String(), EPD: positions.String()}
}

func ParseBook(uci string) ([][]chess.Move, error) {
	if uci == "" {
		return nil, errNoLines
	}
	rows := strings.Split(strings.TrimSuffix(uci, "\n"), "\n")
	book := make([][]chess.Move, len(rows))
	for i, row := range rows {
		moves, err := parseLine(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		book[i] = moves
	}
	return book, nil
}

func parseLine(row string) ([]chess.Move, error) {
	p := board.StartPosition()
	texts := strings.Split(row, " ")
	moves := make([]chess.Move, len(texts))
	for i, text := range texts {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			return nil, fmt.Errorf("ply %d: %w", i+1, err)
		}
		moves[i] = m
		p.Make(m)
	}
	return moves, nil
}

func finalPosition(moves []chess.Move) board.Position {
	p := board.StartPosition()
	for _, m := range moves {
		p.Make(m)
	}
	return p
}
