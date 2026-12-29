package imbalance

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

var statusTexts = [2]string{"reached", "short"}

type sourceTally struct {
	candidates, labelled, added, kept int
}

type TopUp struct {
	file       File
	selections [netdata.NumImbalances]selection
	short      [netdata.NumImbalances]bool
	keptBefore [netdata.NumImbalances]int
	keys       map[uint64]bool
	pending    []Position
	sources    [netdata.NumImbalances][]string
	tallies    [netdata.NumImbalances]map[string]*sourceTally
}

func NewTopUp(f *File) (*TopUp, error) {
	if !f.Labelled() {
		return nil, ErrUnlabelled
	}
	if f.Evaluation != BaselineEvaluation {
		return nil, fmt.Errorf("%w: %s", ErrNotBaseline, f.Evaluation)
	}
	t := &TopUp{file: File{Evaluation: f.Evaluation, Positions: slices.Clone(f.Positions)}, keys: map[uint64]bool{}}
	for i := range t.file.Positions {
		p := &t.file.Positions[i]
		b, err := board.ParseFEN(p.FEN)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.FEN, err)
		}
		t.keys[b.Key()] = true
		t.selections[p.Class].take(p.WDL)
	}
	for i := range netdata.NumImbalances {
		t.keptBefore[i] = t.selections[i].kept
		t.short[i] = t.stillShort(i)
		t.tallies[i] = map[string]*sourceTally{}
	}
	return t, nil
}

func (t *TopUp) stillShort(i netdata.Imbalance) bool {
	return t.selections[i].kept < Minimums[i]
}

func (t *TopUp) Short() bool {
	return slices.Contains(t.short[:], true)
}

func (t *TopUp) AddPGN(source, text string, trained func(*board.Position) bool) error {
	if err := checkSource(source); err != nil {
		return err
	}
	games, err := notation.ParseGames(text)
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	for i := range games {
		start, err := board.ParseFEN(games[i].StartFEN)
		if err != nil {
			return fmt.Errorf("%s: game %d: %w", source, i+1, err)
		}
		t.addGame(source, &start, movesOf(&games[i]), trained)
	}
	return nil
}

func (t *TopUp) addGame(source string, start *board.Position, moves []chess.Move, trained func(*board.Position) bool) {
	eachReached(start, moves, netdata.ReachedImbalances(start, moves), func(c netdata.Imbalance, p *board.Position) {
		t.consider(c, source, p, trained)
	})
}

func movesOf(g *notation.Game) []chess.Move {
	moves := make([]chess.Move, len(g.Plies))
	for i := range g.Plies {
		moves[i] = g.Plies[i].Move
	}
	return moves
}

func (t *TopUp) consider(c netdata.Imbalance, source string, p *board.Position, trained func(*board.Position) bool) {
	if !t.short[c] || t.keys[p.Key()] || trained(p) {
		return
	}
	t.keys[p.Key()] = true
	t.pending = append(t.pending, Position{Class: c, Source: source, FEN: p.FEN()})
	t.tally(c, source).candidates++
}

func (t *TopUp) tally(c netdata.Imbalance, source string) *sourceTally {
	s, ok := t.tallies[c][source]
	if !ok {
		s = &sourceTally{}
		t.tallies[c][source] = s
		t.sources[c] = append(t.sources[c], source)
	}
	return s
}

func (t *TopUp) Next(n int) File {
	var batch File
	for len(t.pending) > 0 && len(batch.Positions) < n {
		p := t.pending[0]
		t.pending = t.pending[1:]
		if t.stillShort(p.Class) {
			batch.Positions = append(batch.Positions, p)
		}
	}
	return batch
}

func (t *TopUp) Take(labelled *File) {
	for _, p := range labelled.Positions {
		s := t.tally(p.Class, p.Source)
		s.labelled++
		if !t.stillShort(p.Class) {
			continue
		}
		t.file.Positions = append(t.file.Positions, p)
		s.added++
		s.kept += indicator(t.selections[p.Class].take(p.WDL))
	}
}

func (t *TopUp) File() File {
	return t.file
}

func (t *TopUp) Text() string {
	var b strings.Builder
	for c := range netdata.NumImbalances {
		fmt.Fprintf(&b, "%v kept-before %d kept %d minimum %d %s\n", c, t.keptBefore[c], t.selections[c].kept,
			Minimums[c], statusTexts[indicator(t.stillShort(c))])
		for _, source := range t.sources[c] {
			s := t.tallies[c][source]
			fmt.Fprintf(&b, "%v source %s candidates %d labelled %d added %d kept %d\n", c, source, s.candidates,
				s.labelled, s.added, s.kept)
		}
	}
	return b.String()
}
