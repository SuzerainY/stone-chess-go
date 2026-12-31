package positiontypes

import (
	"slices"
	"testing"
)

type nearMissExample struct {
	tag     Tag
	fen     string
	outside int
}

var nearMissExamples = []nearMissExample{
	{LockedCenter, "4k3/pp2p1pp/2p2p2/3p4/3P4/2P1PP2/PP4PP/4K3 w - - 0 1", 1},
	{OpenCenter, "r1b1kb1r/ppp2ppp/2n2n2/8/3P4/2N2N2/PPP2PPP/R1B1KB1R w KQkq - 0 1", 1},
	{IsolatedQueenPawn, "r1bqkb1r/pp3ppp/2n1pn2/8/3P4/2N1PN2/PP3PPP/R1BQKB1R w KQkq - 0 1", 1},
	{BackwardPawn, "4k3/7p/8/8/8/2P5/1P6/4K3 w - - 0 1", 1},
	{SpaceEdge, "r1b1k2r/8/8/3PP3/2p5/8/8/R1B1K2R w - - 0 1", 1},
	{ThinShield, "3qk1r1/8/8/8/8/8/7P/7K w - - 0 1", 1},
	{KingInCenter, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 0},
	{Outpost, "4k3/2p5/8/3N4/4P3/8/8/4K3 w - - 0 1", 1},
	{AdvancedPasser, "r3k2r/8/P7/8/8/8/8/R3K2R w - - 0 1", 1},
	{SafeChecks, "k7/8/8/8/8/8/8/1R2K2R w - - 0 1", 1},
}

func numbersOutOfLimits(pr *Proof) int {
	n := 0
	for _, part := range pr.Parts {
		for _, number := range part.Numbers {
			n += indicator(number.Value < number.Min || number.Value > number.Max)
		}
	}
	return n
}

func TestEachNearMissExampleMissesItsTypeByTheRelaxedClauseOnly(t *testing.T) {
	var tagger Tagger
	for _, tt := range nearMissExamples {
		p := mustParse(t, tt.fen)
		proof, ok := tagger.NearMiss(&p, tt.tag)
		if !ok || tagger.Of(&p).Has(tt.tag) {
			t.Errorf("%s: %q is a near miss %t, tagged %t; want a near miss, not tagged", tt.tag, tt.fen, ok,
				tagger.Of(&p).Has(tt.tag))
			continue
		}
		if got := numbersOutOfLimits(&proof); got != tt.outside {
			t.Errorf("%s: %d numbers outside their limits in %+v, want %d", tt.tag, got, proof, tt.outside)
		}
	}
}

func TestEveryTypeWithANearMissHasAnExample(t *testing.T) {
	for tag := range NumTags {
		has := slices.ContainsFunc(nearMissExamples, func(e nearMissExample) bool { return e.tag == tag })
		if has != (relaxations[tag] != relaxation{}) {
			t.Errorf("%s: an example %t, a relaxation %t", tag, has, relaxations[tag] != relaxation{})
		}
	}
}

func TestANearMissHoldsOnlyWhereItsTypeDoesNotAndOnlyForARelaxedType(t *testing.T) {
	var tagger Tagger
	for _, p := range provedPositions(t) {
		s := tagger.Of(&p)
		for tag := range NumTags {
			_, ok := tagger.NearMiss(&p, tag)
			if ok && (s.Has(tag) || relaxations[tag] == relaxation{}) {
				t.Fatalf("%q: a near miss of %s, which is tagged %t", p.FEN(), tag, s.Has(tag))
			}
		}
	}
}

func TestNearMissLeavesOfAndProveAsTheyWere(t *testing.T) {
	var tagger, fresh Tagger
	for _, e := range nearMissExamples {
		p := mustParse(t, e.fen)
		tagger.NearMiss(&p, e.tag)
		got, gotProofs := tagger.Prove(&p)
		want, wantProofs := fresh.Prove(&p)
		if got != want || tagger.Of(&p) != fresh.Of(&p) || len(gotProofs) != len(wantProofs) {
			t.Errorf("%q: after a near miss, Prove %q and Of %q, want %q", e.fen, got, tagger.Of(&p), want)
		}
		for i := range gotProofs {
			if a, b := gotProofs[i].Text(), wantProofs[i].Text(); a != b {
				t.Errorf("%q: after a near miss, %s, want %s", e.fen, a, b)
			}
		}
	}
}

func TestASafeChecksNearMissNeedsOneUnsafeCheckBesideTheTwoSafeOnes(t *testing.T) {
	var tagger Tagger
	p := mustParse(t, "7k/1P6/8/8/8/8/8/K7 w - - 0 1")
	if _, ok := tagger.NearMiss(&p, SafeChecks); ok {
		t.Errorf("two safe checks and no other check make a near miss of safe-checks")
	}
}
