package search

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	DefaultHashMB = 16
	MaxHashMB     = 1 << 15
)

const (
	bytesPerMB       = 1 << 20
	bucketBytes      = 64
	entriesPerBucket = 4
	bucketsPerMB     = bytesPerMB / bucketBytes

	scoreShift      = 16
	depthShift      = 32
	boundShift      = 40
	generationShift = 42
	boundMask       = 1<<(generationShift-boundShift) - 1
	oneGeneration   = record(1) << generationShift
	generationMask  = ^(oneGeneration - 1)
)

type bound uint8

const (
	upperBound bound = 1 << iota
	lowerBound
	exactBound = upperBound | lowerBound
)

type record uint64

func newRecord(m chess.Move, score, depth int, b bound) record {
	return record(m) | record(uint16(int16(score)))<<scoreShift | record(uint8(depth))<<depthShift |
		record(b)<<boundShift
}

func (r record) move() chess.Move {
	return chess.Move(r)
}

func (r record) score() int {
	return int(int16(r >> scoreShift))
}

func (r record) depth() int {
	return int(uint8(r >> depthShift))
}

func (r record) bound() bound {
	return bound(r >> boundShift & boundMask)
}

type entry struct {
	key  uint64
	data record
}

type bucket [entriesPerBucket]entry

type table struct {
	buckets    []bucket
	generation record
	floor      record
}

func newTable(mb int) table {
	return table{buckets: make([]bucket, mb*bucketsPerMB), generation: oneGeneration, floor: oneGeneration}
}

func (t *table) bucket(key uint64) *bucket {
	index, _ := bits.Mul64(key, uint64(len(t.buckets)))
	return &t.buckets[index]
}

func (t *table) probe(key uint64) (record, bool) {
	b := t.bucket(key)
	for i := range b {
		if b[i].key == key && t.live(b[i]) {
			return b[i].data, true
		}
	}
	return 0, false
}

func (t *table) live(e entry) bool {
	return e.data >= t.floor
}

func (t *table) age(e entry) int {
	return int((t.generation - e.data&generationMask) >> generationShift)
}

func (t *table) put(e *entry, key uint64, r record) {
	e.key, e.data = key, r|t.generation
}

func (t *table) advance() {
	t.generation += oneGeneration
	if t.generation == 0 {
		t.wipe()
	}
}

func (t *table) clear() {
	t.advance()
	t.floor = t.generation
}

func (t *table) wipe() {
	clear(t.buckets)
	t.generation, t.floor = oneGeneration, oneGeneration
}
