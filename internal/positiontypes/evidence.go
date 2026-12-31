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
	pairKind   uint8
)

const (
	numberRecord recordKind = iota
	squaresRecord
	attackRecord
	factRecord
	moveRecord
)

const (
	noPair pairKind = iota
	eitherWay
	whiteLessBlack
	blackLessWhite
)

type Number struct {
	What  string
	Value int
	Min   int
	Max   int
	Scale string
	Sides *Sides
}

type Sides struct {
	White int
	Black int
	Of    string
}

type Squares struct {
	Role    string
	Piece   string
	From    chess.Square
	Squares []chess.Square
}

type Move struct {
	Piece     string
	From      chess.Square
	To        chess.Square
	Promotion string
}

type Part struct {
	Side    string
	Numbers []Number
	Squares []Squares
	Facts   []string
	Moves   []Move
}

type Proof struct {
	Tag   Tag
	Parts []Part
}

type record struct {
	part  int
	kind  recordKind
	id    uint8
	pair  pairKind
	value int
	min   int
	max   int
	sides [chess.NumColors]int
	board chess.Bitboard
	from  chess.Square
}

type openPart struct {
	side  chess.Color
	start int
}

type evidence struct {
	on       bool
	position *board.Position
	relaxed  relaxation
	records  []record
	parts    []openPart
	current  int
}

func (e *evidence) reset() {
	e.records, e.parts, e.current = e.records[:0], e.parts[:0], sharedPart
}

func (e *evidence) within(m measure, value, lo, hi int) bool {
	if e.on {
		e.records = append(e.records, record{
			part: e.current, kind: numberRecord, id: uint8(m), value: value, min: lo, max: hi,
		})
	}
	return e.inLimits(m, value, lo, hi)
}

func (e *evidence) inLimits(m measure, value, lo, hi int) bool {
	step := int(e.relaxed.clauses >> m & 1)
	return lo <= value+step*e.relaxed.lower && value-step*e.relaxed.raise <= hi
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

func (e *evidence) compared(m measure, pair pairKind, value int, sides *[chess.NumColors]int, lo, hi int) bool {
	if e.on {
		e.records = append(e.records, record{
			part: e.current, kind: numberRecord, id: uint8(m), pair: pair,
			value: value, min: lo, max: hi, sides: *sides,
		})
	}
	return e.inLimits(m, value, lo, hi)
}

func (e *evidence) lessOther(m measure, c chess.Color, sides *[chess.NumColors]int, lo, hi int) bool {
	return e.compared(m, whiteLessBlack+pairKind(c), sides[c]-sides[c.Other()], sides, lo, hi)
}

func (e *evidence) apart(m measure, sides *[chess.NumColors]int, lo, hi int) bool {
	return e.compared(m, eitherWay, abs(sides[chess.White]-sides[chess.Black]), sides, lo, hi)
}

func (e *evidence) holds(f fact, ok bool) bool {
	if e.on && ok {
		e.records = append(e.records, record{part: e.current, kind: factRecord, id: uint8(f)})
	}
	return ok || e.relaxed.facts&(1<<f) != 0
}

func (e *evidence) mark(r role, b chess.Bitboard) chess.Bitboard {
	if e.on && b != 0 {
		e.records = append(e.records, record{part: e.current, kind: squaresRecord, id: uint8(r), board: b})
	}
	return b
}

func (e *evidence) markPairs(r role, lower chess.Bitboard, up chess.Direction) {
	for e.on && lower != 0 {
		sq := lower.PopLSB().Bitboard()
		e.mark(r, sq|sq.Shift(up))
	}
}

func (e *evidence) attack(from chess.Square, attacked chess.Bitboard) {
	if e.on && attacked != 0 {
		e.records = append(e.records, record{part: e.current, kind: attackRecord, board: attacked, from: from})
	}
}

func (e *evidence) list(moves []chess.Move) {
	for i := 0; e.on && i < len(moves); i++ {
		e.records = append(e.records, record{part: e.current, kind: moveRecord, value: int(moves[i])})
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
	for i, p := range e.parts {
		parts[i+1].Side = sideNames[p.side]
	}
	for i := range e.records {
		e.addTo(&parts[e.records[i].part+1], &e.records[i])
	}
	if len(parts[0].Numbers)+len(parts[0].Squares)+len(parts[0].Facts)+len(parts[0].Moves) == 0 {
		parts = parts[1:]
	}
	return Proof{Tag: t, Parts: parts}
}

func (e *evidence) addTo(p *Part, r *record) {
	switch r.kind {
	case numberRecord:
		p.Numbers = append(p.Numbers, r.number())
	case squaresRecord:
		p.Squares = append(p.Squares, Squares{Role: roleNames[r.id], Squares: squaresOf(r.board)})
	case attackRecord:
		p.Squares = append(p.Squares, Squares{
			Role: attacksRole, Piece: e.pieceName(r.from), From: r.from, Squares: squaresOf(r.board),
		})
	case factRecord:
		p.Facts = append(p.Facts, factNames[r.id])
	case moveRecord:
		p.Moves = append(p.Moves, e.move(chess.Move(r.value)))
	}
}

func (r *record) number() Number {
	n := Number{What: measureNames[r.id], Value: r.value, Min: r.min, Max: r.max, Scale: measureScales[r.id]}
	if r.pair != noPair {
		n.Sides = &Sides{White: r.sides[chess.White], Black: r.sides[chess.Black], Of: pairSides[r.pair]}
	}
	return n
}

func (e *evidence) pieceName(sq chess.Square) string {
	return pieceNames[e.position.PieceOn(sq).Type()]
}

func (e *evidence) move(m chess.Move) Move {
	return Move{
		Piece: e.pieceName(m.From()), From: m.From(), To: m.To(),
		Promotion: promotionNames[indicator(m.Kind() == chess.Promotion)][m.Promotion()],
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
