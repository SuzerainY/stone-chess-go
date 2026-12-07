package board

import "testing"

const pushesPastOneLap = keyRingSize + keyRingSize/2

func TestKeyRingPopsKeysInReverseAndRestoresWhatPushOverwrote(t *testing.T) {
	var ring keyRing
	overwritten := make([]uint64, pushesPastOneLap)
	for i := range pushesPastOneLap {
		overwritten[i] = ring.push(uint64(i + 1))
	}
	for i := pushesPastOneLap - 1; i >= 0; i-- {
		if got, want := ring.pop(overwritten[i]), uint64(i+1); got != want {
			t.Fatalf("pop %d = %d, want %d", i, got, want)
		}
	}
	if ring != (keyRing{}) {
		t.Fatal("pushing past a full lap and popping everything does not leave the ring empty")
	}
}
