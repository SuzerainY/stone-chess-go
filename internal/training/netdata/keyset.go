package netdata

const (
	keyBits          = 64
	initialSlotBits  = 10
	occupiedBit      = 1
	maxLoadNumerator = 3
	maxLoadDivisor   = 4
)

type keySet struct {
	slots []uint64
	shift uint
	count int
}

func newKeySet() *keySet {
	return newKeySetOfBits(initialSlotBits)
}

func newKeySetOfBits(slotBits uint) *keySet {
	return &keySet{slots: make([]uint64, 1<<slotBits), shift: keyBits - slotBits}
}

func (k *keySet) has(key uint64) bool {
	return k.slots[k.find(key|occupiedBit)] != 0
}

func (k *keySet) insert(key uint64) bool {
	stored := key | occupiedBit
	slot := k.find(stored)
	if k.slots[slot] != 0 {
		return false
	}
	k.slots[slot] = stored
	k.count++
	if k.count*maxLoadDivisor > len(k.slots)*maxLoadNumerator {
		k.grow()
	}
	return true
}

func (k *keySet) find(stored uint64) uint64 {
	mask := uint64(len(k.slots) - 1)
	slot := stored >> k.shift
	for k.slots[slot] != 0 && k.slots[slot] != stored {
		slot = (slot + 1) & mask
	}
	return slot
}

func (k *keySet) grow() {
	old := k.slots
	*k = *newKeySetOfBits(keyBits - k.shift + 1)
	for _, stored := range old {
		if stored != 0 {
			k.slots[k.find(stored)] = stored
			k.count++
		}
	}
}
