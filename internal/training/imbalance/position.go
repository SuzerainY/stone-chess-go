package imbalance

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

const (
	unlabelledCells = 3
	labelledCells   = 4
	wdlTotal        = 1000
	wdlCounts       = 3
	countBits       = 16
	cellSeparator   = "\t"
)

var (
	ErrCells      = fmt.Errorf("want %d or %d tab-separated cells", unlabelledCells, labelledCells)
	ErrClass      = errors.New("no such imbalance")
	ErrSource     = errors.New("empty source or one with white space")
	ErrFEN        = errors.New("not the FEN board.Position writes")
	ErrNotInIt    = errors.New("the position is not in its imbalance")
	ErrWDL        = fmt.Errorf("want three counts that sum to %d", wdlTotal)
	classesByName = classNames()
)

type Position struct {
	Class    netdata.Imbalance
	Source   string
	FEN      string
	WDL      uciclient.WDL
	Labelled bool
}

func classNames() map[string]netdata.Imbalance {
	names := map[string]netdata.Imbalance{}
	for i := range netdata.NumImbalances {
		names[i.String()] = i
	}
	return names
}

func (p *Position) Append(b []byte) []byte {
	b = append(b, p.Class.String()...)
	b = append(append(append(b, cellSeparator...), p.Source...), cellSeparator...)
	b = append(b, p.FEN...)
	if p.Labelled {
		b = fmt.Appendf(b, "%s%d %d %d", cellSeparator, p.WDL.Win, p.WDL.Draw, p.WDL.Loss)
	}
	return append(b, '\n')
}

func Format(positions []Position) string {
	var b []byte
	for i := range positions {
		b = positions[i].Append(b)
	}
	return string(b)
}

func Parse(text string) ([]Position, error) {
	var positions []Position
	number := 0
	for line := range strings.Lines(text) {
		number++
		p, err := parseLine(strings.TrimSuffix(line, "\n"))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", number, err)
		}
		positions = append(positions, p)
	}
	return positions, nil
}

func parseLine(line string) (Position, error) {
	cells := strings.Split(line, cellSeparator)
	if len(cells) != unlabelledCells && len(cells) != labelledCells {
		return Position{}, ErrCells
	}
	class, known := classesByName[cells[0]]
	if !known {
		return Position{}, fmt.Errorf("%w: %q", ErrClass, cells[0])
	}
	if err := checkSource(cells[1]); err != nil {
		return Position{}, err
	}
	if err := checkFEN(cells[2], class); err != nil {
		return Position{}, err
	}
	p := Position{Class: class, Source: cells[1], FEN: cells[2], Labelled: len(cells) == labelledCells}
	if !p.Labelled {
		return p, nil
	}
	wdl, err := parseWDL(cells[3])
	p.WDL = wdl
	return p, err
}

func checkSource(source string) error {
	if source == "" || strings.ContainsAny(source, " \t\r\n") {
		return fmt.Errorf("%w: %q", ErrSource, source)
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

func validWDL(w uciclient.WDL) bool {
	return w.Win >= 0 && w.Draw >= 0 && w.Loss >= 0 && w.Win+w.Draw+w.Loss == wdlTotal
}
