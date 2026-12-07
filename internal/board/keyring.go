package board

import "math"

const (
	HistoryKeys    = math.MaxUint8 + 1
	FiftyMovePlies = 100
)

type keyRing struct {
	keys  [HistoryKeys]uint64
	plies uint64
}

func (r *keyRing) push(key uint64) uint64 {
	head := uint8(r.plies)
	overwritten := r.keys[head]
	r.keys[head] = key
	r.plies++
	return overwritten
}

func (r *keyRing) pop(overwritten uint64) uint64 {
	r.plies--
	head := uint8(r.plies)
	key := r.keys[head]
	r.keys[head] = overwritten
	return key
}
