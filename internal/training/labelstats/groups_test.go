package labelstats

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func TestEachPhaseFallsInItsBand(t *testing.T) {
	for _, c := range []struct {
		phase int
		band  Group
	}{
		{0, Phase0To3},
		{3, Phase0To3},
		{4, Phase4To9},
		{9, Phase4To9},
		{10, Phase10To17},
		{17, Phase10To17},
		{18, Phase18To24},
		{eval.MaxPhase, Phase18To24},
	} {
		if got := phaseBands[c.phase]; got != c.band {
			t.Errorf("phase %d in %v, want %v", c.phase, got, c.band)
		}
	}
}

func setOf(groups ...Group) groupSet {
	var set groupSet
	for _, g := range groups {
		set |= 1 << g
	}
	return set
}

func TestAPositionJoinsEachGroupWhoseRuleItMeets(t *testing.T) {
	for _, c := range []struct {
		name, fen   string
		checksAhead int
		want        groupSet
	}{
		{"opening", startFEN, 0, setOf(All, Phase18To24)},
		{"pawn ending", "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1", 0, setOf(All, PhaseZero, Phase0To3)},
		{
			"queen ending in check", "4k3/8/8/8/8/8/3q4/4K3 w - - 0 1", 0,
			setOf(All, Phase4To9, InCheck, QueenEnding, CheckRich),
		},
		{
			"rook ending with four checks", "4k3/8/8/8/3R1R2/8/8/4K3 w - - 0 1", 0,
			setOf(All, Phase4To9, ManyChecks, CheckRich),
		},
		{"bishop ending", "4k3/8/8/8/8/8/8/2B1K3 w - - 0 1", 0, setOf(All, Phase0To3)},
		{"three checks", "4k3/8/8/8/3R4/8/8/1B2K3 w - - 0 1", 0, setOf(All, Phase0To3, ManyChecks, CheckRich)},
		{"in check alone", "4k3/8/8/8/8/8/4r3/4K3 w - - 0 1", 0, setOf(All, Phase0To3, InCheck, CheckRich)},
		{"queen ending alone", "4k3/8/8/8/8/8/8/3QK3 b - - 0 1", 0, setOf(All, Phase4To9, QueenEnding, CheckRich)},
		{"rook ending with two checks", "4k3/8/8/8/3R4/8/8/4K3 w - - 0 1", 0, setOf(All, Phase0To3)},
		{"queen and rook", "4k2r/8/8/8/8/8/8/Q3K3 b - - 0 1", 0, setOf(All, Phase4To9)},
		{"checking game", startFEN, ChecksAhead, setOf(All, Phase18To24, CheckingGame, CheckRich)},
		{"too few checks ahead", startFEN, ChecksAhead - 1, setOf(All, Phase18To24)},
	} {
		p, err := board.ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		if got := groupsOf(&p, c.checksAhead); got != c.want {
			t.Errorf("%s: groups %b, want %b", c.name, got, c.want)
		}
	}
}
