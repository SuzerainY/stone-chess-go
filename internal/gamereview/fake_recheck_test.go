package gamereview

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	fakeDeepNodes   = 10_000
	fakeDeepDepth   = 20
	fakeMateRank    = 1_000_000
	multiPVSetting  = "setoption name MultiPV value "
	searchMovesWord = "searchmoves"
)

type fakeGo struct {
	nodes uint64
	depth int
	moves []string
}

type fakeScore struct {
	mate  bool
	value int
}

type fakeLine struct {
	move  string
	score fakeScore
}

func (f *fakeOracle) setOption(line string) error {
	value, ok := strings.CutPrefix(line, multiPVSetting)
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(value)
	f.multiPV = n
	return err
}

func (f *fakeOracle) search(line string) error {
	g, err := parseFakeGo(line)
	if err != nil {
		return err
	}
	if g.nodes < fakeDeepNodes && g.depth == 0 {
		return f.shallowSearch()
	}
	if f.mode == fakeAnyMove {
		g.moves = nil
	}
	if f.mode == fakeShort && g.depth > 0 {
		g.depth--
	}
	return f.deepSearch(&g)
}

func parseFakeGo(line string) (fakeGo, error) {
	fields := strings.Fields(line)
	var g fakeGo
	var err error
	for i := 1; i+1 < len(fields); i += 2 {
		switch fields[i] {
		case "nodes":
			g.nodes, err = strconv.ParseUint(fields[i+1], 10, 64)
		case "depth":
			g.depth, err = strconv.Atoi(fields[i+1])
		case searchMovesWord:
			g.moves = fields[i+1:]
			return g, err
		}
		if err != nil {
			return g, err
		}
	}
	return g, nil
}

func (f *fakeOracle) deepSearch(g *fakeGo) error {
	lines, err := f.rankedLines(g.moves)
	if err != nil {
		return err
	}
	for i := range min(f.multiPV, len(lines)) {
		depth := cmp.Or(g.depth, fakeDeepDepth-i)
		info := fmt.Sprintf("info depth %d multipv %d score %s nodes 1 pv %s",
			depth, i+1, lines[i].score.text(), lines[i].move)
		if err := f.say(info); err != nil {
			return err
		}
	}
	return f.say("bestmove " + lines[0].move)
}

func (f *fakeOracle) rankedLines(only []string) ([]fakeLine, error) {
	var list board.MoveList
	f.position.GenerateLegal(&list)
	var lines []fakeLine
	for _, m := range list.Moves() {
		if len(only) > 0 && !slices.Contains(only, m.String()) {
			continue
		}
		child := f.position
		child.Make(m)
		s, err := f.childScore(&child)
		if err != nil {
			return nil, err
		}
		lines = append(lines, fakeLine{move: m.String(), score: s.forParent()})
	}
	slices.SortStableFunc(lines, func(a, b fakeLine) int { return cmp.Compare(b.score.rank(), a.score.rank()) })
	return lines, nil
}

func (f *fakeOracle) childScore(child *board.Position) (fakeScore, error) {
	if legalMoves(child) == 0 {
		return fakeScore{mate: child.InCheck()}, nil
	}
	key := positionKey(child.FEN())
	answer := f.answers[key]
	text := cmp.Or(answer.deep, answer.score, "cp "+strconv.Itoa(fakeMaterial(key)))
	kind, value, _ := strings.Cut(text, " ")
	n, err := strconv.Atoi(value)
	return fakeScore{mate: kind == "mate", value: n}, err
}

func (s fakeScore) forParent() fakeScore {
	if s.mate && s.value == 0 {
		return fakeScore{mate: true, value: 1}
	}
	return fakeScore{mate: s.mate, value: -s.value}
}

func (s fakeScore) rank() int {
	switch {
	case !s.mate:
		return s.value
	case s.value > 0:
		return fakeMateRank - s.value
	default:
		return -fakeMateRank - s.value
	}
}

func (s fakeScore) text() string {
	if s.mate {
		return "mate " + strconv.Itoa(s.value)
	}
	return "cp " + strconv.Itoa(s.value)
}
