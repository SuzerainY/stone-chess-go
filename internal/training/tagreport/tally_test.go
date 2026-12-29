package tagreport

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/positiontags"
)

func setOf(tags ...positiontags.Tag) positiontags.Set {
	var s positiontags.Set
	for _, t := range tags {
		s |= 1 << t
	}
	return s
}

var (
	untaggedEnding = setOf(positiontags.PhaseEndgame, positiontags.Men6To7, positiontags.MaterialLevel,
		positiontags.QueensOff)
	rookEnding = setOf(positiontags.PhaseEndgame, positiontags.Men8Plus, positiontags.MaterialLevel,
		positiontags.QueensOff, positiontags.RookEnding, positiontags.SymmetricPawnFiles)
)

func TestAddCountsEachTagEachPairAndTheUntaggedByPhaseAndMen(t *testing.T) {
	var tally Tally
	tally.Add(3, untaggedEnding)
	tally.Add(3, rookEnding)
	tally.Add(7, rookEnding)
	if tally.positions[3] != 2 || tally.positions[7] != 1 {
		t.Errorf("positions by bucket %d and %d, want 2 and 1", tally.positions[3], tally.positions[7])
	}
	if got := tally.tags[3][positiontags.RookEnding]; got != 1 {
		t.Errorf("rook-ending in bucket 3: %d, want 1", got)
	}
	if got := tally.pairs[positiontags.SymmetricPawnFiles][positiontags.RookEnding]; got != 2 {
		t.Errorf("pair symmetric-pawn-files and rook-ending: %d, want 2", got)
	}
	if got := tally.pairs[positiontags.RookEnding][positiontags.SymmetricPawnFiles]; got != 0 {
		t.Errorf("pairs are counted once, lower bit first, but the reversed cell holds %d", got)
	}
	if got := tally.untagged[1][1]; got != 1 {
		t.Errorf("untagged phase-endgame with men-6-7: %d, want 1", got)
	}
	if got := tally.untagged[1][2]; got != 0 {
		t.Errorf("untagged phase-endgame with men-8-plus: %d, want 0", got)
	}
}

func TestAddValueSumsTheValueForTheBucketAndEachTag(t *testing.T) {
	var tally Tally
	tally.AddValue(5, rookEnding, 0.25)
	tally.AddValue(5, untaggedEnding, -0.5)
	v := &tally.values
	if v.positions[5] != 2 || v.sum[5] != -0.25 {
		t.Errorf("bucket 5: %d values summing to %v, want 2 and -0.25", v.positions[5], v.sum[5])
	}
	if v.tags[5][positiontags.RookEnding] != 1 || v.tagSums[5][positiontags.RookEnding] != 0.25 {
		t.Errorf("rook-ending: %d values summing to %v, want 1 and 0.25", v.tags[5][positiontags.RookEnding],
			v.tagSums[5][positiontags.RookEnding])
	}
}

func TestThePhaseAndMenTagsAreTheBitsTheUntaggedTableReads(t *testing.T) {
	for band := range phaseBands {
		if got := phaseBand(setOf(positiontags.PhasePawnEnding + positiontags.Tag(band))); got != band {
			t.Errorf("phase band %d read as %d", band, got)
		}
	}
	for men := range menBuckets {
		if got := menBucket(setOf(positiontags.Men2To5 + positiontags.Tag(men))); got != men {
			t.Errorf("men bucket %d read as %d", men, got)
		}
	}
	if positiontags.PhaseMiddlegame-positiontags.PhasePawnEnding != phaseBands-1 ||
		positiontags.Men8Plus-positiontags.Men2To5 != menBuckets-1 {
		t.Error("the phase or men tags are no longer consecutive bits")
	}
}
