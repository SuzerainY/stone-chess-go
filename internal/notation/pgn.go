package notation

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type Game struct {
	Tags     map[string]string
	StartFEN string
	Comments []string
	Plies    []Ply
	Result   string
}

type Ply struct {
	Move       chess.Move
	SAN        string
	Comments   []string
	Variations []Variation
}

type Variation struct {
	SAN      []string
	Comments []string
}

const fenTag = "FEN"

var results = []string{"1-0", "0-1", "1/2-1/2", "*"}

var (
	ErrUnbalancedVariation = errors.New("unbalanced variation")
	ErrVariationBeforeMove = errors.New("variation before the first move")
)

func ParseGames(text string) ([]Game, error) {
	tokens, err := tokenize(text)
	if err != nil {
		return nil, fmt.Errorf("parse pgn: %w", err)
	}
	var r reader
	for _, t := range tokens {
		if err := r.read(t); err != nil {
			return nil, fmt.Errorf("parse pgn: game %d, ply %d: %w", len(r.games)+1, len(r.game.Plies)+1, err)
		}
	}
	if r.depth != 0 {
		return nil, fmt.Errorf("parse pgn: game %d: %w", len(r.games)+1, ErrUnbalancedVariation)
	}
	r.finish()
	return r.games, nil
}

type reader struct {
	games   []Game
	game    Game
	pos     board.Position
	started bool
	depth   int
}

func (r *reader) read(t token) error {
	switch t.kind {
	case tagToken:
		return r.tag(t.name, t.value)
	case commentToken:
		r.comment(t.value)
	case openToken:
		return r.open()
	case closeToken:
		return r.close()
	case symbolToken:
		return r.symbol(t.value)
	}
	return nil
}

func (r *reader) tag(name, value string) error {
	if r.depth != 0 {
		return ErrUnbalancedVariation
	}
	if r.started || r.game.Result != "" {
		r.finish()
	}
	if r.game.Tags == nil {
		r.game.Tags = map[string]string{}
	}
	r.game.Tags[name] = value
	return nil
}

func (r *reader) comment(text string) {
	plies := r.game.Plies
	switch {
	case r.depth == 0 && len(plies) == 0:
		r.game.Comments = append(r.game.Comments, text)
	case r.depth == 0:
		last := &plies[len(plies)-1]
		last.Comments = append(last.Comments, text)
	case r.depth == 1:
		v := r.variation()
		v.Comments = append(v.Comments, text)
	}
}

func (r *reader) open() error {
	if r.depth == 0 {
		if len(r.game.Plies) == 0 {
			return ErrVariationBeforeMove
		}
		last := &r.game.Plies[len(r.game.Plies)-1]
		last.Variations = append(last.Variations, Variation{})
	}
	r.depth++
	return nil
}

func (r *reader) close() error {
	if r.depth == 0 {
		return ErrUnbalancedVariation
	}
	r.depth--
	return nil
}

func (r *reader) variation() *Variation {
	last := &r.game.Plies[len(r.game.Plies)-1]
	return &last.Variations[len(last.Variations)-1]
}

func (r *reader) symbol(text string) error {
	if slices.Contains(results, text) {
		r.result(text)
		return nil
	}
	san := stripMoveNumber(text)
	switch {
	case san == "" || r.depth > 1:
		return nil
	case r.depth == 1:
		v := r.variation()
		v.SAN = append(v.SAN, san)
		return nil
	default:
		return r.play(san)
	}
}

func (r *reader) result(text string) {
	if r.depth == 0 {
		r.game.Result = text
		r.finish()
	}
}

func (r *reader) play(san string) error {
	if !r.started {
		if err := r.start(); err != nil {
			return err
		}
	}
	m, err := ParseSAN(&r.pos, san)
	if err != nil {
		return err
	}
	r.pos.Make(m)
	r.game.Plies = append(r.game.Plies, Ply{Move: m, SAN: san})
	return nil
}

func (r *reader) start() error {
	r.pos = board.StartPosition()
	if fen, ok := r.game.Tags[fenTag]; ok {
		p, err := board.ParseFEN(fen)
		if err != nil {
			return fmt.Errorf("fen tag: %w", err)
		}
		r.pos = p
	}
	r.game.StartFEN = r.pos.FEN()
	r.started = true
	return nil
}

func (r *reader) finish() {
	if r.game.Tags != nil || r.game.Comments != nil || r.game.Plies != nil || r.game.Result != "" {
		r.games = append(r.games, r.game)
	}
	r.game = Game{}
	r.started = false
}

func stripMoveNumber(text string) string {
	n := digitRun(text)
	if n == 0 || n == len(text) || text[n] != '.' {
		return text
	}
	return strings.TrimLeft(text[n:], ".")
}
