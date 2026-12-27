package drawnendings

const (
	TypeCap          = 60
	EqualPawnlessCap = 20
)

var (
	SectionCaps     = [NumSections]int{UpToFiveMen: 500, SixOrSevenMen: 300}
	SectionMinimums = [NumSections]int{UpToFiveMen: 200, SixOrSevenMen: 100}
	typeCaps        = [2]int{TypeCap, EqualPawnlessCap}
)

type selection struct {
	perType map[Signature]int
	kept    [NumSections]int
}

func newSelection() *selection {
	return &selection{perType: map[Signature]int{}}
}

func TypeCapOf(s Signature) int {
	return typeCaps[indicator(s.EqualPawnless())]
}

func (sel *selection) open(s Signature) bool {
	return sel.kept[s.Section()] < SectionCaps[s.Section()] && sel.perType[s] < TypeCapOf(s)
}

func (sel *selection) take(p *Position) bool {
	if p.Category != Draw || !sel.open(p.Signature) {
		return false
	}
	sel.perType[p.Signature]++
	sel.kept[p.Signature.Section()]++
	return true
}

func (sel *selection) full() bool {
	for section, kept := range sel.kept {
		if kept < SectionCaps[section] {
			return false
		}
	}
	return true
}

func (sel *selection) short() []Section {
	var short []Section
	for section, kept := range sel.kept {
		if kept < SectionMinimums[section] {
			short = append(short, Section(section))
		}
	}
	return short
}
