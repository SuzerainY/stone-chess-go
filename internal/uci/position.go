package uci

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	startposToken = "startpos"
	fenToken      = "fen"
	movesToken    = "moves"
)

var (
	errSetup       = errors.New("want startpos or fen <fields>")
	errIllegalMove = errors.New("not a legal move")
)

func (e *Engine) setPosition(args []string) {
	p, err := ParsePosition(args)
	if err != nil {
		e.send("info string position rejected: " + err.Error())
		return
	}
	e.pos = p
}

func ParsePosition(args []string) (board.Position, error) {
	setup, moves := cutMoves(args)
	p, err := parseSetup(setup)
	if err != nil {
		return board.Position{}, err
	}
	if err := playMoves(&p, moves); err != nil {
		return board.Position{}, err
	}
	return p, nil
}

func cutMoves(args []string) ([]string, []string) {
	i := slices.Index(args, movesToken)
	if i < 0 {
		return args, nil
	}
	return args[:i], args[i+1:]
}

func parseSetup(setup []string) (board.Position, error) {
	switch {
	case slices.Equal(setup, []string{startposToken}):
		return board.StartPosition(), nil
	case len(setup) > 0 && setup[0] == fenToken:
		return board.ParseFEN(strings.Join(setup[1:], " "))
	default:
		return board.Position{}, fmt.Errorf("setup %q: %w", strings.Join(setup, " "), errSetup)
	}
}

func playMoves(p *board.Position, moves []string) error {
	for i, text := range moves {
		m, err := legalMove(p, text)
		if err != nil {
			return fmt.Errorf("move %d %q: %w", i+1, text, err)
		}
		p.Make(m)
	}
	return nil
}

func legalMove(p *board.Position, text string) (chess.Move, error) {
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if m.String() == text {
			return m, nil
		}
	}
	return 0, errIllegalMove
}
