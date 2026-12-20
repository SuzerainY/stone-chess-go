package positions

import (
	"errors"
	"fmt"
	"strings"
)

const (
	startsHeadFormat = "games-header-sha256 %s\nscore the run's recorded %d-node search\ndraw-seed %d\nper-pool %d\n"
	startsHeadLines  = 4
)

var errStartsHead = errors.New("not a starts head as FormatStarts writes it")

type StartsHead struct {
	Games   string
	Nodes   uint64
	Seed    uint64
	PerPool int
}

func (h *StartsHead) format() string {
	return fmt.Sprintf(startsHeadFormat, h.Games, h.Nodes, h.Seed, h.PerPool)
}

func FormatStarts(h *StartsHead, starts []Start) string {
	var b strings.Builder
	b.WriteString(h.format())
	for i := range starts {
		b.WriteString(starts[i].Line())
	}
	return b.String()
}

func ParseStarts(text string) (StartsHead, []Start, error) {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) < startsHeadLines+2 || lines[len(lines)-1] != "" {
		return StartsHead{}, nil, errStartsHead
	}
	head := strings.Join(lines[:startsHeadLines], "")
	var h StartsHead
	if _, err := fmt.Sscanf(head, startsHeadFormat, &h.Games, &h.Nodes, &h.Seed, &h.PerPool); err != nil {
		return StartsHead{}, nil, fmt.Errorf("%w: %w", errStartsHead, err)
	}
	if h.format() != head {
		return StartsHead{}, nil, errStartsHead
	}
	body := lines[startsHeadLines : len(lines)-1]
	starts := make([]Start, len(body))
	for i, line := range body {
		s, err := ParseStart(line)
		if err != nil {
			return StartsHead{}, nil, fmt.Errorf("start %d: %w", i, err)
		}
		starts[i] = s
	}
	return h, starts, nil
}
