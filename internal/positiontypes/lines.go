package positiontypes

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Options struct {
	Proof bool
	JSON  bool
}

type answerWriter func(w io.Writer, a *Answer, list *List) error

type List struct {
	Version, Fingerprint string
}

func ThisList() (List, error) {
	fingerprint, err := Fingerprint()
	if err != nil {
		return List{}, err
	}
	return List{Version, fingerprint}, nil
}

func AnswerLines(in io.Reader, out io.Writer, list *List, o Options) (int, error) {
	write := [2]answerWriter{writeText, writeJSON}[indicator(o.JSON)]
	if !o.JSON {
		if _, err := fmt.Fprintf(out, "position types %s %s\n", list.Version, list.Fingerprint); err != nil {
			return 0, err
		}
	}
	var tagger Tagger
	unreadable := 0
	lines := bufio.NewReader(in)
	for {
		line, readErr := lines.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return unreadable, readErr
		}
		if line == "" {
			return unreadable, nil
		}
		a := tagger.Answer(strings.TrimRight(line, "\r\n"), o.Proof)
		unreadable += indicator(a.Err != nil)
		if err := write(out, &a, list); err != nil {
			return unreadable, err
		}
	}
}
