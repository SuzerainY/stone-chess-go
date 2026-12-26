package netdata

import (
	"encoding/binary"
	"slices"
	"testing"
)

func numbered(n int, salt byte) [][BulletSize]byte {
	records := make([][BulletSize]byte, n)
	for i := range records {
		binary.LittleEndian.PutUint64(records[i][:], uint64(i))
		records[i][BulletSize-1] = salt
	}
	return records
}

func order(records [][BulletSize]byte) []uint64 {
	numbers := make([]uint64, len(records))
	for i := range records {
		numbers[i] = binary.LittleEndian.Uint64(records[i][:])
	}
	return numbers
}

func TestShuffleKeepsEveryRecordOnce(t *testing.T) {
	records := numbered(1000, 0)
	Shuffle(records, 7)
	got := order(records)
	if slices.Equal(got, order(numbered(1000, 0))) {
		t.Fatal("1,000 records kept their order")
	}
	slices.Sort(got)
	if !slices.Equal(got, order(numbered(1000, 0))) {
		t.Fatal("the shuffled records are not the records given")
	}
}

func TestShuffleGivesFilesOfOneLengthTheSameOrderForOneSeed(t *testing.T) {
	five, twenty := numbered(500, 5), numbered(500, 20)
	Shuffle(five, 3)
	Shuffle(twenty, 3)
	if !slices.Equal(order(five), order(twenty)) {
		t.Fatal("two files of 500 records shuffled with one seed have different orders")
	}
}

func TestShufflesWithDifferentSeedsDiffer(t *testing.T) {
	a, b := numbered(500, 0), numbered(500, 0)
	Shuffle(a, 1)
	Shuffle(b, 2)
	if slices.Equal(order(a), order(b)) {
		t.Fatal("seeds 1 and 2 shuffled 500 records into the same order")
	}
}

func TestShuffleOfFewerThanTwoRecordsChangesNothing(t *testing.T) {
	for n := range 2 {
		records := numbered(n, 9)
		Shuffle(records, 4)
		if !slices.Equal(records, numbered(n, 9)) {
			t.Fatalf("shuffling %d records changed them", n)
		}
	}
}

func TestShufflePutsEachRecordInEachPlaceAboutEquallyOften(t *testing.T) {
	const n, seeds = 4, 24000
	var counts [n][n]int
	for seed := range uint64(seeds) {
		records := numbered(n, 0)
		Shuffle(records, seed)
		for place, number := range order(records) {
			counts[number][place]++
		}
	}
	for number := range n {
		for place := range n {
			if c := counts[number][place]; c < seeds/n*9/10 || c > seeds/n*11/10 {
				t.Fatalf("record %d landed in place %d %d times in %d shuffles, want about %d",
					number, place, c, seeds, seeds/n)
			}
		}
	}
}
