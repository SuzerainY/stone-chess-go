package tagcorpus

import (
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	PerSide       = 50
	realSeedText  = "position-types corpus real"
	seedTextStart = "position-types corpus "
)

type Chooser struct {
	before  []string
	known   lineSet
	tags    positiontypes.Set
	real    bottom
	members [positiontypes.NumTags]bottom
	others  [positiontypes.NumTags]bottom
}

func NewChooser(realCount int, tags positiontypes.Set, before []string) *Chooser {
	c := &Chooser{before: before, known: lineSet{}, tags: tags, real: newBottom(realCount, realSeedText)}
	for _, line := range before {
		c.known[line] = true
	}
	for t := range positiontypes.NumTags {
		c.members[t] = newBottom(PerSide, seedTextStart+t.String()+" members")
		c.others[t] = newBottom(PerSide, seedTextStart+t.String()+" non-members")
	}
	return c
}

func (c *Chooser) Add(record uint64, s positiontypes.Set, p *board.Position) {
	line := func() string { return positiontypes.CorpusLine(p) }
	c.real.offer(record, line, c.known)
	for t := range positiontypes.NumTags {
		sides := [2]*bottom{&c.others[t], &c.members[t]}
		if c.tags.Has(t) {
			sides[indicator(s.Has(t))].offer(record, line, c.known)
		}
	}
}

func (c *Chooser) Lines() []string {
	lines := c.real.lines()
	for t := range positiontypes.NumTags {
		lines = append(lines, c.members[t].lines()...)
		lines = append(lines, c.others[t].lines()...)
	}
	return lines
}

func (c *Chooser) AllMembers() [positiontypes.NumTags]bool {
	var all [positiontypes.NumTags]bool
	for t := range positiontypes.NumTags {
		all[t] = c.tags.Has(t) && c.members[t].seen < PerSide
	}
	return all
}

func (c *Chooser) Seen(t positiontypes.Tag) (int, int) {
	return c.members[t].seen, c.others[t].seen
}

func (c *Chooser) Release(
	version, source string, previous []positiontypes.ReleasedTag,
) ([]string, positiontypes.Release, error) {
	corpus := slices.Concat(c.before, c.Lines())
	summary, err := positiontypes.Summarise(corpus)
	if err != nil {
		return nil, positiontypes.Release{}, err
	}
	all := c.marks(previous)
	return corpus, positiontypes.NewRelease(version, source, corpus, &summary, &all), nil
}

func (c *Chooser) marks(previous []positiontypes.ReleasedTag) [positiontypes.NumTags]bool {
	all := c.AllMembers()
	for _, t := range previous {
		all[t.Bit] = all[t.Bit] || t.AllMembers && !c.tags.Has(positiontypes.Tag(t.Bit))
	}
	return all
}
