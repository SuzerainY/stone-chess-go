package search

import (
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const generations = 1 << (64 - generationShift)

func TestBucketIsOneCacheLineOfFourTwoWordEntries(t *testing.T) {
	if got := reflect.TypeFor[bucket]().Size(); got != bucketBytes {
		t.Fatalf("a bucket is %d bytes, want %d", got, bucketBytes)
	}
	e := reflect.TypeFor[entry]()
	for field := range e.Fields() {
		if kind := field.Type.Kind(); kind != reflect.Uint64 {
			t.Errorf("entry field %s is a %v, want a pointer-free 64-bit word", field.Name, kind)
		}
	}
	if e.NumField() != 2 {
		t.Errorf("an entry has %d words, want 2", e.NumField())
	}
}

func TestHashSizeSetsTheTableBytes(t *testing.T) {
	for _, mb := range []int{1, 3, DefaultHashMB} {
		tt := newTable(mb)
		if got := len(tt.buckets) * bucketBytes; got != mb*bytesPerMB {
			t.Errorf("a %d MB table has %d bytes of buckets, want %d", mb, got, mb*bytesPerMB)
		}
		if addr := reflect.ValueOf(&tt.buckets[0]).Pointer(); addr%bucketBytes != 0 {
			t.Errorf("a %d MB table starts at %#x, not on a %d-byte cache line", mb, addr, bucketBytes)
		}
	}
}

func TestANewTableIsVacant(t *testing.T) {
	tt := newTable(1)
	for i := range tt.buckets {
		for slot, e := range tt.buckets[i] {
			if tt.live(e) {
				t.Fatalf("bucket %d slot %d of a new table is live: %#v", i, slot, e)
			}
		}
	}
}

func TestFaultInWritesEveryPageTheTableSpans(t *testing.T) {
	const marker = math.MaxUint64
	page := uintptr(os.Getpagesize())
	tt := newTable(3)
	for i := range tt.buckets {
		for slot := range tt.buckets[i] {
			tt.buckets[i][slot].key = marker
		}
	}
	tt.faultIn()
	written := map[uintptr]bool{}
	for i := range tt.buckets {
		for slot := range tt.buckets[i] {
			if tt.buckets[i][slot].key != marker {
				written[reflect.ValueOf(&tt.buckets[i][slot]).Pointer()/page] = true
			}
		}
	}
	first := reflect.ValueOf(&tt.buckets[0]).Pointer() / page
	last := (reflect.ValueOf(&tt.buckets[len(tt.buckets)-1]).Pointer() + bucketBytes - 1) / page
	for p := first; p <= last; p++ {
		if !written[p] {
			t.Fatalf("page %d of the table's %d pages of %d bytes was not written", p-first, last-first+1, page)
		}
	}
}

func TestIndexMapsKeysOntoEveryBucketOfAnyCount(t *testing.T) {
	tt := table{buckets: make([]bucket, 3)}
	edges := []struct {
		key  uint64
		want int
	}{{0, 0}, {math.MaxUint64 / 3, 0}, {1 << 63, 1}, {math.MaxUint64, 2}}
	for _, e := range edges {
		if got := tt.bucket(e.key); got != &tt.buckets[e.want] {
			t.Errorf("key %#016x is not in bucket %d", e.key, e.want)
		}
	}
	const keys = 30_000
	counts := map[*bucket]int{}
	rng := chess.SplitMix(1)
	for range keys {
		counts[tt.bucket(rng.Next())]++
	}
	for i := range tt.buckets {
		if got := counts[&tt.buckets[i]]; got < keys/3*9/10 || got > keys/3*11/10 {
			t.Errorf("bucket %d holds %d of %d random keys, want about a third", i, got, keys)
		}
	}
}

type recordCase struct {
	move         chess.Move
	score, depth int
	bound        bound
}

func recordCases() []recordCase {
	moves := []chess.Move{
		noMove, chess.NewMove(chess.E1, chess.H1, chess.Castling), chess.NewPromotion(chess.H7, chess.H8, chess.Queen),
	}
	scores := []int{-Infinity, -Mate, -MateBound, -1, Draw, 1, MateBound, Mate, Infinity}
	var cases []recordCase
	for _, m := range moves {
		for _, score := range scores {
			for _, depth := range []int{0, 1, MaxPly} {
				for _, b := range []bound{upperBound, lowerBound, exactBound} {
					cases = append(cases, recordCase{m, score, depth, b})
				}
			}
		}
	}
	return cases
}

func TestRecordKeepsEveryFieldAlongsideTheGeneration(t *testing.T) {
	tt := newTable(1)
	tt.generation = generationMask
	for _, c := range recordCases() {
		tt.put(&tt.buckets[0][0], 1, newRecord(c.move, c.score, c.depth, c.bound))
		r := tt.buckets[0][0].data
		if got := (recordCase{r.move(), r.score(), r.depth(), r.bound()}); got != c {
			t.Fatalf("stored %+v, read back %+v", c, got)
		}
	}
}

func TestExactBoundIsBothBounds(t *testing.T) {
	if exactBound&upperBound == 0 || exactBound&lowerBound == 0 || upperBound&lowerBound != 0 {
		t.Fatalf("bounds upper %b, lower %b, exact %b", upperBound, lowerBound, exactBound)
	}
}

func TestProbeFindsAnEntryInAnySlotOfItsBucket(t *testing.T) {
	const key = 0x9e3779b97f4a7c15
	want := newRecord(chess.NewMove(chess.E2, chess.E4, chess.Normal), 35, 7, lowerBound)
	for slot := range entriesPerBucket {
		tt := newTable(1)
		tt.put(&tt.bucket(key)[slot], key, want)
		if got := tt.probe(key); got&^generationMask != want {
			t.Errorf("slot %d: probe = %#x, want %#x", slot, got, want)
		}
	}
}

func TestProbeMissesEmptyEntriesAndOtherKeys(t *testing.T) {
	tt := newTable(1)
	if tt.probe(0) != 0 {
		t.Fatal("key 0 hits an empty entry")
	}
	const key = 0x9e3779b97f4a7c15
	b := tt.bucket(key)
	for slot := range b {
		tt.put(&b[slot], key+uint64(slot)+1, newRecord(noMove, 0, 1, exactBound))
	}
	if tt.bucket(key+1) != b {
		t.Fatal("the test needs its keys in one bucket")
	}
	if tt.probe(key) != 0 {
		t.Fatal("a key hits a full bucket of other keys")
	}
}

func TestClearMakesEveryEntryStaleWithoutTouchingTheTable(t *testing.T) {
	const key = 42
	tt := newTable(1)
	tt.put(&tt.bucket(key)[0], key, newRecord(noMove, 0, 1, exactBound))
	before := *tt.bucket(key)
	tt.clear()
	if tt.probe(key) != 0 || tt.live(before[0]) {
		t.Fatal("an entry from before the clear still hits")
	}
	if *tt.bucket(key) != before {
		t.Fatal("clear wrote to the table")
	}
	tt.put(&tt.bucket(key)[1], key, newRecord(noMove, 0, 2, exactBound))
	if got := tt.probe(key); got.depth() != 2 {
		t.Fatalf("probe after a new store = %#x, want depth 2", got)
	}
}

func TestAdvanceKeepsEntriesLiveAndAgesThem(t *testing.T) {
	const key, searches = 42, 3
	tt := newTable(1)
	tt.put(&tt.bucket(key)[0], key, newRecord(noMove, 0, 1, exactBound))
	for range searches {
		tt.advance()
	}
	tt.put(&tt.bucket(key)[1], key+1, newRecord(noMove, 0, 1, exactBound))
	b := tt.bucket(key)
	if hit := tt.probe(key); hit == 0 || tt.age(b[0]) != searches || tt.age(b[1]) != 0 {
		t.Fatalf("after %d searches: hit %v, ages %d and %d, want a hit aged %d and a new entry aged 0",
			searches, hit != 0, tt.age(b[0]), tt.age(b[1]), searches)
	}
}

func TestGenerationWrapWipesTheTable(t *testing.T) {
	const key = 42
	tt := newTable(1)
	tt.put(&tt.bucket(key)[0], key, newRecord(noMove, 0, 1, exactBound))
	for range generations - 2 {
		tt.clear()
	}
	if tt.bucket(key)[0].key != key {
		t.Fatal("the table was wiped before its generation wrapped")
	}
	tt.clear()
	if *tt.bucket(key) != (bucket{}) || tt.generation != oneGeneration || tt.floor != oneGeneration {
		t.Fatalf("after the wrap: bucket %v, generation %#x, floor %#x, want a wiped table at the first generation",
			*tt.bucket(key), tt.generation, tt.floor)
	}
	if tt.probe(key) != 0 {
		t.Fatal("an entry from before the wrap hits")
	}
}

func TestSearchAdvancesTheGenerationAndResizeReplacesTheTable(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	p := positionAfter(t, suiteFENs[0], "")
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	s.Search(&p, &Limits{Depth: 1, Nodes: NoNodeLimit})
	if s.tt.generation != 3*oneGeneration || s.tt.floor != oneGeneration {
		t.Fatalf("after two searches: generation %#x and floor %#x", s.tt.generation, s.tt.floor)
	}
	const mb = 2
	s.ResizeHash(mb)
	if len(s.tt.buckets) != mb*bucketsPerMB || s.tt.generation != oneGeneration || s.HashMB() != mb {
		t.Fatalf("after resizing: %d buckets, %d MB, at generation %#x, want a new %d MB table",
			len(s.tt.buckets), s.HashMB(), s.tt.generation, mb)
	}
}

func BenchmarkProbe(b *testing.B) {
	for _, mb := range []int{DefaultHashMB, 256} {
		b.Run(strconv.Itoa(mb)+"MB", func(b *testing.B) {
			tt := newTable(mb)
			rng := chess.SplitMix(1)
			for range len(tt.buckets) {
				key := rng.Next()
				tt.put(&tt.bucket(key)[0], key, newRecord(noMove, 0, 1, exactBound))
			}
			var r record
			for b.Loop() {
				r = tt.probe(rng.Next() ^ uint64(r))
			}
		})
	}
}

const replacedKey = 0x9e3779b97f4a7c15

var (
	oldMove = chess.NewMove(chess.E2, chess.E4, chess.Normal)
	newMove = chess.NewMove(chess.D2, chess.D4, chess.Normal)
)

func TestSameKeyOverwritesUnlessAMuchDeeperEntryFromThisSearchHoldsABound(t *testing.T) {
	tests := []struct {
		name        string
		searches    int
		oldDepth    int
		newDepth    int
		newBound    bound
		overwritten bool
	}{
		{"deeper by the margin, this search, a lower bound", 0, 10, 10 - keptDepthMargin, lowerBound, false},
		{"deeper by the margin, this search, an upper bound", 0, 10, 10 - keptDepthMargin, upperBound, false},
		{"deeper by the margin, this search, exact", 0, 10, 10 - keptDepthMargin, exactBound, true},
		{"deeper by less than the margin", 0, 10, 11 - keptDepthMargin, lowerBound, true},
		{"deeper by the margin, an earlier search", 1, 10, 10 - keptDepthMargin, lowerBound, true},
		{"shallower", 0, 3, 8, lowerBound, true},
	}
	for _, tt := range tests {
		tb := newTable(1)
		tb.store(replacedKey, newRecord(oldMove, 1, tt.oldDepth, exactBound))
		for range tt.searches {
			tb.advance()
		}
		tb.store(replacedKey, newRecord(newMove, 2, tt.newDepth, tt.newBound))
		if got := tb.probe(replacedKey); (got.depth() == tt.newDepth) != tt.overwritten {
			t.Errorf("%s: depth %d after the store, overwritten %v", tt.name, got.depth(), tt.overwritten)
		}
	}
}

func TestAnUpperBoundStoreKeepsTheMoveOfTheSameKey(t *testing.T) {
	tb := newTable(1)
	tb.store(replacedKey, newRecord(oldMove, 1, 3, lowerBound))
	tb.store(replacedKey, newRecord(noMove, -5, 6, upperBound))
	if got := tb.probe(replacedKey); got.move() != oldMove || got.depth() != 6 || got.bound() != upperBound {
		t.Fatalf("record %#x: move %v depth %d bound %b, want %v at depth 6 as an upper bound",
			got, got.move(), got.depth(), got.bound(), oldMove)
	}
	tb.store(replacedKey+1, newRecord(noMove, -5, 6, upperBound))
	if got := tb.probe(replacedKey + 1); got.move() != noMove {
		t.Fatalf("a new key's upper bound has move %v, want none", got.move())
	}
}

func fillBucket(tb *table, depths, generations []int) *bucket {
	b := tb.bucket(replacedKey)
	for slot := range b {
		tb.generation = record(generations[slot]+1) << generationShift
		tb.put(&b[slot], replacedKey+uint64(slot)+1, newRecord(noMove, 0, depths[slot], exactBound))
	}
	return b
}

func TestANewKeyEvictsTheLowestDepthLessEightTimesTheAge(t *testing.T) {
	tests := []struct {
		name        string
		depths      []int
		generations []int
		evicted     int
	}{
		{"the shallowest of one search", []int{9, 4, 7, 4}, []int{3, 3, 3, 3}, 1},
		{"an old deep entry", []int{20, 9, 9, 9}, []int{0, 3, 3, 3}, 0},
		{"a deep entry one search old, beaten by depth", []int{20, 9, 10, 11}, []int{2, 3, 3, 3}, 1},
		{"equal worth, the first slot", []int{10, 2, 10, 2}, []int{2, 3, 3, 3}, 0},
	}
	for _, tt := range tests {
		tb := newTable(1)
		b := fillBucket(&tb, tt.depths, tt.generations)
		tb.store(replacedKey, newRecord(newMove, 0, 1, exactBound))
		if b[tt.evicted].key != replacedKey {
			t.Errorf("%s: the new key went to another slot than %d: %#v", tt.name, tt.evicted, *b)
		}
	}
}

func TestAClearedTableStoresWhereANewTableDoes(t *testing.T) {
	cleared := newTable(1)
	fillBucket(&cleared, []int{1, 2, 3, 4}, []int{0, 0, 0, 0})
	cleared.clear()
	fresh := newTable(1)
	fresh.advance()
	cleared.advance()
	for i := range entriesPerBucket + 1 {
		if cleared.bucket(replacedKey+uint64(i)*7) != cleared.bucket(replacedKey) {
			t.Fatal("the test needs its keys in one bucket")
		}
		r := newRecord(newMove, i, 8-i, exactBound)
		cleared.store(replacedKey+uint64(i)*7, r)
		fresh.store(replacedKey+uint64(i)*7, r)
	}
	b, want := cleared.bucket(replacedKey), fresh.bucket(replacedKey)
	for slot := range b {
		if b[slot].key != want[slot].key || b[slot].data&^generationMask != want[slot].data&^generationMask {
			t.Fatalf("slot %d holds %#v after a clear, want %#v as in a new table", slot, b[slot], want[slot])
		}
	}
}
