package positiontypes

import "strings"

type (
	Tag    uint8
	Set    uint64
	family uint8
	kind   uint8
)

const (
	PhasePawnEnding Tag = iota
	PhaseEndgame
	PhaseLateMiddlegame
	PhaseMiddlegame
	Men2To5
	Men6To7
	Men8Plus
	MaterialLevel
	MaterialEdge2
	MaterialEdge3Plus
	QueensOff
	EdgeFewPawns
	ExtraPieceEnding
	BishopPairEdge
	OppositeBishops
	QueenVsTwoRooks
	RookVsBishopAndKnight
	Exchange
	QueenVsThreeMinors
	PieceForPawns
	LockedCenter
	OpenCenter
	IsolatedQueenPawn
	BackwardPawn
	DoubledIsolated
	SpaceEdge
	SymmetricPawnFiles
	OppositeMajorities
	AdvancedPasser
	PawnOnSeventh
	KingsUncastled
	KingsOppositeWings
	ThinShield
	KingInCenter
	Outpost
	RookEnding
	MinorEnding
	QueenEnding
	RookAndMinorEnding
	FewMoves
	SafeChecks
	NumTags
)

const (
	phaseFamily family = iota
	menFamily
	materialFamily
	queensFamily
	imbalanceFamily
	endingFamily
	ownFamily
	numFamilies
)

const (
	exhaustive kind = iota
	exclusive
	open
)

var (
	familyKinds = [numFamilies]kind{
		phaseFamily: exhaustive, menFamily: exhaustive, materialFamily: exhaustive, queensFamily: open,
		imbalanceFamily: exclusive, endingFamily: exclusive, ownFamily: open,
	}
	contextFamilies = [numFamilies]bool{phaseFamily: true, menFamily: true, materialFamily: true, queensFamily: true}
	familyNames     = [numFamilies]string{
		phaseFamily: "phase", menFamily: "men", materialFamily: "material", queensFamily: "queens",
		imbalanceFamily: "imbalance", endingFamily: "ending", ownFamily: "none",
	}
	familyMasks = newFamilyMasks()
	contextMask = newContextMask()
)

func (t Tag) String() string {
	return definitions[t].name
}

func (s Set) Has(t Tag) bool {
	return s>>t&1 == 1
}

func (s Set) Specific() Set {
	return s &^ contextMask
}

func (s Set) String() string {
	names := make([]string, 0, NumTags)
	for t := range NumTags {
		if s.Has(t) {
			names = append(names, t.String())
		}
	}
	return strings.Join(names, " ")
}

func newFamilyMasks() [numFamilies]Set {
	var masks [numFamilies]Set
	for t := range definitions {
		masks[definitions[t].family] |= 1 << t
	}
	return masks
}

func newContextMask() Set {
	var mask Set
	for f, context := range contextFamilies {
		mask |= familyMasks[f] * Set(indicator(context))
	}
	return mask
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}

func Excludes(a, b Tag) bool {
	family := definitions[a].family
	return a != b && family == definitions[b].family && familyKinds[family] != open
}

func TagNamed(name string) (Tag, bool) {
	for t := range NumTags {
		if definitions[t].name == name {
			return t, true
		}
	}
	return NumTags, false
}
