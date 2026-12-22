package texel

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const maxLineBytes = 1 << 10

var (
	errLine   = errors.New("want a FEN, a space and 1-0, 0-1 or 1/2-1/2")
	errMopUp  = errors.New("the mop-up applies, so the weights cannot score it")
	errEmpty  = errors.New("no positions")
	resultsOf = map[string]float64{"1-0": 1, "0-1": 0, "1/2-1/2": 0.5}
)

type Params [eval.NumTuned]float64

type Set struct {
	starts  []int32
	columns []uint16
	values  []float32
	results []float64
	seen    Occupancy
}

type labelled struct {
	position board.Position
	trace    eval.Trace
	result   float64
}

var whiteView = [chess.NumColors]chess.Square{chess.White: 0, chess.Black: 56}

func NewSet() *Set {
	return &Set{starts: []int32{0}}
}

func (s *Set) Len() int {
	return len(s.results)
}

func (s *Set) Add(c *eval.Coefficients, result float64) {
	for k, x := range c[:eval.NumTuned] {
		if x != 0 {
			s.columns = append(s.columns, uint16(k))
			s.values = append(s.values, float32(x))
		}
	}
	s.starts = append(s.starts, int32(len(s.columns)))
	s.results = append(s.results, result)
}

func (s *Set) Occupancy() *Occupancy {
	return &s.seen
}

func (s *Set) see(l *labelled) {
	for pc := range chess.NoPiece {
		for b := l.position.Pieces(pc); b != 0; {
			s.seen.Squares[pc.Type()][b.PopLSB()^whiteView[pc.Color()]]++
		}
	}
	for pt := range l.trace.Mobility {
		for count, n := range &l.trace.Mobility[pt] {
			s.seen.Mobility[pt][count] += n
		}
	}
	for units, n := range &l.trace.Danger {
		s.seen.Danger[units] += n
	}
	for d, n := range &l.trace.Weak {
		s.seen.Weak[d] += n
	}
	for f, n := range &l.trace.Rooks {
		s.seen.Rooks[f] += n
	}
}

func (s *Set) score(i int, p *Params) float64 {
	e := 0.0
	for j := s.starts[i]; j < s.starts[i+1]; j++ {
		e += float64(s.values[j]) * p[s.columns[j]]
	}
	return e
}

func ReadSet(r io.Reader) (*Set, error) {
	s := NewSet()
	err := readLines(r, func(l *labelled) {
		c := l.trace.Coefficients()
		s.Add(&c, l.result)
		s.see(l)
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func readLines(r io.Reader, use func(l *labelled)) error {
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, maxLineBytes), maxLineBytes)
	n := 0
	for lines.Scan() {
		n++
		l, err := parseLine(lines.Text())
		if err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		use(&l)
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read positions: %w", err)
	}
	if n == 0 {
		return errEmpty
	}
	return nil
}

func parseLine(line string) (labelled, error) {
	fen, resultText, cut := strings.CutLast(line, " ")
	result, known := resultsOf[resultText]
	if !cut || !known {
		return labelled{}, fmt.Errorf("%q: %w", line, errLine)
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return labelled{}, err
	}
	trace, ok := eval.TraceOf(&p)
	if !ok {
		return labelled{}, fmt.Errorf("%q: %w", line, errMopUp)
	}
	return labelled{position: p, trace: trace, result: result}, nil
}
