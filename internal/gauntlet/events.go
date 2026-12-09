package gauntlet

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

const (
	eventSchema     = 1
	maxEventBytes   = 1 << 20
	firstEventBytes = 64 << 10
)

var (
	errEvents      = errors.New("bad fastchess event stream")
	errSchema      = fmt.Errorf("want event schema %d", eventSchema)
	errGameTwice   = errors.New("game started twice")
	errUnknownGame = errors.New("game finished or aborted without starting")
	errEndedTwice  = errors.New("game ended twice")
	errResult      = errors.New("want a result of 1-0, 0-1 or 1/2-1/2")
)

var whiteHalfPoints = map[string]int{"1-0": 2, "1/2-1/2": 1, "0-1": 0}

type event struct {
	Event       string   `json:"event"`
	Schema      int      `json:"schema"`
	Version     string   `json:"version"`
	TotalGames  int      `json:"total_games"`
	Game        int      `json:"game"`
	Round       int      `json:"round"`
	White       string   `json:"white"`
	Black       string   `json:"black"`
	StartFEN    string   `json:"start_fen"`
	Opening     []string `json:"opening"`
	Result      string   `json:"result"`
	Termination string   `json:"termination"`
	Reason      string   `json:"reason"`
}

type game struct {
	id          int
	round       int
	white       string
	black       string
	startFEN    string
	opening     []string
	result      string
	termination string
	reason      string
	ended       bool
	aborted     bool
}

type block struct {
	version string
	total   int
	ending  string
	games   map[int]*game
}

type eventHandler func(b *block, e *event) error

var eventHandlers = map[string]eventHandler{
	"tournament_started":  (*block).start,
	"game_started":        (*block).startGame,
	"game_finished":       (*block).finishGame,
	"game_aborted":        (*block).abortGame,
	"tournament_finished": (*block).finish,
}

func readBlock(r io.Reader) (block, error) {
	b := block{games: map[int]*game{}}
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 0, firstEventBytes), maxEventBytes)
	for line := 1; s.Scan(); line++ {
		if err := b.apply(s.Bytes()); err != nil {
			return block{}, fmt.Errorf("%w: line %d: %w", errEvents, line, err)
		}
	}
	if err := s.Err(); err != nil {
		return block{}, fmt.Errorf("%w: %w", errEvents, err)
	}
	return b, nil
}

func (b *block) apply(line []byte) error {
	var e event
	if err := json.Unmarshal(line, &e); err != nil {
		return err
	}
	handle, ok := eventHandlers[e.Event]
	if !ok {
		return nil
	}
	return handle(b, &e)
}

func (b *block) start(e *event) error {
	if e.Schema != eventSchema {
		return fmt.Errorf("schema %d: %w", e.Schema, errSchema)
	}
	b.version = e.Version
	b.total = e.TotalGames
	return nil
}

func (b *block) startGame(e *event) error {
	if _, ok := b.games[e.Game]; ok {
		return fmt.Errorf("game %d: %w", e.Game, errGameTwice)
	}
	b.games[e.Game] = &game{
		id: e.Game, round: e.Round, white: e.White, black: e.Black, startFEN: e.StartFEN, opening: e.Opening,
	}
	return nil
}

func (b *block) finishGame(e *event) error {
	g, err := b.open(e.Game)
	if err != nil {
		return err
	}
	if _, ok := whiteHalfPoints[e.Result]; !ok {
		return fmt.Errorf("game %d result %q: %w", e.Game, e.Result, errResult)
	}
	g.result, g.termination, g.reason, g.ended = e.Result, e.Termination, e.Reason, true
	return nil
}

func (b *block) abortGame(e *event) error {
	g, err := b.open(e.Game)
	if err != nil {
		return err
	}
	g.reason, g.ended, g.aborted = e.Reason, true, true
	return nil
}

func (b *block) open(id int) (*game, error) {
	g, ok := b.games[id]
	switch {
	case !ok:
		return nil, fmt.Errorf("game %d: %w", id, errUnknownGame)
	case g.ended:
		return nil, fmt.Errorf("game %d: %w", id, errEndedTwice)
	}
	return g, nil
}

func (b *block) finish(e *event) error {
	b.ending = e.Reason
	return nil
}

func (b *block) finished() []*game {
	var games []*game
	for _, g := range b.games {
		if g.ended && !g.aborted {
			games = append(games, g)
		}
	}
	slices.SortFunc(games, func(x, y *game) int { return x.id - y.id })
	return games
}
