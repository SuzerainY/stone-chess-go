package positiontypes

import (
	"math"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	NoMin = math.MinInt
	NoMax = math.MaxInt

	sharedPart = -1
)

type (
	measure    uint8
	role       uint8
	fact       uint8
	recordKind uint8
)

const (
	numberRecord recordKind = iota
	squaresRecord
	factRecord
)

type Number struct {
	What  string
	Value int
	Min   int
	Max   int
}

type Squares struct {
	Role    string
	Squares []chess.Square
}

type Part struct {
	Side    string
	Numbers []Number
	Squares []Squares
	Facts   []string
	Moves   []chess.Move
}

type Proof struct {
	Tag   Tag
	Parts []Part
}

type record struct {
	part  int
	kind  recordKind
	id    uint8
	value int
	min   int
	max   int
	board chess.Bitboard
}

type openPart struct {
	side  chess.Color
	start int
}

type evidence struct {
	on       bool
	position *board.Position
	records  []record
	parts    []openPart
	current  int
	moves    []chess.Move
}

func (e *evidence) reset() {
	e.records, e.parts, e.moves, e.current = e.records[:0], e.parts[:0], e.moves[:0], sharedPart
}

func (e *evidence) within(m measure, value, lo, hi int) bool {
	if e.on {
		e.records = append(e.records, record{
			part: e.current, kind: numberRecord, id: uint8(m), value: value, min: lo, max: hi,
		})
	}
	return lo <= value && value <= hi
}

func (e *evidence) atLeast(m measure, value, lo int) bool {
	return e.within(m, value, lo, NoMax)
}

func (e *evidence) atMost(m measure, value, hi int) bool {
	return e.within(m, value, NoMin, hi)
}

func (e *evidence) exactly(m measure, value, want int) bool {
	return e.within(m, value, want, want)
}

func (e *evidence) holds(f fact, ok bool) bool {
	if e.on && ok {
		e.records = append(e.records, record{part: e.current, kind: factRecord, id: uint8(f)})
	}
	return ok
}

func (e *evidence) mark(r role, b chess.Bitboard) chess.Bitboard {
	if e.on && b != 0 {
		e.records = append(e.records, record{part: e.current, kind: squaresRecord, id: uint8(r), board: b})
	}
	return b
}

func (e *evidence) list(moves []chess.Move) {
	if e.on {
		e.moves = append(e.moves, moves...)
	}
}

func (e *evidence) open(c chess.Color) {
	if e.on {
		e.parts = append(e.parts, openPart{side: c, start: len(e.records)})
		e.current = len(e.parts) - 1
	}
}

func (e *evidence) close(ok bool) bool {
	if e.on && !ok {
		e.records = e.records[:e.parts[e.current].start]
		e.parts = e.parts[:e.current]
	}
	e.current = sharedPart
	return ok
}

func (e *evidence) proof(t Tag) Proof {
	parts := make([]Part, len(e.parts)+1)
	parts[0].Moves = append([]chess.Move(nil), e.moves...)
	for i, p := range e.parts {
		parts[i+1].Side = sideNames[p.side]
	}
	for i := range e.records {
		e.records[i].addTo(&parts[e.records[i].part+1])
	}
	if len(parts[0].Numbers)+len(parts[0].Squares)+len(parts[0].Facts)+len(parts[0].Moves) == 0 {
		parts = parts[1:]
	}
	return Proof{Tag: t, Parts: parts}
}

func (r *record) addTo(p *Part) {
	switch r.kind {
	case numberRecord:
		p.Numbers = append(p.Numbers, Number{What: measureNames[r.id], Value: r.value, Min: r.min, Max: r.max})
	case squaresRecord:
		p.Squares = append(p.Squares, Squares{Role: roleNames[r.id], Squares: squaresOf(r.board)})
	case factRecord:
		p.Facts = append(p.Facts, factNames[r.id])
	}
}

func squaresOf(b chess.Bitboard) []chess.Square {
	squares := make([]chess.Square, 0, b.Count())
	for b != 0 {
		squares = append(squares, b.PopLSB())
	}
	return squares
}

func (tg *Tagger) Prove(p *board.Position) (Set, []Proof) {
	tg.f.read(p)
	tg.e.on, tg.e.position = true, p
	var s Set
	var proofs []Proof
	for t := range definitions {
		tg.e.reset()
		if definitions[t].holds(&tg.f, &tg.e) {
			s |= 1 << t
			proofs = append(proofs, tg.e.proof(Tag(t)))
		}
	}
	tg.e.on, tg.e.position = false, nil
	return s, proofs
}
