package imbalance

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	BaselineEvaluation = "18bc51bf4003708818dd63e19cdcd42dd532349416b470bc4643009c77533e03"
	unlabelledCells    = 3
	labelledCells      = 5
	wdlTotal           = 1000
	wdlCounts          = 3
	countBits          = 16
	scoreBits          = 32
	cellSeparator      = "\t"
	evaluationPrefix   = "evaluation "
)

var (
	ErrCells      = fmt.Errorf("want %d cells a line unlabelled, %d labelled", unlabelledCells, labelledCells)
	ErrClass      = errors.New("no such imbalance")
	ErrSource     = errors.New("empty source or one with white space")
	ErrFEN        = errors.New("not the FEN board.Position writes")
	ErrNotInIt    = errors.New("the position is not in its imbalance")
	ErrWDL        = fmt.Errorf("want three counts that sum to %d", wdlTotal)
	ErrScore      = errors.New("not a centipawn score")
	ErrEvaluation = errors.New("empty evaluation or one with white space")
	classesByName = classNames()
	cellsByLabel  = [2]int{unlabelledCells, labelledCells}
)

type Position struct {
	Class    netdata.Imbalance
	Source   string
	FEN      string
	WDL      uciclient.WDL
	Baseline int
}

type File struct {
	Evaluation string
	Positions  []Position
}

func classNames() map[string]netdata.Imbalance {
	names := map[string]netdata.Imbalance{}
	for i := range netdata.NumImbalances {
		names[i.String()] = i
	}
	return names
}

func (f *File) Labelled() bool {
	return f.Evaluation != ""
}

func (f *File) Format() string {
	var b []byte
	if f.Labelled() {
		b = append(append([]byte(evaluationPrefix), f.Evaluation...), '\n')
	}
	for i := range f.Positions {
		b = f.Positions[i].append(b, f.Labelled())
	}
	return string(b)
}

func (p *Position) append(b []byte, labelled bool) []byte {
	b = append(b, p.Class.String()...)
	b = append(append(append(b, cellSeparator...), p.Source...), cellSeparator...)
	b = append(b, p.FEN...)
	if labelled {
		b = fmt.Appendf(b, "%s%d %d %d%s%d", cellSeparator, p.WDL.Win, p.WDL.Draw, p.WDL.Loss, cellSeparator,
			p.Baseline)
	}
	return append(b, '\n')
}

func Parse(text string) (File, error) {
	var f File
	header, rest, ended := strings.Cut(text, "\n")
	if evaluation, labelled := strings.CutPrefix(header, evaluationPrefix); labelled && ended {
		if err := checkWord(evaluation, ErrEvaluation); err != nil {
			return File{}, fmt.Errorf("line 1: %w", err)
		}
		f.Evaluation, text = evaluation, rest
	}
	number := indicator(f.Labelled())
	cells := cellsByLabel[indicator(f.Labelled())]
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
	class, known := classesByName[fields[0]]
	if !known {
		return Position{}, fmt.Errorf("%w: %q", ErrClass, fields[0])
	}
	if err := checkSource(fields[1]); err != nil {
		return Position{}, err
	}
	if err := checkFEN(fields[2], class); err != nil {
		return Position{}, err
	}
	p := Position{Class: class, Source: fields[1], FEN: fields[2]}
	if cells == unlabelledCells {
		return p, nil
	}
	var err error
	if p.WDL, err = parseWDL(fields[3]); err != nil {
		return Position{}, err
	}
	if p.Baseline, err = parseScore(fields[4]); err != nil {
		return Position{}, err
	}
	return p, nil
}

func checkSource(source string) error {
	return checkWord(source, ErrSource)
}

func checkWord(word string, refusal error) error {
	if word == "" || strings.ContainsAny(word, " \t\r\n") {
		return fmt.Errorf("%w: %q", refusal, word)
	}
	return nil
}

func checkFEN(fen string, class netdata.Imbalance) error {
	b, err := board.ParseFEN(fen)
	if err != nil {
		return fmt.Errorf("%q: %w", fen, err)
	}
	if b.FEN() != fen {
		return fmt.Errorf("%w: %q", ErrFEN, fen)
	}
	if netdata.ImbalanceOf(&b) != class {
		return fmt.Errorf("%w: %q is not %v", ErrNotInIt, fen, class)
	}
	return nil
}

func parseWDL(cell string) (uciclient.WDL, error) {
	fields := strings.Split(cell, " ")
	if len(fields) != wdlCounts {
		return uciclient.WDL{}, fmt.Errorf("%w: %q", ErrWDL, cell)
	}
	var counts [wdlCounts]int
	for i, f := range fields {
		n, err := strconv.ParseUint(f, 10, countBits)
		if err != nil || strconv.Itoa(int(n)) != f {
			return uciclient.WDL{}, fmt.Errorf("%w: %q", ErrWDL, cell)
		}
		counts[i] = int(n)
	}
	wdl := uciclient.WDL{Win: counts[0], Draw: counts[1], Loss: counts[2]}
	if !validWDL(wdl) {
		return uciclient.WDL{}, fmt.Errorf("%w: %q", ErrWDL, cell)
	}
	return wdl, nil
}

func parseScore(cell string) (int, error) {
	n, err := strconv.ParseInt(cell, 10, scoreBits)
	if err != nil || strconv.Itoa(int(n)) != cell {
		return 0, fmt.Errorf("%w: %q", ErrScore, cell)
	}
	return int(n), nil
}

func validWDL(w uciclient.WDL) bool {
	return w.Win >= 0 && w.Draw >= 0 && w.Loss >= 0 && w.Win+w.Draw+w.Loss == wdlTotal
}
