package board

import "testing"

const pushesPastOneLap = HistoryKeys + HistoryKeys/2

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

func TestKeyRingHoldsHistoryKeysBeforeOverwritingTheOldest(t *testing.T) {
	var ring keyRing
	for key := range uint64(HistoryKeys) {
		if overwritten := ring.push(key + 1); overwritten != 0 {
			t.Fatalf("push %d overwrote %d before the ring was full", key+1, overwritten)
		}
	}
	if overwritten := ring.push(HistoryKeys + 1); overwritten != 1 {
		t.Fatalf("the first push past a full ring overwrote %d, want the oldest key 1", overwritten)
	}
}

func TestKeyRingCountsPliesPastAFullLap(t *testing.T) {
	var ring keyRing
	for i := range pushesPastOneLap {
		ring.push(uint64(i + 1))
	}
	if ring.plies != pushesPastOneLap {
		t.Fatalf("plies after %d pushes = %d", pushesPastOneLap, ring.plies)
	}
	ring.pop(0)
	if ring.plies != pushesPastOneLap-1 {
		t.Fatalf("plies after one pop = %d, want %d", ring.plies, pushesPastOneLap-1)
	}
}

func TestHistoryHoldsEveryPlyTheFiftyMoveRuleLetsRepeat(t *testing.T) {
	if FiftyMovePlies > HistoryKeys {
		t.Fatalf("a repetition can reach back %d plies but the history holds %d keys", FiftyMovePlies, HistoryKeys)
	}
}
