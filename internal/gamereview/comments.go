package gamereview

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	clockCommand   = "clk"
	evalCommand    = "eval"
	commandOpen    = "[%"
	commandClose   = "]"
	mateMark       = "#"
	centipawns     = 100
	scoreClamp     = 1000
	clockFields    = 3
	secondsPerUnit = 60
	depthBits      = 16
	mateBits       = 16
)

var (
	errNoClock = errors.New("no [%clk] command")
	errClock   = errors.New("clock is not h:mm:ss")
	errEval    = errors.New("eval is not pawns,depth or #mate,depth")
)

type score struct {
	cp     int
	mate   int
	isMate bool
}

type stoneEval struct {
	score score
	depth int
}

func command(comments []string, name string) (string, bool) {
	prefix := commandOpen + name + " "
	for _, c := range comments {
		_, rest, found := strings.Cut(c, prefix)
		if !found {
			continue
		}
		if value, _, closed := strings.Cut(rest, commandClose); closed {
			return strings.TrimSpace(value), true
		}
	}
	return "", false
}

func clockAfter(comments []string) (time.Duration, error) {
	text, ok := command(comments, clockCommand)
	if !ok {
		return 0, errNoClock
	}
	return parseClock(text)
}

func parseClock(text string) (time.Duration, error) {
	parts := strings.Split(text, ":")
	if len(parts) != clockFields {
		return 0, fmt.Errorf("%w: %q", errClock, text)
	}
	hours, hoursErr := strconv.ParseUint(parts[0], 10, 16)
	minutes, minutesErr := strconv.ParseUint(parts[1], 10, 8)
	seconds, secondsErr := strconv.ParseFloat(parts[2], 64)
	if hoursErr != nil || minutesErr != nil || secondsErr != nil || seconds < 0 || math.IsInf(seconds, 0) {
		return 0, fmt.Errorf("%w: %q", errClock, text)
	}
	whole := time.Duration(hours*secondsPerUnit+minutes) * secondsPerUnit * time.Second
	return whole + time.Duration(math.Round(seconds*float64(time.Second/time.Millisecond)))*time.Millisecond, nil
}

func parseEval(text string) (stoneEval, error) {
	value, depthText, ok := strings.Cut(text, ",")
	depth, depthErr := strconv.ParseUint(depthText, 10, depthBits)
	s, scoreErr := parseScore(value)
	if !ok || depthErr != nil || scoreErr != nil {
		return stoneEval{}, fmt.Errorf("%w: %q", errEval, text)
	}
	return stoneEval{score: s, depth: int(depth)}, nil
}

func parseScore(value string) (score, error) {
	if mate, ok := strings.CutPrefix(value, mateMark); ok {
		n, err := strconv.ParseInt(mate, 10, mateBits)
		return mateScore(int(n)), err
	}
	pawns, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(pawns) || math.IsInf(pawns, 0) {
		return score{}, errEval
	}
	return centipawnScore(int(math.Round(max(min(pawns*centipawns, scoreClamp), -scoreClamp)))), nil
}

func centipawnScore(cp int) score {
	return score{cp: max(min(cp, scoreClamp), -scoreClamp)}
}

func mateScore(n int) score {
	return score{cp: scoreClamp * sign(n), mate: n, isMate: true}
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}

func (s score) negated() score {
	return score{cp: -s.cp, mate: -s.mate, isMate: s.isMate}
}
