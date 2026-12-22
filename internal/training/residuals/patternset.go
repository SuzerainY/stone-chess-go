package residuals

import (
	"errors"
	"fmt"
	"iter"
	"strings"
)

type PatternSet uint32

const patternSeparator = ","

var (
	errNoPatterns       = errors.New("want at least one pattern")
	errUnknownPattern   = errors.New("unknown pattern")
	errRepeatedPattern  = errors.New("pattern named twice")
	errPatternSetFormat = fmt.Errorf("want a list such as %q", Isolated.String()+patternSeparator+Doubled.String())
)

func (s PatternSet) Has(p Pattern) bool {
	return s&(1<<p) != 0
}

func (s PatternSet) with(p Pattern) PatternSet {
	return s | 1<<p
}

func (s PatternSet) All() iter.Seq[Pattern] {
	return func(yield func(Pattern) bool) {
		for p := range NumPatterns {
			if s.Has(p) && !yield(p) {
				return
			}
		}
	}
}

func (s PatternSet) String() string {
	var names []string
	for p := range s.All() {
		names = append(names, p.String())
	}
	return strings.Join(names, patternSeparator)
}

func ParsePatternSet(list string) (PatternSet, error) {
	if list == "" {
		return 0, errNoPatterns
	}
	var s PatternSet
	for name := range strings.SplitSeq(list, patternSeparator) {
		p, ok := ParsePattern(name)
		if !ok {
			return 0, fmt.Errorf("%q: %w: %w", name, errUnknownPattern, errPatternSetFormat)
		}
		if s.Has(p) {
			return 0, fmt.Errorf("%q: %w", name, errRepeatedPattern)
		}
		s = s.with(p)
	}
	return s, nil
}
