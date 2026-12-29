package netdata

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	testKeySeed   = 11
	testKeyCount  = 200_000
	absentKeySeed = 12
)

func randomKeys(seed uint64) []uint64 {
	source := chess.SplitMix(seed)
	keys := make([]uint64, testKeyCount)
	for i := range keys {
		keys[i] = source.Next()
	}
	return keys
}

func TestAKeySetHoldsEveryKeyInsertedThroughItsGrowth(t *testing.T) {
	k := newKeySet()
	keys := randomKeys(testKeySeed)
	for _, key := range keys {
		if !k.insert(key) {
			t.Fatalf("key %#x was already in the set", key)
		}
	}
	if k.count != testKeyCount || len(k.slots) < testKeyCount {
		t.Fatalf("%d keys in %d slots, want %d keys", k.count, len(k.slots), testKeyCount)
	}
	for _, key := range keys {
		if !k.has(key) || k.insert(key) {
			t.Fatalf("key %#x lost, or inserted twice", key)
		}
	}
	for _, key := range randomKeys(absentKeySeed) {
		if k.has(key) {
			t.Fatalf("key %#x was never inserted", key)
		}
	}
}

func TestAKeySetGrowsBeforeItIsThreeQuartersFull(t *testing.T) {
	k := newKeySet()
	for _, key := range randomKeys(testKeySeed) {
		k.insert(key)
		if k.count*maxLoadDivisor > len(k.slots)*maxLoadNumerator {
			t.Fatalf("%d keys in %d slots", k.count, len(k.slots))
		}
	}
}

func TestKeysThatDifferOnlyInTheirLowestBitCountAsOne(t *testing.T) {
	k := newKeySet()
	for _, key := range []uint64{0, 1 << 63} {
		if !k.insert(key) || k.insert(key|1) || !k.has(key|1) {
			t.Fatalf("key %#x and its odd twin are not one key", key)
		}
	}
}

func BenchmarkKeySetInsert(b *testing.B) {
	keys := randomKeys(testKeySeed)
	b.ReportAllocs()
	for b.Loop() {
		k := newKeySet()
		for _, key := range keys {
			k.insert(key)
		}
	}
}
