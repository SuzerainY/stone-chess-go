package uci

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	overheadName       = "Move Overhead"
	defaultOverheadMs  = 100
	maxOverheadMs      = 5000
	defaultOverhead    = defaultOverheadMs * time.Millisecond
	nameToken          = "name"
	valueToken         = "value"
	overheadOptionLine = "option name " + overheadName + " type spin default %d min 0 max %d"
)

var (
	overheadOption = fmt.Sprintf(overheadOptionLine, defaultOverheadMs, maxOverheadMs)
	errSetOption   = errors.New("want setoption name <id> value <x>")
	errOptionName  = errors.New("unknown option")
	errOverhead    = fmt.Errorf("want an integer from 0 to %d", maxOverheadMs)
)

func (e *Engine) setOption(args []string) {
	overhead, err := parseOverhead(args)
	if err != nil {
		e.send("info string setoption rejected: " + err.Error())
		return
	}
	e.overhead = overhead
}

func parseOverhead(args []string) (time.Duration, error) {
	at := slices.Index(args, valueToken)
	if len(args) < 2 || args[0] != nameToken || at < 2 || at != len(args)-2 {
		return 0, fmt.Errorf("%q: %w", strings.Join(args, " "), errSetOption)
	}
	if name := strings.Join(args[1:at], " "); !strings.EqualFold(name, overheadName) {
		return 0, fmt.Errorf("%q: %w", name, errOptionName)
	}
	ms, err := strconv.ParseInt(args[at+1], 10, 64)
	if err != nil || ms < 0 || ms > maxOverheadMs {
		return 0, fmt.Errorf("%s %q: %w", overheadName, args[at+1], errOverhead)
	}
	return time.Duration(ms) * time.Millisecond, nil
}
