package gamereview

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	unknownColour = chess.NumColors
	stonePVPlies  = 8
	halfmoveField = 4
	fullmoveField = 5
)

var (
	errBothSides = errors.New("both sides carry engine evals")
	errFEN       = errors.New("FEN has no such number field")
)

type move struct {
	number      int
	fullmove    int
	colour      chess.Color
	fen         string
	halfmove    int
	uci         string
	san         string
	material    [chess.NumColors]string
	phase       int
	legal       int
	clockBefore time.Duration
	clockAfter  time.Duration
	eval        stoneEval
	evaluated   bool
	pv          string
}

type replay struct {
	startFEN string
	moves    []move
	final    board.Position
	stone    chess.Color
	fullmove int
	lastClks [chess.NumColors]time.Duration
}

type plyReader func(r *replay, p *board.Position, ply *notation.Ply, number int) (move, error)

func replayGame(g *notation.Game, tc timeControl) (replay, error) {
	return replayPlies(g, [chess.NumColors]time.Duration{tc.base, tc.base}, (*replay).play)
}

func replayPlies(g *notation.Game, clocks [chess.NumColors]time.Duration, read plyReader) (replay, error) {
	p, err := startPosition(g)
	if err != nil {
		return replay{}, fmt.Errorf("start position: %w", err)
	}
	startFEN := p.FEN()
	fullmove, err := fenNumber(startFEN, fullmoveField)
	if err != nil {
		return replay{}, err
	}
	r := replay{startFEN: startFEN, stone: unknownColour, fullmove: fullmove, lastClks: clocks}
	for i := range g.Plies {
		m, err := read(&r, &p, &g.Plies[i], i+1)
		if err != nil {
			return replay{}, fmt.Errorf("ply %d: %w", i+1, err)
		}
		r.moves = append(r.moves, m)
	}
	r.final = p
	return r, nil
}

func (r *replay) play(p *board.Position, ply *notation.Ply, number int) (move, error) {
	after, err := clockAfter(ply.Comments)
	if err != nil {
		return move{}, err
	}
	m, err := r.newMove(p, ply, number)
	if err != nil {
		return move{}, err
	}
	m.clockBefore, m.clockAfter = r.lastClks[m.colour], after
	r.lastClks[m.colour] = after
	if err := r.readEval(&m, ply.Variations); err != nil {
		return move{}, err
	}
	r.advance(p, ply.Move)
	return m, nil
}

func (r *replay) playUntimed(p *board.Position, ply *notation.Ply, number int) (move, error) {
	m, err := r.newMove(p, ply, number)
	if err != nil {
		return move{}, err
	}
	r.advance(p, ply.Move)
	return m, nil
}

func (r *replay) newMove(p *board.Position, ply *notation.Ply, number int) (move, error) {
	fen := p.FEN()
	halfmove, err := fenNumber(fen, halfmoveField)
	if err != nil {
		return move{}, err
	}
	return move{
		number:   number,
		fullmove: r.fullmove,
		colour:   p.Side(),
		fen:      fen,
		halfmove: halfmove,
		uci:      ply.Move.String(),
		san:      ply.SAN,
		material: materials(p),
		phase:    eval.Phase(p),
		legal:    legalMoves(p),
	}, nil
}

func (r *replay) advance(p *board.Position, m chess.Move) {
	colour := p.Side()
	p.Make(m)
	r.fullmove += int(colour)
}

func (r *replay) readEval(m *move, variations []notation.Variation) error {
	for _, v := range variations {
		text, ok := command(v.Comments, evalCommand)
		if !ok {
			continue
		}
		e, err := parseEval(text)
		if err != nil {
			return err
		}
		if r.stone != unknownColour && r.stone != m.colour {
			return errBothSides
		}
		r.stone = m.colour
		m.eval, m.evaluated = povEval(e, m.colour), true
		m.pv = strings.Join(v.SAN[:min(len(v.SAN), stonePVPlies)], " ")
		return nil
	}
	return nil
}

func povEval(e stoneEval, mover chess.Color) stoneEval {
	if mover == chess.Black {
		e.score = e.score.negated()
	}
	return e
}

func legalMoves(p *board.Position) int {
	var list board.MoveList
	p.GenerateLegal(&list)
	return list.Len()
}

func fenNumber(fen string, field int) (int, error) {
	fields := strings.Fields(fen)
	if len(fields) <= field {
		return 0, fmt.Errorf("%w %d: %q", errFEN, field, fen)
	}
	n, err := strconv.Atoi(fields[field])
	if err != nil {
		return 0, fmt.Errorf("%w %d: %q", errFEN, field, fen)
	}
	return n, nil
}

func startPosition(g *notation.Game) (board.Position, error) {
	if fen, ok := g.Tags[fenTag]; ok {
		return board.ParseFEN(fen)
	}
	return board.StartPosition(), nil
}
