package selfplay

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/notation"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	GamesPerChunk  = 1000
	headFields     = 4
	labelSeparator = ":"
	cutMark        = "c"
	repetitionMark = "r"
)

var (
	errLine      = errors.New("not a game as FormatChunk writes it")
	errCount     = fmt.Errorf("want %d games", GamesPerChunk)
	errNumber    = errors.New("game out of order")
	errStarts    = errors.New("want at least one start")
	errScore     = errors.New("a searched move needs a score, and a depth in a labelled run; a random ply neither")
	errAfterEnd  = errors.New("moves after the game ended")
	errEnding    = errors.New("ending does not match the final position")
	errResult    = errors.New("result does not match the ending")
	errLongGame  = errors.New("more plies than the ply cap")
	errUnknownID = errors.New("unknown name")
)

var errDepth = fmt.Errorf("want a depth of 1 to %d, then %q if a limit cut the search and %q if its line ends "+
	"drawn on a position from before it", search.MaxPly, cutMark, repetitionMark)

func (g *Game) line() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d %d %v %v", g.Number, g.Starts, g.Result(), g.Ending)
	prefix := g.Prefix()
	for i, m := range g.Moves {
		b.WriteString(" " + m.String())
		if i >= prefix {
			b.WriteString(g.Labels[i-prefix].text())
		}
	}
	return b.String()
}

func (l *Label) text() string {
	text := labelSeparator + strconv.Itoa(l.Score)
	if l.Depth == 0 {
		return text
	}
	return text + labelSeparator + strconv.Itoa(l.Depth) + labelMarks[indicator(l.Cut)][indicator(l.Repetition)]
}

var labelMarks = [2][2]string{{"", repetitionMark}, {cutMark, cutMark + repetitionMark}}

func FormatChunk(games []Game) string {
	var b strings.Builder
	for i := range games {
		b.WriteString(games[i].line() + "\n")
	}
	return b.String()
}

func ParseChunk(text string, r *Recipe, chunk uint64) ([]Game, error) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) != GamesPerChunk {
		return nil, fmt.Errorf("%d lines: %w", len(lines), errCount)
	}
	games := make([]Game, len(lines))
	for i, line := range lines {
		g, err := parseGame(line, r)
		if err == nil && g.Number != chunk*GamesPerChunk+uint64(i) {
			err = fmt.Errorf("number %d: %w", g.Number, errNumber)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		games[i] = g
	}
	return games, nil
}

func parseGame(line string, r *Recipe) (Game, error) {
	fields := strings.Split(line, " ")
	if len(fields) < headFields || slices.Contains(fields, "") {
		return Game{}, errLine
	}
	g, err := parseHead(fields)
	if err != nil {
		return Game{}, err
	}
	if err := g.checkStart(r, fields[headFields:]); err != nil {
		return Game{}, err
	}
	if err := g.replay(fields[headFields:], r); err != nil {
		return Game{}, err
	}
	if g.Result().String() != fields[2] {
		return Game{}, fmt.Errorf("%s after %v: %w", fields[2], g.Ending, errResult)
	}
	if g.line() != line {
		return Game{}, errLine
	}
	return g, nil
}

func (g *Game) checkStart(r *Recipe, tokens []string) error {
	if r.Attacking(g.Number) && g.Starts != 1 {
		return fmt.Errorf("attacking game %d: %w", g.Number, errStarts)
	}
	if _, plies, fromBook := r.BookStart(g.Number); fromBook && unscoredLead(tokens) < plies {
		return fmt.Errorf("book game %d: %w", g.Number, errScore)
	}
	return nil
}

func parseHead(fields []string) (Game, error) {
	number, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return Game{}, fmt.Errorf("number: %w", err)
	}
	starts, err := strconv.Atoi(fields[1])
	if err != nil || starts < 1 {
		return Game{}, fmt.Errorf("starts %q: %w", fields[1], errStarts)
	}
	ending := slices.Index(endingTexts[:], fields[3])
	if ending < 0 {
		return Game{}, fmt.Errorf("ending %q: %w", fields[3], errUnknownID)
	}
	return Game{Number: number, Starts: starts, Ending: Ending(ending)}, nil
}

func (g *Game) replay(tokens []string, r *Recipe) error {
	if len(tokens) > r.PlyCap {
		return fmt.Errorf("%d plies: %w", len(tokens), errLongGame)
	}
	p := board.StartPosition()
	prefix := r.prefixOf(g.Number, tokens)
	for i, token := range tokens {
		if _, over := endingOf(&p); over {
			return fmt.Errorf("ply %d: %w", i+1, errAfterEnd)
		}
		if err := g.playToken(&p, token, r.labelFields(i >= prefix)); err != nil {
			return fmt.Errorf("ply %d: %w", i+1, err)
		}
	}
	return g.checkEnding(&p, r.PlyCap)
}

func (r *Recipe) prefixOf(number uint64, tokens []string) int {
	if r.unscoredStart(number) {
		return unscoredLead(tokens)
	}
	return r.RandomPlies
}

func unscoredLead(tokens []string) int {
	scored := slices.IndexFunc(tokens, func(token string) bool { return strings.Contains(token, labelSeparator) })
	if scored < 0 {
		return len(tokens)
	}
	return scored
}

func (r *Recipe) labelFields(searched bool) int {
	return indicator(searched) * (1 + indicator(r.Labelled()))
}

func (g *Game) playToken(p *board.Position, token string, fields int) error {
	parts := strings.Split(token, labelSeparator)
	if len(parts) != 1+fields {
		return fmt.Errorf("%q: %w", token, errScore)
	}
	m, err := notation.ParseUCI(p, parts[0])
	if err != nil {
		return err
	}
	if fields > 0 {
		label, err := parseLabel(parts[1:])
		if err != nil {
			return err
		}
		g.Labels = append(g.Labels, label)
	}
	g.Moves = append(g.Moves, m)
	p.Make(m)
	return nil
}

func parseLabel(parts []string) (Label, error) {
	score, err := parseScore(parts[0])
	if err != nil || len(parts) == 1 {
		return Label{Score: score}, err
	}
	depth, repetition := strings.CutSuffix(parts[1], repetitionMark)
	depth, cut := strings.CutSuffix(depth, cutMark)
	d, err := strconv.Atoi(depth)
	if err != nil || d < 1 || d > search.MaxPly {
		return Label{}, fmt.Errorf("depth %q: %w", parts[1], errDepth)
	}
	return Label{Score: score, Depth: d, Cut: cut, Repetition: repetition}, nil
}

func parseScore(text string) (int, error) {
	score, err := strconv.Atoi(text)
	if err != nil || score < -search.Mate || score > search.Mate {
		return 0, fmt.Errorf("score %q: %w", text, errScore)
	}
	return score, nil
}

func (g *Game) checkEnding(p *board.Position, plyCap int) error {
	ending, over := endingOf(p)
	if over != (g.Ending != PlyCap) || over && ending != g.Ending {
		return fmt.Errorf("%v: %w", g.Ending, errEnding)
	}
	if !over && len(g.Moves) != plyCap {
		return fmt.Errorf("%v after %d plies: %w", g.Ending, len(g.Moves), errEnding)
	}
	return nil
}
