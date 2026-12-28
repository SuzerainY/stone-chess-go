package positions

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

const (
	FirstStartPly   = 20
	LastStartPly    = 50
	StartMaxScore   = 200
	startHeadFields = 4
)

type Pool uint8

const (
	OppositeWings Pool = iota
	ThinShield
	NumPools
)

var (
	poolTexts    = [NumPools]string{"O", "S"}
	errStartLine = errors.New("want a pool (O or S), a game, a ply, a score and the UCI moves")
)

func (pl Pool) String() string {
	return poolTexts[pl]
}

type Start struct {
	Pool  Pool
	Game  uint64
	Score int
	Moves []chess.Move
	key   string
}

func (s *Start) Line() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%v %d %d %d", s.Pool, s.Game, len(s.Moves), s.Score)
	for _, m := range s.Moves {
		b.WriteString(" " + m.String())
	}
	return b.String() + "\n"
}

var poolRules = [NumPools]func(*board.Position) bool{
	OppositeWings: startkinds.OppositeWings,
	ThinShield:    startkinds.ThinShield,
}

func FirstAttack(g *selfplay.Game) (Start, bool) {
	if SetOf(g) != Train {
		return Start{}, false
	}
	var found [NumPools]Start
	var seen [NumPools]bool
	p := board.StartPosition()
	prefix := g.Prefix()
	for ply, m := range g.Moves[:min(len(g.Moves), LastStartPly+1)] {
		if ply >= FirstStartPly && ply >= prefix {
			x := played{position: &p, move: m, score: g.Labels[ply-prefix].Score}
			markFirst(&found, &seen, &x, g, ply)
		}
		p.Make(m)
	}
	return preferred(&found, &seen)
}

func preferred(found *[NumPools]Start, seen *[NumPools]bool) (Start, bool) {
	for pl := range NumPools {
		if seen[pl] {
			return found[pl], true
		}
	}
	return Start{}, false
}

func markFirst(found *[NumPools]Start, seen *[NumPools]bool, x *played, g *selfplay.Game, ply int) {
	if verdictOf(x) != Passed || !startkinds.BothQueens(x.position) {
		return
	}
	for pl, rule := range poolRules {
		if !seen[pl] && rule(x.position) {
			seen[pl] = true
			fen := x.position.FEN()
			found[pl] = Start{
				Pool: Pool(pl), Game: g.Number, Score: x.score, Moves: g.Moves[:ply],
				key: keyOf(fen, x.position.Side()),
			}
		}
	}
}

func ParseStart(line string) (Start, error) {
	fields := strings.Fields(line)
	if len(fields) < startHeadFields {
		return Start{}, errStartLine
	}
	pool := Pool(strings.Index("OS", fields[0]))
	game, errGame := strconv.ParseUint(fields[1], 10, 64)
	plies, errPlies := strconv.Atoi(fields[2])
	score, errScore := strconv.Atoi(fields[3])
	if len(fields[0]) != 1 || pool >= NumPools || errGame != nil || errPlies != nil || errScore != nil ||
		plies != len(fields)-startHeadFields {
		return Start{}, fmt.Errorf("%q: %w", line, errStartLine)
	}
	p := board.StartPosition()
	s := Start{Pool: pool, Game: game, Score: score}
	for _, text := range fields[startHeadFields:] {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			return Start{}, fmt.Errorf("%q: %w", line, err)
		}
		s.Moves = append(s.Moves, m)
		p.Make(m)
	}
	s.key = keyOf(p.FEN(), p.Side())
	return s, nil
}

func DrawStarts(candidates []Start, perPool int, seed uint64) []Start {
	var pools [NumPools][]Start
	seen := map[string]struct{}{}
	for _, s := range candidates {
		if _, repeated := seen[s.key]; repeated || max(s.Score, -s.Score) > StartMaxScore {
			continue
		}
		seen[s.key] = struct{}{}
		pools[s.Pool] = append(pools[s.Pool], s)
	}
	for pl := range pools {
		shuffleStarts(pools[pl], seed, uint64(pl))
	}
	o, sh := min(perPool, len(pools[OppositeWings])), min(perPool, len(pools[ThinShield]))
	o, sh = min(len(pools[OppositeWings]), 2*perPool-sh), min(len(pools[ThinShield]), 2*perPool-o)
	drawn := append(append([]Start(nil), pools[OppositeWings][:o]...), pools[ThinShield][:sh]...)
	shuffleStarts(drawn, seed, uint64(NumPools))
	return drawn
}

func shuffleStarts(starts []Start, seed, stream uint64) {
	source := chess.NumberedSplitMix(seed, stream)
	for i := len(starts) - 1; i > 0; i-- {
		j := source.Below(i + 1)
		starts[i], starts[j] = starts[j], starts[i]
	}
}
