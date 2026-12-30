package positiontypes

import (
	"io"
	"strconv"
	"strings"
)

const (
	corpusAnswersFiller  = "# Each FEN's castling, en passant and clock fields are filler: no type reads them.\n"
	corpusAnswersLicense = "# CC0 1.0: no rights reserved. https://creativecommons.org/publicdomain/zero/1.0/\n"
	corpusAnswersColumns = "fen\ttypes\n"
)

func WriteCorpusAnswers(w io.Writer, list *List) error {
	corpus, err := EmbeddedCorpus()
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# position types " + list.Version + " " + list.Fingerprint + "\n")
	b.WriteString("# The types of the " + strconv.Itoa(len(corpus)) + " positions of the list's corpus.\n")
	b.WriteString(corpusAnswersFiller + corpusAnswersLicense + corpusAnswersColumns)
	var tagger Tagger
	for _, line := range corpus {
		p, err := corpusPosition(line)
		if err != nil {
			return err
		}
		types := tagger.Of(&p)
		b.WriteString(line + clearedFields + "\t" + types.String() + "\n")
	}
	_, err = io.WriteString(w, b.String())
	return err
}
