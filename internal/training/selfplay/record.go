package selfplay

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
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
	errBranch    = errors.New("not a branch its parent's plan allows")
)

var errDepth = fmt.Errorf("want a depth of 1 to %d, then %q if a limit cut the search and %q if its line ends "+
	"drawn on a position from before it", search.MaxPly, cutMark, repetitionMark)

func (g *Game) line() string {
	var b strings.Builder
	b.WriteString(g.head())
	prefix := g.Prefix()
	for i := g.Fork; i < len(g.Moves); i++ {
		b.WriteString(" " + g.Moves[i].String())
		if i >= prefix {
			b.WriteString(g.Labels[i-prefix].text())
		}
	}
	return b.String()
}

func (g *Game) head() string {
	return g.ID() + fmt.Sprintf(" %d %v %v", g.Starts, g.Result(), g.Ending)
}

func (g *Game) ID() string {
	if g.Kind == startkinds.Ordinary {
		return strconv.FormatUint(g.Number, 10)
	}
	return fmt.Sprintf("%d%s %d", g.Number, kindLetters[g.Kind], g.Fork)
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

type chunkReader struct {
	recipe  *Recipe
	next    uint64
	games   []Game
	parent  Game
	planned []plannedBranch
}

func ParseChunk(text string, r *Recipe, chunk uint64) ([]Game, error) {
	c := chunkReader{recipe: r, next: chunk * GamesPerChunk}
	for i, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if err := c.read(line); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	if c.next != (chunk+1)*GamesPerChunk {
		return nil, fmt.Errorf("%d games: %w", c.next-chunk*GamesPerChunk, errCount)
	}
	return c.games, nil
}

func (c *chunkReader) read(line string) error {
	fields := strings.Split(line, " ")
	if len(fields) < headFields || slices.Contains(fields, "") {
		return errLine
	}
	if _, letter := splitKind(fields[0]); letter != kindLetters[startkinds.Ordinary] {
		return c.readBranch(line, fields)
	}
	g, err := parseGame(line, c.recipe)
	if err == nil && g.Number != c.next {
		err = fmt.Errorf("number %d: %w", g.Number, errNumber)
	}
	if err != nil {
		return err
	}
	c.next++
	c.games = append(c.games, g)
	c.parent = g
	c.planned, _ = c.recipe.branchPlan(&g)
	return nil
}

func splitKind(text string) (string, string) {
	number := strings.TrimRightFunc(text, func(r rune) bool { return r < '0' || r > '9' })
	return number, text[len(number):]
}

func (c *chunkReader) readBranch(line string, fields []string) error {
	number, letter := splitKind(fields[0])
	kind := startkinds.Kind(slices.Index(kindLetters[:], letter))
	fork, err := strconv.Atoi(fields[1])
	if err != nil || len(fields) == headFields || number != strconv.FormatUint(c.parent.Number, 10) {
		return fmt.Errorf("%q after game %d: %w", fields[0], c.parent.Number, errBranch)
	}
	head := slices.Concat([]string{number}, fields[2:])
	g, err := parseHead(head)
	if err != nil {
		return err
	}
	planned := slices.IndexFunc(c.planned, func(b plannedBranch) bool { return b.allows(kind, fork, g.Starts) })
	if planned < 0 {
		return fmt.Errorf("%s at ply %d after %d starts: %w", fields[0], fork, g.Starts, errBranch)
	}
	c.planned = c.planned[planned+1:]
	g.Kind, g.Fork, g.Moves = kind, fork, slices.Clone(c.parent.Moves[:fork])
	if err := g.finish(line, head, c.recipe, fork+BranchPlies); err != nil {
		return err
	}
	c.games = append(c.games, g)
	return nil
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
	if err := g.finish(line, fields, r, r.prefixOf(g.Number, fields[headFields:])); err != nil {
		return Game{}, err
	}
	return g, nil
}

func (g *Game) finish(line string, fields []string, r *Recipe, prefix int) error {
	if err := g.replay(fields[headFields:], r, prefix); err != nil {
		return err
	}
	if g.Result().String() != fields[2] {
		return fmt.Errorf("%s after %v: %w", fields[2], g.Ending, errResult)
	}
	if g.line() != line {
		return errLine
	}
	return nil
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

func (g *Game) replay(tokens []string, r *Recipe, prefix int) error {
	if len(g.Moves)+len(tokens) > r.PlyCap {
		return fmt.Errorf("%d plies: %w", len(g.Moves)+len(tokens), errLongGame)
	}
	p := board.StartPosition()
	for _, m := range g.Moves {
		p.Make(m)
	}
	for _, token := range tokens {
		ply := len(g.Moves)
		if _, over := endingOf(&p); over {
			return fmt.Errorf("ply %d: %w", ply+1, errAfterEnd)
		}
		if err := g.playToken(&p, token, r.labelFields(ply >= prefix)); err != nil {
			return fmt.Errorf("ply %d: %w", ply+1, err)
		}
	}
	return g.checkEnding(&p, r.PlyCap)
}

func (r *Recipe) prefixOf(number uint64, tokens []string) int {
	if r.unscoredStart(number) {
		return unscoredLead(tokens)
	}
	return r.OrdinaryPlies(number)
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
