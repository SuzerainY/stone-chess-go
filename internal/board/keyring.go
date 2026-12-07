package board

import "math"

const keyRingSize = math.MaxUint8 + 1

type keyRing struct {
	keys [keyRingSize]uint64
	head uint8
}

func (r *keyRing) push(key uint64) uint64 {
	overwritten := r.keys[r.head]
	r.keys[r.head] = key
	r.head++
	return overwritten
}

func (r *keyRing) pop(overwritten uint64) uint64 {
	r.head--
	key := r.keys[r.head]
	r.keys[r.head] = overwritten
	return key
}
