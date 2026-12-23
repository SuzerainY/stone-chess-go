package selfplay

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
)

const (
	percent      = 100
	halfPoint    = 0.5
	perMille     = 1000
	fullLengths  = perMille
	lengthPoints = 4
)

var lengthQuantiles = [lengthPoints]int{500, 900, 990, 999}

type Summary struct {
	Games     int
	Starts    int
	Results   [numResults]int
	Endings   [NumEndings]int
	Identical int
	lengths   []int
	seen      map[uint64]bool
}

func (s *Summary) Add(games []Game) {
	if s.seen == nil {
		s.seen = map[uint64]bool{}
	}
	for i := range games {
		g := &games[i]
		s.Games++
		s.Starts += g.Starts
		s.Results[g.Result()]++
		s.Endings[g.Ending]++
		s.lengths = append(s.lengths, len(g.Moves))
		key := movesKey(g)
		s.Identical += indicator(s.seen[key])
		s.seen[key] = true
	}
}

func movesKey(g *Game) uint64 {
	h := fnv.New64a()
	for _, m := range g.Moves {
		h.Write(binary.LittleEndian.AppendUint16(nil, uint16(m)))
	}
	return h.Sum64()
}

func (s *Summary) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "games %d\n", s.Games)
	fmt.Fprintf(&b, "results%s\n", countsText(resultTexts[:], s.Results[:]))
	fmt.Fprintf(&b, "white score %.1f%% of the games with a result\n", s.whiteScore())
	fmt.Fprintf(&b, "endings%s\n", countsText(endingTexts[:], s.Endings[:]))
	fmt.Fprintf(&b, "starts rejected %.1f%%, %d of %d\n", share(s.Starts-s.Games, s.Starts), s.Starts-s.Games, s.Starts)
	fmt.Fprintf(&b, "plies%s\n", s.lengthsText())
	fmt.Fprintf(&b, "identical games %d, %.2f%%\n", s.Identical, share(s.Identical, s.Games))
	return b.String()
}

func countsText(names []string, counts []int) string {
	var b strings.Builder
	for i, name := range names {
		fmt.Fprintf(&b, " %s %d", name, counts[i])
	}
	return b.String()
}

func (s *Summary) whiteScore() float64 {
	decided := s.Results[WhiteWins] + s.Results[BlackWins] + s.Results[Drawn]
	return percent * (float64(s.Results[WhiteWins]) + halfPoint*float64(s.Results[Drawn])) / float64(max(decided, 1))
}

func share(part, whole int) float64 {
	return percent * float64(part) / float64(max(whole, 1))
}

func (s *Summary) lengthsText() string {
	lengths := slices.Sorted(slices.Values(s.lengths))
	if len(lengths) == 0 {
		return " none"
	}
	var b strings.Builder
	for _, q := range lengthQuantiles {
		rank := (q*len(lengths) + fullLengths - 1) / fullLengths
		fmt.Fprintf(&b, " %.1f%% %d,", float64(q)/(perMille/percent), lengths[max(rank, 1)-1])
	}
	fmt.Fprintf(&b, " longest %d", lengths[len(lengths)-1])
	return b.String()
}
