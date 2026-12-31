package tagcorpus

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type pick struct {
	key, record uint64
	line        string
}

type lineSet map[string]bool

type bottom struct {
	k     int
	seed  uint64
	seen  int
	picks []pick
}

func SeedOf(text string) uint64 {
	sum := sha256.Sum256([]byte(text))
	return binary.LittleEndian.Uint64(sum[:])
}

func KeyOf(seed, record uint64) uint64 {
	source := chess.NumberedSplitMix(seed, record)
	return source.Next()
}

func newBottom(k int, seedText string) bottom {
	return bottom{k: k, seed: SeedOf(seedText)}
}

func (b *bottom) offer(record uint64, line func() string, known lineSet) {
	b.seen++
	key := KeyOf(b.seed, record)
	full := len(b.picks) == b.k
	if full && (b.k == 0 || key >= b.picks[0].key) {
		return
	}
	text := line()
	if known[text] {
		return
	}
	if full {
		b.picks[0] = pick{key, record, text}
		b.down(0)
		return
	}
	b.picks = append(b.picks, pick{key, record, text})
	b.up(len(b.picks) - 1)
}

func (b *bottom) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if b.picks[parent].key >= b.picks[i].key {
			return
		}
		b.picks[parent], b.picks[i] = b.picks[i], b.picks[parent]
		i = parent
	}
}

func (b *bottom) down(i int) {
	for {
		largest := b.largestOf(i)
		if largest == i {
			return
		}
		b.picks[largest], b.picks[i] = b.picks[i], b.picks[largest]
		i = largest
	}
}

func (b *bottom) largestOf(i int) int {
	largest := i
	for _, child := range [2]int{2*i + 1, 2*i + 2} {
		if child < len(b.picks) && b.picks[child].key > b.picks[largest].key {
			largest = child
		}
	}
	return largest
}

func (b *bottom) lines() []string {
	picks := slices.Clone(b.picks)
	slices.SortFunc(picks, func(x, y pick) int { return compareRecords(x.record, y.record) })
	lines := make([]string, len(picks))
	for i, p := range picks {
		lines[i] = p.line
	}
	return lines
}

func compareRecords(a, b uint64) int {
	return indicator(a > b) - indicator(a < b)
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
