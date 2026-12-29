package drawnendings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/imbalance"
)

const (
	unlabelledCells  = 3
	labelledCells    = 5
	gameBits         = 64
	scoreBits        = 32
	cellSeparator    = "\t"
	evaluationPrefix = "evaluation "
)

var (
	ErrCells       = fmt.Errorf("want %d cells a line unlabelled, %d labelled", unlabelledCells, labelledCells)
	ErrSignature   = errors.New("the position does not have its line's material")
	ErrGame        = errors.New("not a game number")
	ErrFEN         = errors.New("not the FEN board.Position writes")
	ErrNotEnding   = fmt.Errorf("not an ending the tablebase holds: more than %d men or a castling right", MaxMen)
	ErrCategory    = errors.New("no such tablebase category")
	ErrScore       = errors.New("not a centipawn score")
	ErrEvaluation  = errors.New("not the baseline evaluation, v1.0.0's")
	cellsByLabel   = [2]int{unlabelledCells, labelledCells}
	baselineHeader = evaluationPrefix + imbalance.BaselineEvaluation
)

type Position struct {
	Signature Signature
	Game      uint64
	FEN       string
	Category  Category
	Baseline  int
}

type File struct {
	Labelled  bool
	Positions []Position
}

func Ending(p *board.Position) bool {
	return SignatureOf(p).Men() <= MaxMen && p.Castling() == board.NoCastling
}

func (f *File) Format() string {
	var b []byte
	if f.Labelled {
		b = append(append(b, baselineHeader...), '\n')
	}
	for i := range f.Positions {
		b = f.Positions[i].append(b, f.Labelled)
	}
	return string(b)
}

func (p *Position) append(b []byte, labelled bool) []byte {
	b = append(b, p.Signature.String()...)
	b = fmt.Appendf(b, "%s%d%s%s", cellSeparator, p.Game, cellSeparator, p.FEN)
	if labelled {
		b = fmt.Appendf(b, "%s%v%s%d", cellSeparator, p.Category, cellSeparator, p.Baseline)
	}
	return append(b, '\n')
}

func Parse(text string) (File, error) {
	var f File
	header, rest, ended := strings.Cut(text, "\n")
	if evaluation, labelled := strings.CutPrefix(header, evaluationPrefix); labelled && ended {
		if evaluation != imbalance.BaselineEvaluation {
			return File{}, fmt.Errorf("line 1: %w: %q", ErrEvaluation, evaluation)
		}
		f.Labelled, text = true, rest
	}
	number := indicator(f.Labelled)
	cells := cellsByLabel[indicator(f.Labelled)]
	for line := range strings.Lines(text) {
		number++
		p, err := parseLine(strings.TrimSuffix(line, "\n"), cells)
		if err != nil {
			return File{}, fmt.Errorf("line %d: %w", number, err)
		}
		f.Positions = append(f.Positions, p)
	}
	return f, nil
}

func parseLine(line string, cells int) (Position, error) {
	fields := strings.Split(line, cellSeparator)
	if len(fields) != cells {
		return Position{}, ErrCells
	}
	game, err := strconv.ParseUint(fields[1], 10, gameBits)
	if err != nil || strconv.FormatUint(game, 10) != fields[1] {
		return Position{}, fmt.Errorf("%w: %q", ErrGame, fields[1])
	}
	signature, err := parseEnding(fields[2], fields[0])
	if err != nil {
		return Position{}, err
	}
	p := Position{Signature: signature, Game: game, FEN: fields[2]}
	if cells == unlabelledCells {
		return p, nil
	}
	category, known := categoriesByText[fields[3]]
	if !known {
		return Position{}, fmt.Errorf("%w: %q", ErrCategory, fields[3])
	}
	baseline, err := strconv.ParseInt(fields[4], 10, scoreBits)
	if err != nil || strconv.Itoa(int(baseline)) != fields[4] {
		return Position{}, fmt.Errorf("%w: %q", ErrScore, fields[4])
	}
	p.Category, p.Baseline = category, int(baseline)
	return p, nil
}

func parseEnding(fen, signature string) (Signature, error) {
	b, err := board.ParseFEN(fen)
	if err != nil {
		return Signature{}, fmt.Errorf("%q: %w", fen, err)
	}
	if b.FEN() != fen {
		return Signature{}, fmt.Errorf("%w: %q", ErrFEN, fen)
	}
	if !Ending(&b) {
		return Signature{}, fmt.Errorf("%w: %q", ErrNotEnding, fen)
	}
	s := SignatureOf(&b)
	if s.String() != signature {
		return Signature{}, fmt.Errorf("%w: %q is %v, not %q", ErrSignature, fen, s, signature)
	}
	return s, nil
}
