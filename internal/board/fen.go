package board

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var (
	ErrFieldCount = errors.New("wrong number of fields")
	ErrPlacement  = errors.New("invalid piece placement")
	ErrSideToMove = errors.New("invalid side to move")
	ErrCastling   = errors.New("invalid castling rights")
	ErrEnPassant  = errors.New("invalid en passant square")
	ErrClock      = errors.New("invalid clock")
)

const (
	minFENFields   = 4
	maxFENFields   = 6
	noneField      = "-"
	clockBits      = 16
	firstFullmove  = 1
	maxEmptyDigit  = '8'
	minEmptyDigit  = '1'
	squareNameSize = 2
)

var (
	defaultClocks = []string{"0", "1"}
	pieceByLetter = newPieceByLetter()
)

func ParseFEN(s string) (Position, error) {
	p, err := parseFields(strings.Fields(s))
	if err != nil {
		return Position{}, fmt.Errorf("parse fen %q: %w", s, err)
	}
	return p, nil
}

func parseFields(fields []string) (Position, error) {
	if n := len(fields); n < minFENFields || n > maxFENFields {
		return Position{}, fmt.Errorf("%d fields: %w", n, ErrFieldCount)
	}
	fields = append(fields, defaultClocks[len(fields)-minFENFields:]...)
	p := emptyPosition()
	parsers := [maxFENFields]func(*Position, string) error{
		(*Position).parsePlacement, (*Position).parseSide, (*Position).parseCastling,
		(*Position).parseEnPassant, (*Position).parseHalfmove, (*Position).parseFullmove,
	}
	for i, parse := range parsers {
		if err := parse(&p, fields[i]); err != nil {
			return Position{}, err
		}
	}
	if err := p.checkRules(); err != nil {
		return Position{}, err
	}
	p.normalise()
	p.hash = p.computeHash()
	return p, nil
}

func (p *Position) normalise() {
	p.castling &= p.castlingAllowedByPlacement()
	if !p.epCaptureLegal(p.ep) {
		p.ep = chess.NoSquare
	}
}

func newPieceByLetter() [256]chess.Piece {
	var t [256]chess.Piece
	for i := range t {
		t[i] = chess.NoPiece
	}
	for pc := range chess.NoPiece {
		t[pc.String()[0]] = pc
	}
	return t
}

func (p *Position) parsePlacement(s string) error {
	rows := strings.Split(s, "/")
	if len(rows) != chess.NumRanks {
		return fmt.Errorf("%d ranks: %w", len(rows), ErrPlacement)
	}
	for i, row := range rows {
		r := chess.Rank(chess.NumRanks - 1 - i)
		if err := p.parseRank(r, row); err != nil {
			return fmt.Errorf("rank %d %q: %w", r+1, row, err)
		}
	}
	return nil
}

func (p *Position) parseRank(r chess.Rank, row string) error {
	f := 0
	for _, c := range []byte(row) {
		if c >= minEmptyDigit && c <= maxEmptyDigit {
			f += int(c - '0')
			continue
		}
		pc := pieceByLetter[c]
		if pc == chess.NoPiece || f >= chess.NumFiles {
			return fmt.Errorf("%q at file %d: %w", c, f+1, ErrPlacement)
		}
		p.put(pc, chess.NewSquare(chess.File(f), r))
		f++
	}
	if f != chess.NumFiles {
		return fmt.Errorf("%d files: %w", f, ErrPlacement)
	}
	return nil
}

func (p *Position) parseSide(s string) error {
	for c := range chess.Color(chess.NumColors) {
		if s == c.String() {
			p.side = c
			return nil
		}
	}
	return fmt.Errorf("%q: %w", s, ErrSideToMove)
}

func (p *Position) parseCastling(s string) error {
	if s == noneField {
		return nil
	}
	for _, c := range []byte(s) {
		right := castlingRightByLetter(c)
		if right == NoCastling || p.castling&right != 0 {
			return fmt.Errorf("%q: %w", s, ErrCastling)
		}
		p.castling |= right
	}
	return nil
}

func castlingRightByLetter(c byte) CastlingRights {
	for _, r := range castlingRightsInFENOrder {
		if r.letter == c {
			return r.right
		}
	}
	return NoCastling
}

func (p *Position) parseEnPassant(s string) error {
	if s == noneField {
		return nil
	}
	sq, ok := parseSquare(s)
	if !ok || sq.Rank() != epRank[p.side] {
		return fmt.Errorf("%q with %v to move: %w", s, p.side, ErrEnPassant)
	}
	p.ep = sq
	return nil
}

func parseSquare(s string) (chess.Square, bool) {
	if len(s) != squareNameSize || s[0] < 'a' || s[0] > 'h' || s[1] < '1' || s[1] > '8' {
		return chess.NoSquare, false
	}
	return chess.NewSquare(chess.File(s[0]-'a'), chess.Rank(s[1]-'1')), true
}

func parseClock(s string) (uint16, error) {
	n, err := strconv.ParseUint(s, 10, clockBits)
	if err != nil {
		return 0, fmt.Errorf("%q: %w: %w", s, ErrClock, err)
	}
	return uint16(n), nil
}

func (p *Position) parseHalfmove(s string) error {
	n, err := parseClock(s)
	p.halfmove = n
	return err
}

func (p *Position) parseFullmove(s string) error {
	n, err := parseClock(s)
	p.fullmove = max(n, firstFullmove)
	return err
}

var (
	emptyRuns     = [chess.NumFiles + 1]string{"", "1", "2", "3", "4", "5", "6", "7", "8"}
	castlingTexts = newCastlingTexts()
)

func (p *Position) FEN() string {
	return fmt.Sprintf("%s %v %s %v %d %d",
		p.placementFEN(), p.side, castlingTexts[p.castling], p.ep, p.halfmove, p.fullmove)
}

func (p *Position) placementFEN() string {
	var rows [chess.NumRanks]string
	for i := range rows {
		rows[i] = p.rankFEN(chess.Rank(chess.NumRanks - 1 - i))
	}
	return strings.Join(rows[:], "/")
}

func (p *Position) rankFEN(r chess.Rank) string {
	var b []byte
	empty := 0
	for f := range chess.File(chess.NumFiles) {
		pc := p.board[chess.NewSquare(f, r)]
		if pc == chess.NoPiece {
			empty++
			continue
		}
		b = append(b, emptyRuns[empty]...)
		b = append(b, pc.String()...)
		empty = 0
	}
	return string(append(b, emptyRuns[empty]...))
}

func newCastlingTexts() [castlingCombinations]string {
	var texts [castlingCombinations]string
	for rights := range CastlingRights(castlingCombinations) {
		var b []byte
		for _, c := range castlingRightsInFENOrder {
			if rights&c.right != 0 {
				b = append(b, c.letter)
			}
		}
		texts[rights] = string(b)
	}
	texts[NoCastling] = noneField
	return texts
}
