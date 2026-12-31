package tagcorpus

import (
	"slices"
	"strconv"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func keyOf(seedText string, record uint64) uint64 {
	source := chess.NumberedSplitMix(SeedOf(seedText), record)
	return source.Next()
}

func TestADrawKeepsTheRecordsWithTheSmallestKeysInRecordOrder(t *testing.T) {
	const records, k = 5000, 37
	b := newBottom(k, "test")
	for record := range uint64(records) {
		b.offer(record, func() string { return strconv.FormatUint(record, 10) }, nil)
	}
	all := make([]uint64, records)
	for record := range all {
		all[record] = uint64(record)
	}
	slices.SortFunc(all, func(x, y uint64) int { return compareRecords(keyOf("test", x), keyOf("test", y)) })
	want := slices.Clone(all[:k])
	slices.Sort(want)
	var got []uint64
	for _, line := range b.lines() {
		record, err := strconv.ParseUint(line, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, record)
	}
	if !slices.Equal(got, want) || b.seen != records {
		t.Errorf("kept %v of %d seen, want %v", got, b.seen, want)
	}
}

func TestADrawOfFewerRecordsThanItsSizeKeepsThemAll(t *testing.T) {
	b := newBottom(10, "test")
	for record := range uint64(4) {
		b.offer(record, func() string { return strconv.FormatUint(record, 10) }, nil)
	}
	if got := b.lines(); !slices.Equal(got, []string{"0", "1", "2", "3"}) {
		t.Errorf("kept %v", got)
	}
}

func TestADrawOfSizeZeroKeepsNothingAndMakesNoLine(t *testing.T) {
	b := newBottom(0, "test")
	b.offer(1, func() string {
		t.Fatal("made a line for an empty draw")
		return ""
	}, nil)
	if len(b.lines()) != 0 {
		t.Error("kept a record")
	}
}

func TestEachSeedTextGivesItsOwnKeys(t *testing.T) {
	if keyOf("a", 1) == keyOf("b", 1) || keyOf("a", 1) == keyOf("a", 2) {
		t.Error("two seed texts or two records share a key")
	}
}

func TestADrawSkipsTheLinesItIsToldAreKnownAndKeepsTheNextSmallestKeys(t *testing.T) {
	const records, k = 5000, 37
	known := lineSet{}
	for record := uint64(0); record < records; record += 2 {
		known[strconv.FormatUint(record, 10)] = true
	}
	b := newBottom(k, "test")
	for record := range uint64(records) {
		b.offer(record, func() string { return strconv.FormatUint(record, 10) }, known)
	}
	var odd []uint64
	for record := uint64(1); record < records; record += 2 {
		odd = append(odd, record)
	}
	slices.SortFunc(odd, func(x, y uint64) int { return compareRecords(keyOf("test", x), keyOf("test", y)) })
	want := slices.Clone(odd[:k])
	slices.Sort(want)
	if got := recordsOf(&b); !slices.Equal(got, want) || b.seen != records {
		t.Errorf("kept %v of %d seen, want %v", got, b.seen, want)
	}
}
