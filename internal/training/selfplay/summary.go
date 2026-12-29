package selfplay

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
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
	Games       int
	Starts      int
	Results     [numResults]int
	Endings     [NumEndings]int
	Identical   int
	Origins     [numOrigins]int
	OriginDraws [numOrigins]int
	Parents     int
	Qualifying  [startkinds.NumKinds]int
	Planned     [startkinds.NumKinds]int
	Branches    [startkinds.NumKinds]int
	Redraws     [startkinds.NumKinds]int
	PlyGames    [MaxRandomPlies + 1]int
	PlyDraws    [MaxRandomPlies + 1]int
	recipe      *Recipe
	lengths     []int
	seen        map[uint64]bool
}

func NewSummary(r *Recipe) Summary {
	return Summary{recipe: r, seen: map[uint64]bool{}}
}

func (s *Summary) Add(games []Game) {
	for i := range games {
		g := &games[i]
		s.Games++
		o := s.recipe.originOf(g)
		s.Origins[o]++
		s.OriginDraws[o] += g.Starts
		s.addStandardStart(g, o)
		s.addBranching(g)
		s.Starts += g.Starts
		s.Results[g.Result()]++
		s.Endings[g.Ending]++
		s.lengths = append(s.lengths, len(g.Moves))
		key := movesKey(g)
		s.Identical += indicator(s.seen[key])
		s.seen[key] = true
	}
}

func (s *Summary) addStandardStart(g *Game, o origin) {
	if o != standardOrigin {
		return
	}
	plies := s.recipe.OrdinaryPlies(g.Number)
	s.PlyGames[plies]++
	s.PlyDraws[plies] += g.Starts
}

func (s *Summary) addBranching(g *Game) {
	if g.Kind != startkinds.Ordinary {
		s.Branches[g.Kind]++
		s.Redraws[g.Kind] += g.Starts - 1
		return
	}
	if s.recipe.Attacking(g.Number) {
		return
	}
	s.Parents++
	qualifying := QualifyingPlies(g.Moves)
	for _, kind := range BranchKinds {
		s.Qualifying[kind] += indicator(len(qualifying[kind]) > 0)
	}
	plan, _ := s.recipe.branchPlan(g)
	for _, b := range plan {
		s.Planned[b.kind]++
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
	fmt.Fprintf(&b, "starts rejected by kind%s\n", s.rejectionsText())
	fmt.Fprintf(&b, "standard starts rejected by random plies%s\n", s.plyRejectionsText())
	fmt.Fprintf(&b, "plies%s\n", s.lengthsText())
	fmt.Fprintf(&b, "identical games %d, %.2f%%\n", s.Identical, share(s.Identical, s.Games))
	fmt.Fprintf(&b, "mix%s\n", s.mixText())
	for _, kind := range BranchKinds {
		fmt.Fprintf(&b, "%s branches%s\n", kind, s.branchingText(kind))
	}
	return b.String()
}

func (s *Summary) mixText() string {
	var b strings.Builder
	for o, name := range originTexts {
		fmt.Fprintf(&b, " %s %d %.1f%%", name, s.Origins[o], share(s.Origins[o], s.Games))
	}
	return b.String()
}

func (s *Summary) rejectionsText() string {
	var b strings.Builder
	for o, name := range originTexts {
		rejected := s.OriginDraws[o] - s.Origins[o]
		fmt.Fprintf(&b, " %s %.1f%% %d of %d", name, share(rejected, s.OriginDraws[o]), rejected, s.OriginDraws[o])
	}
	return b.String()
}

func (s *Summary) plyRejectionsText() string {
	var b strings.Builder
	for plies := s.recipe.RandomPlies.Min; plies <= s.recipe.RandomPlies.Max; plies++ {
		rejected := s.PlyDraws[plies] - s.PlyGames[plies]
		fmt.Fprintf(&b, " %d %.1f%% %d of %d", plies, share(rejected, s.PlyDraws[plies]), rejected, s.PlyDraws[plies])
	}
	return b.String()
}

func (s *Summary) branchingText(kind startkinds.Kind) string {
	var b strings.Builder
	fmt.Fprintf(&b, ": qualifying %d of %d games %.2f%%, rate for %d%% ", s.Qualifying[kind], s.Parents,
		share(s.Qualifying[kind], s.Parents), branchShares[kind])
	if s.Qualifying[kind] == 0 {
		b.WriteString("none")
	} else {
		fmt.Fprintf(&b, "%d", branchRate(kind, s.Qualifying[kind], s.Parents))
	}
	fmt.Fprintf(&b, "; planned %d, written %d, dropped %d, redraws %d", s.Planned[kind], s.Branches[kind],
		s.Planned[kind]-s.Branches[kind], s.Redraws[kind])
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
