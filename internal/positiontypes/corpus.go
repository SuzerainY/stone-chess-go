package positiontypes

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	corpusFields  = 2
	clearedFields = " - - 0 1"
)

//go:embed corpus.txt.gz
var corpusFile []byte

var ErrCorpusLine = errors.New("a corpus line is a FEN's placement and side to move, of a position not in check")

func EmbeddedCorpus() ([]string, error) {
	return ReadCorpus(bytes.NewReader(corpusFile))
}

func ReadCorpus(r io.Reader) ([]string, error) {
	unpacked, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("read the corpus: %w", err)
	}
	var lines []string
	scanner := bufio.NewScanner(unpacked)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := errors.Join(scanner.Err(), unpacked.Close()); err != nil {
		return nil, fmt.Errorf("read the corpus: %w", err)
	}
	return lines, nil
}

func WriteCorpus(w io.Writer, lines []string) error {
	packed := gzip.NewWriter(w)
	for _, line := range lines {
		if _, err := io.WriteString(packed, line+"\n"); err != nil {
			return errors.Join(err, packed.Close())
		}
	}
	return packed.Close()
}

func CorpusLine(p *board.Position) string {
	fields := strings.Fields(p.FEN())
	return strings.Join(fields[:corpusFields], " ")
}

func corpusPosition(line string) (board.Position, error) {
	p, err := board.ParseFEN(line + clearedFields)
	if err != nil || p.InCheck() || CorpusLine(&p) != line {
		return board.Position{}, fmt.Errorf("%w: %q", errors.Join(ErrCorpusLine, err), line)
	}
	return p, nil
}
