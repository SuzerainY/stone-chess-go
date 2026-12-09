package uciclient

import (
	"context"
	"slices"
	"strings"
)

var (
	idNamePrefix     = []string{"id", "name"}
	optionNamePrefix = []string{"option", "name"}
)

const optionTypeWord = "type"

func (e *Engine) handshake(ctx context.Context) error {
	if err := e.send("uci"); err != nil {
		return err
	}
	for {
		line, err := e.next(ctx)
		if err != nil {
			return err
		}
		if e.identify(strings.Fields(line)) {
			return nil
		}
	}
}

func (e *Engine) identify(fields []string) bool {
	switch {
	case slices.Equal(fields, []string{"uciok"}):
		return true
	case hasPrefix(fields, idNamePrefix):
		e.name = strings.Join(fields[len(idNamePrefix):], " ")
	case hasPrefix(fields, optionNamePrefix):
		e.options[optionKey(optionName(fields[len(optionNamePrefix):]))] = true
	}
	return false
}

func hasPrefix(fields, prefix []string) bool {
	return len(fields) > len(prefix) && slices.Equal(fields[:len(prefix)], prefix)
}

func optionName(rest []string) string {
	end := slices.Index(rest, optionTypeWord)
	if end < 0 {
		end = len(rest)
	}
	return strings.Join(rest[:end], " ")
}

func optionKey(name string) string {
	return strings.ToLower(name)
}
