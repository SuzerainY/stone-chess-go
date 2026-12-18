package texel

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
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
}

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

func (s *Set) score(i int, p *Params) float64 {
	e := 0.0
	for j := s.starts[i]; j < s.starts[i+1]; j++ {
		e += float64(s.values[j]) * p[s.columns[j]]
	}
	return e
}

func ReadSet(r io.Reader, tr *eval.Tracer) (*Set, error) {
	s := NewSet()
	err := readLines(r, tr, func(t *eval.Trace, result float64) {
		c := t.Coefficients()
		s.Add(&c, result)
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func readLines(r io.Reader, tr *eval.Tracer, use func(t *eval.Trace, result float64)) error {
	lines := bufio.NewScanner(r)
	lines.Buffer(make([]byte, maxLineBytes), maxLineBytes)
	n := 0
	for lines.Scan() {
		n++
		trace, result, err := parseLine(lines.Text(), tr)
		if err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
		use(&trace, result)
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read positions: %w", err)
	}
	if n == 0 {
		return errEmpty
	}
	return nil
}

func parseLine(line string, tr *eval.Tracer) (eval.Trace, float64, error) {
	fen, resultText, cut := strings.CutLast(line, " ")
	result, known := resultsOf[resultText]
	if !cut || !known {
		return eval.Trace{}, 0, fmt.Errorf("%q: %w", line, errLine)
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return eval.Trace{}, 0, err
	}
	trace, ok := tr.Trace(&p)
	if !ok {
		return eval.Trace{}, 0, fmt.Errorf("%q: %w", line, errMopUp)
	}
	return trace, result, nil
}
