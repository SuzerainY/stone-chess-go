package tagreport

import (
	"math"
	"testing"
)

func TestEveryBucketGetsAboutItsShareOfGames(t *testing.T) {
	const games = 200 * Buckets
	var counts [Buckets]int
	for game := range uint64(games) {
		counts[BucketOf(game)]++
	}
	for b, n := range counts {
		if n < games/Buckets/2 || n > games/Buckets*2 {
			t.Fatalf("bucket %d holds %d of %d games", b, n, games)
		}
	}
}

func TestTheBucketsOfTheFirstGamesArePinned(t *testing.T) {
	want := []int{208, 543, 76, 104, 336}
	for game, bucket := range want {
		if got := BucketOf(uint64(game)); got != bucket {
			t.Errorf("game %d in bucket %d, pinned %d: a report's intervals would no longer compare", game, got, bucket)
		}
	}
}

func TestASampleTakesAboutOneRecordInOneIn(t *testing.T) {
	const records = 490_000
	for _, s := range []Sample{{OneIn: 1, Seed: 1}, {OneIn: 49, Seed: 1}, {OneIn: 49, Seed: 2}} {
		taken := 0
		for record := range uint64(records) {
			taken += indicator(s.Takes(record))
		}
		want := float64(records) / float64(s.OneIn)
		if math.Abs(float64(taken)-want) > 4*math.Sqrt(want) {
			t.Errorf("%+v took %d of %d records, want about %.0f", s, taken, records, want)
		}
	}
}

func TestTwoSeedsTakeDifferentRecords(t *testing.T) {
	a, b := Sample{OneIn: 2, Seed: 1}, Sample{OneIn: 2, Seed: 2}
	differ := 0
	for record := range uint64(1000) {
		differ += indicator(a.Takes(record) != b.Takes(record))
	}
	if differ == 0 {
		t.Error("seeds 1 and 2 take the same records")
	}
}
