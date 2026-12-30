package positiontypes

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	Version = "2.0.0"

	walkSeed      = 1
	walkPositions = 100_000
	walkRestart   = 400
)

type TagSummary struct {
	Fingerprint [sha256.Size]byte
	Members     int
}

type Summary struct {
	Positions int
	Set       [sha256.Size]byte
	Tags      [NumTags]TagSummary
}

func Fingerprint() (string, error) {
	corpus, err := EmbeddedCorpus()
	if err != nil {
		return "", err
	}
	s, err := Summarise(corpus)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(s.Set[:]), nil
}

func Summarise(corpus []string) (Summary, error) {
	sets := walkSets()
	var tagger Tagger
	for _, line := range corpus {
		p, err := corpusPosition(line)
		if err != nil {
			return Summary{}, err
		}
		sets = append(sets, tagger.Of(&p))
	}
	s := Summary{Positions: len(sets)}
	set := sha256.New()
	for t := range NumTags {
		s.Tags[t] = TagSummary{tagFingerprint(t, sets), membersOf(t, sets)}
		set.Write(s.Tags[t].Fingerprint[:])
	}
	s.Set = [sha256.Size]byte(set.Sum(nil))
	return s, nil
}

func membersOf(t Tag, sets []Set) int {
	n := 0
	for _, s := range sets {
		n += indicator(s.Has(t))
	}
	return n
}

func tagFingerprint(t Tag, sets []Set) [sha256.Size]byte {
	column := make([]byte, (len(sets)+7)/8)
	for i, s := range sets {
		column[i/8] |= byte(indicator(s.Has(t))) << (i % 8)
	}
	h := sha256.New()
	h.Write([]byte(t.String()))
	h.Write([]byte{0, byte(t)})
	h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(sets))))
	h.Write(column)
	return [sha256.Size]byte(h.Sum(nil))
}

func walkSets() []Set {
	var tagger Tagger
	sets := make([]Set, 0, walkPositions)
	walk(walkPositions, func(p *board.Position) { sets = append(sets, tagger.Of(p)) })
	return sets
}

func walk(n int, visit func(*board.Position)) {
	source := chess.SplitMix(walkSeed)
	p := board.StartPosition()
	for step, seen := 0, 0; seen < n; step++ {
		if !p.InCheck() {
			visit(&p)
			seen++
		}
		walkOn(&p, step, &source)
	}
}

func walkOn(p *board.Position, step int, source *chess.SplitMix) {
	var list board.MoveList
	p.GenerateLegal(&list)
	legal := list.Moves()
	if len(legal) == 0 || (step+1)%walkRestart == 0 {
		*p = board.StartPosition()
		return
	}
	slices.Sort(legal)
	p.Make(legal[source.Below(len(legal))])
}
