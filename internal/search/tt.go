package search

import (
	"math"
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
	smallestPageSize = 4 << 10
	bucketsPerPage   = smallestPageSize / bucketBytes

	scoreShift      = 16
	depthShift      = 32
	boundShift      = 40
	generationShift = 42
	boundMask       = 1<<(generationShift-boundShift) - 1
	oneGeneration   = record(1) << generationShift
	generationMask  = ^(oneGeneration - 1)

	keptDepthMargin = 4
	agePenalty      = 8
	vacantWorth     = math.MinInt
)

type bound uint8

const (
	noBound    bound = 0
	upperBound bound = 1
	lowerBound bound = 2
	exactBound       = upperBound | lowerBound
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
	t := table{buckets: make([]bucket, mb*bucketsPerMB), generation: oneGeneration, floor: oneGeneration}
	t.faultIn()
	return t
}

func (t *table) faultIn() {
	for i := 0; i < len(t.buckets); i += bucketsPerPage {
		t.buckets[i][0] = entry{}
	}
}

func (t *table) bucket(key uint64) *bucket {
	index, _ := bits.Mul64(key, uint64(len(t.buckets)))
	return &t.buckets[index]
}

func (t *table) probe(key uint64) record {
	b := t.bucket(key)
	if i, ok := t.find(b, key); ok {
		return b[i].data
	}
	return 0
}

func (t *table) find(b *bucket, key uint64) (int, bool) {
	for i := range b {
		if b[i].key == key && t.live(b[i]) {
			return i, true
		}
	}
	return 0, false
}

func (t *table) store(key uint64, r record) {
	b := t.bucket(key)
	if i, ok := t.find(b, key); ok {
		t.update(&b[i], r)
		return
	}
	t.put(&b[t.victim(b)], key, r)
}

func (t *table) update(e *entry, r record) {
	if t.keeps(*e, r) {
		return
	}
	if r.move() == noMove {
		r |= record(e.data.move())
	}
	t.put(e, e.key, r)
}

func (t *table) keeps(old entry, r record) bool {
	return old.data&generationMask == t.generation && old.data.depth() >= r.depth()+keptDepthMargin &&
		r.bound() != exactBound
}

func (t *table) victim(b *bucket) int {
	lowest := 0
	for i := 1; i < len(b); i++ {
		if t.worth(b[i]) < t.worth(b[lowest]) {
			lowest = i
		}
	}
	return lowest
}

func (t *table) worth(e entry) int {
	if !t.live(e) {
		return vacantWorth
	}
	return e.data.depth() - agePenalty*t.age(e)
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
