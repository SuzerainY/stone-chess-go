package startkinds

import (
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

const (
	frenchAdvance   = "r1b1kbnr/pp3ppp/1qn1p3/2ppP3/3P4/2P2N2/PP3PPP/RNBQKB1R w KQkq - 2 6"
	exchangeFrench  = "rnbqkbnr/ppp2ppp/8/3p4/3P4/8/PPP2PPP/RNBQKBNR w KQkq - 0 4"
	bothWaysFEN     = "1k1q4/p7/8/2N5/8/5Q2/5PPP/6K1 w - - 0 1"
	lockedAttackFEN = "2kr1bnr/ppq2ppp/2n1p3/2ppP3/3P4/2P2N2/PPQ2PPP/RNB2RK1 w - - 0 1"
)

func positionOf(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestOppositeWingsNeedEachKingOnItsOwnTwoRanksOnOppositeWings(t *testing.T) {
	cases := []struct {
		fen  string
		want bool
	}{
		{"2kr3r/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", true},
		{"5rk1/ppp2ppp/8/8/8/8/PPP2PPP/1KR5 w - - 0 1", true},
		{"2r5/1pp2ppp/1k6/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"5rk1/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"3k3r/ppp2ppp/8/8/8/8/PPP2PPP/5RK1 w - - 0 1", false},
		{"2kr3r/ppp2ppp/8/8/8/6K1/PPP2PPP/5R2 w - - 0 1", false},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := OppositeWings(&p); got != c.want {
			t.Errorf("%s: opposite wings %v, want %v", c.fen, got, c.want)
		}
	}
}

func TestAThinShieldNeedsAWingKingAtMostOneShieldPawnAndTheTermsTwoAttackers(t *testing.T) {
	cases := []struct {
		name, fen string
		want      bool
	}{
		{"one shield pawn, queen and knight", "3q2k1/ppp4p/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1", true},
		{"two shield pawns", "3q2k1/ppp3pp/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"a shield pawn on the third rank", "3q2k1/ppp4p/6p1/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"one attacker", "3q2k1/ppp4p/8/8/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"two attackers but no queen", "3q2k1/ppp4p/8/6N1/8/3B4/5PPP/6K1 w - - 0 1", false},
		{"king in the centre", "3qk3/ppp4p/8/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
		{"king off its first two ranks", "3q4/ppp4p/7k/6N1/8/3Q4/5PPP/6K1 w - - 0 1", false},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := ThinShield(&p); got != c.want {
			t.Errorf("%s: thin shield %v, want %v", c.name, got, c.want)
		}
	}
}

func TestALockedCentreNeedsTwoRamsOnAdjacentCentralFilesAndAtMostOneOpenFile(t *testing.T) {
	cases := []struct {
		name, fen string
		want      bool
	}{
		{"the French Advance", frenchAdvance, true},
		{"the Exchange French", exchangeFrench, false},
		{"rams on c and e only", "4k3/pp3ppp/2p1p3/2P1P3/8/8/PP3PPP/4K3 w - - 0 1", false},
		{"rams on a and b only", "4k3/2pppppp/pp6/PP6/8/8/2PPPPPP/4K3 w - - 0 1", false},
		{"rams on e and f", "4k3/pppp2pp/4p3/4Pp2/5P2/8/PPPP2PP/4K3 w - - 0 1", true},
		{"rams on c and d with two open files", "4k3/pp4pp/8/2pp4/2PP4/8/PP4PP/4K3 w - - 0 1", false},
		{"rams on c and d with one open file", "4k3/pp3ppp/8/2pp4/2PP4/8/PP3PPP/4K3 w - - 0 1", true},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := LockedCentre(&p); got != c.want {
			t.Errorf("%s: locked %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAttackingTakesPriorityAndNeedsBothQueens(t *testing.T) {
	cases := []struct {
		name, fen string
		want      Kind
	}{
		{"opposite wings with both queens", "2kr3r/pppq1ppp/8/8/8/8/PPPQ1PPP/5RK1 w - - 0 1", Attacking},
		{"opposite wings without a queen", "2kr3r/ppp2ppp/8/8/8/8/PPPQ1PPP/5RK1 w - - 0 1", Ordinary},
		{"a thin shield and opposite wings", bothWaysFEN, Attacking},
		{"a locked centre", frenchAdvance, Locked},
		{"a locked centre with kings on opposite wings", lockedAttackFEN, Attacking},
		{"the standard position", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", Ordinary},
	}
	for _, c := range cases {
		p := positionOf(t, c.fen)
		if got := KindOf(&p); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEveryKindHasItsOwnName(t *testing.T) {
	names := map[string]bool{}
	for k := range NumKinds {
		names[k.String()] = true
	}
	if len(names) != int(NumKinds) {
		t.Fatalf("%d names for %d kinds", len(names), NumKinds)
	}
}

const (
	pinnedWalkSeed    = 1
	pinnedWalkLength  = 50_000
	pinnedWalkRestart = 400
	typesWalkLength   = 100_000
	clearedFENFields  = " - - 0 1"
)

type walkCounts struct {
	kinds                                   [NumKinds]int
	oppositeWings, thinShield, lockedCentre int
}

func walkFor(length int, visit func(*board.Position)) {
	source := chess.SplitMix(pinnedWalkSeed)
	p := board.StartPosition()
	for step := range length {
		visit(&p)
		var list board.MoveList
		p.GenerateLegal(&list)
		legal := list.Moves()
		if len(legal) == 0 || (step+1)%pinnedWalkRestart == 0 {
			p = board.StartPosition()
			continue
		}
		slices.Sort(legal)
		p.Make(legal[source.Below(len(legal))])
	}
}

func countAlongTheWalk() walkCounts {
	var n walkCounts
	walkFor(pinnedWalkLength, func(p *board.Position) {
		n.kinds[KindOf(p)]++
		n.oppositeWings += indicator(OppositeWings(p))
		n.thinShield += indicator(ThinShield(p))
		n.lockedCentre += indicator(LockedCentre(p))
	})
	return n
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestEachKindsAndPredicatesCountOverAFixedWalkIsPinned(t *testing.T) {
	want := walkCounts{
		kinds:         [NumKinds]int{Ordinary: 48758, Attacking: 765, Locked: 477},
		oppositeWings: 2306, thinShield: 1994, lockedCentre: 495,
	}
	if got := countAlongTheWalk(); got != want {
		t.Errorf("counts along the walk %+v, pinned %+v: KindOf decides where self-play branches, and the "+
			"predicates are position tags, so a change to either needs its own review", got, want)
	}
}

func typedPositions(t *testing.T) []board.Position {
	t.Helper()
	var positions []board.Position
	walkFor(typesWalkLength, func(p *board.Position) {
		if !p.InCheck() {
			positions = append(positions, *p)
		}
	})
	corpus, err := positiontypes.EmbeddedCorpus()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range corpus {
		positions = append(positions, positionOf(t, line+clearedFENFields))
	}
	return positions
}

func TestOppositeWingsIsThePositionTypeKingsOppositeWingsAndThinShieldHoldsWhereverThinShieldDoes(t *testing.T) {
	var tagger positiontypes.Tagger
	for _, p := range typedPositions(t) {
		s := tagger.Of(&p)
		if s.Has(positiontypes.KingsOppositeWings) != OppositeWings(&p) {
			t.Errorf("%q: kings-opposite-wings %v, OppositeWings %v", p.FEN(),
				s.Has(positiontypes.KingsOppositeWings), OppositeWings(&p))
		}
		if s.Has(positiontypes.ThinShield) && !ThinShield(&p) {
			t.Errorf("%q: thin-shield, but not ThinShield", p.FEN())
		}
	}
}
