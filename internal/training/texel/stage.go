package texel

import (
	"errors"
	"fmt"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

type Term uint8

const (
	NoTerm Term = iota
	Danger
	PawnStructure
	RookFiles
	numTerms
)

type stage uint8

const (
	whole stage = iota
	base
	added
	numStages
)

type Scope struct {
	term  Term
	stage stage
}

var (
	ErrUnknownTerm = errors.New("not a term the fit can add")
	termNames      = [numTerms]string{
		NoTerm: "", Danger: "danger", PawnStructure: "pawn-structure", RookFiles: "rook-files",
	}
	stageNames = [numStages]string{whole: "every weight", base: "the base, without %s", added: "%s alone"}
	termOf     = newTermOf()
	movesIn    = [numStages]map[bool]bool{
		whole: {false: true, true: true},
		base:  {false: true, true: false},
		added: {false: false, true: true},
	}
	checkedIn = [numStages]map[bool]bool{
		whole: {false: true, true: true},
		base:  {false: true, true: false},
		added: {false: true, true: true},
	}
)

func newTermOf() [eval.NumTuned]Term {
	var t [eval.NumTuned]Term
	for units := range eval.DangerEntries() {
		t[eval.DangerWeight(units)] = Danger
	}
	for d := range eval.NumPawnDefects {
		mg, eg := eval.PawnDefectWeights(d)
		t[mg], t[eg] = PawnStructure, PawnStructure
	}
	for f := range eval.NumRookFiles {
		mg, eg := eval.RookFileWeights(f)
		t[mg], t[eg] = RookFiles, RookFiles
	}
	return t
}

func ParseTerm(name string) (Term, error) {
	for t := Danger; t < numTerms; t++ {
		if termNames[t] == name {
			return t, nil
		}
	}
	return NoTerm, fmt.Errorf("term %q: %w", name, ErrUnknownTerm)
}

func Whole() Scope {
	return Scope{term: NoTerm, stage: whole}
}

func WithoutTerm(t Term) Scope {
	return Scope{term: t, stage: base}
}

func TermAlone(t Term) Scope {
	return Scope{term: t, stage: added}
}

func (s Scope) String() string {
	if s.stage == whole {
		return stageNames[whole]
	}
	return fmt.Sprintf(stageNames[s.stage], termNames[s.term])
}

func (s Scope) moving() Params {
	var m Params
	for k := range m {
		if movesIn[s.stage][termOf[k] == s.term] {
			m[k] = free[k]
		}
	}
	return m
}

func (s Scope) checks(c *check) bool {
	return checkedIn[s.stage][c.term == s.term]
}

func WithTerm(base, from *eval.Weights, t Term) eval.Weights {
	w := *base
	for k := range termOf {
		if termOf[k] == t {
			w[k] = from[k]
		}
	}
	return w
}
