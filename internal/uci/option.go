package uci

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	nameToken  = "name"
	valueToken = "value"
	optionLine = "option name %s type spin default %d min %d max %d"
)

type spinOption struct {
	name                     string
	initial, lowest, highest int
	set                      func(*Engine, int)
}

var (
	hashOption = spinOption{
		name: "Hash", initial: search.DefaultHashMB, lowest: 1, highest: search.MaxHashMB, set: (*Engine).setHash,
	}
	overheadOption = spinOption{
		name: "Move Overhead", initial: 100, lowest: 0, highest: 5000, set: (*Engine).setOverhead,
	}
	spinOptions = [...]*spinOption{&hashOption, &overheadOption}
)

var (
	errSetOption   = errors.New("want setoption name <id> value <x>")
	errOptionName  = errors.New("unknown option")
	errOptionValue = errors.New("want an integer")
)

func (o *spinOption) line() string {
	return fmt.Sprintf(optionLine, o.name, o.initial, o.lowest, o.highest)
}

func (o *spinOption) parse(text string) (int, error) {
	value, err := strconv.Atoi(text)
	if err != nil || value < o.lowest || value > o.highest {
		return 0, fmt.Errorf("%s %q: %w from %d to %d", o.name, text, errOptionValue, o.lowest, o.highest)
	}
	return value, nil
}

func optionLines() []string {
	lines := make([]string, len(spinOptions))
	for i, o := range spinOptions {
		lines[i] = o.line()
	}
	return lines
}

func (e *Engine) setOption(args []string) {
	o, value, err := parseSetOption(args)
	if err != nil {
		e.send("info string setoption rejected: " + err.Error())
		return
	}
	o.set(e, value)
}

func parseSetOption(args []string) (*spinOption, int, error) {
	at := slices.Index(args, valueToken)
	if len(args) < 2 || args[0] != nameToken || at < 2 || at != len(args)-2 {
		return nil, 0, fmt.Errorf("%q: %w", strings.Join(args, " "), errSetOption)
	}
	name := strings.Join(args[1:at], " ")
	i := slices.IndexFunc(spinOptions[:], func(o *spinOption) bool { return strings.EqualFold(o.name, name) })
	if i < 0 {
		return nil, 0, fmt.Errorf("%q: %w", name, errOptionName)
	}
	value, err := spinOptions[i].parse(args[at+1])
	return spinOptions[i], value, err
}

func (e *Engine) setHash(mb int) {
	e.hashMB = mb
	e.searcher.ResizeHash(mb)
}

func (e *Engine) setOverhead(ms int) {
	e.overhead = time.Duration(ms) * time.Millisecond
}
