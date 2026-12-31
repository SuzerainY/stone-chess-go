package depthgain

import (
	"cmp"
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagreport"
)

type gainSet uint8

const (
	allSet gainSet = iota
	unionSet
	swingSet
	topSet
	numGainSets
)

const unionBit = 2

type pointKind uint8

func kindOf(h Half, union bool) pointKind {
	return pointKind(h) | pointKind(indicator(union))*unionBit
}

func (k pointKind) half() Half {
	return Half(k % unionBit)
}

func (k pointKind) union() float64 {
	return float64(k / unionBit)
}

type sharePoint struct {
	swing         float64
	shallow, deep int16
	bucket        uint16
	outcome       netdata.Outcome
	kind          pointKind
}

func (p *sharePoint) gain() float64 {
	return Labels{Shallow: int(p.shallow), Deep: int(p.deep), Outcome: p.outcome}.gain()
}

func comparePoints(a, b sharePoint) int {
	return cmp.Or(cmp.Compare(b.swing, a.swing), cmp.Compare(a.bucket, b.bucket), cmp.Compare(a.shallow, b.shallow),
		cmp.Compare(a.deep, b.deep), cmp.Compare(a.outcome, b.outcome), cmp.Compare(a.kind, b.kind))
}

type Shares struct {
	chosen positiontypes.Set
	points []sharePoint
}

func NewShares(chosen positiontypes.Set, capacity int) *Shares {
	return &Shares{chosen: chosen, points: make([]sharePoint, 0, capacity)}
}

func (s *Shares) Add(p *Position) {
	s.points = append(s.points, sharePoint{
		swing: p.Swing, shallow: int16(p.Labels.Shallow), deep: int16(p.Labels.Deep),
		bucket: uint16(tagreport.BucketOf(p.Game)), outcome: p.Labels.Outcome,
		kind: kindOf(HalfOf(p.Game), p.Tags&s.chosen != 0),
	})
}

type swingCut struct {
	swing, above, tied, taken float64
}

func (c *swingCut) weights() [3]float64 {
	return [3]float64{0, c.taken / c.tied, 1}
}

type setSums [numGainSets]sums

type ShareColumn struct {
	sets      setSums
	cut       swingCut
	low, high [numGainSets]float64
	diffLow   float64
	diffHigh  float64
	buckets   [tagreport.Buckets]setSums
}

type ShareReport struct {
	Chosen  positiontypes.Set
	Columns [NumHalves + 1]ShareColumn
	TopFrom float64
}

func (s *Shares) Analyse() *ShareReport {
	slices.SortFunc(s.points, comparePoints)
	r := &ShareReport{Chosen: s.chosen}
	top := s.topFifthBin()
	r.TopFrom = float64(top) / SwingBins
	s.findCuts(r)
	for i := range s.points {
		r.addPoint(&s.points[i], top)
	}
	for c := range r.Columns {
		r.Columns[c].total()
	}
	r.resample()
	return r
}

func (s *Shares) topFifthBin() int {
	var swing [SwingBins]sums
	for i := range s.points {
		swing[swingBin(s.points[i].swing)].n++
	}
	return fifthEdges(&swing)[numFifths-1]
}

func (s *Shares) unionCounts() [NumHalves + 1]float64 {
	var k [NumHalves + 1]float64
	for i := range s.points {
		u := s.points[i].kind.union()
		k[s.points[i].kind.half()] += u
		k[allHalves] += u
	}
	return k
}

func (s *Shares) findCuts(r *ShareReport) {
	want := s.unionCounts()
	var above, found [NumHalves + 1]float64
	for start := 0; start < len(s.points); {
		end := start
		var tied [NumHalves + 1]float64
		for ; end < len(s.points) && s.points[end].swing == s.points[start].swing; end++ {
			tied[s.points[end].kind.half()]++
			tied[allHalves]++
		}
		for c := range r.Columns {
			reached := found[c] == 0 && tied[c] > 0 && above[c]+tied[c] >= want[c]
			r.Columns[c].cut = cutIf(reached, r.Columns[c].cut, swingCut{
				swing: s.points[start].swing, above: above[c], tied: tied[c], taken: want[c] - above[c],
			})
			found[c] += float64(indicator(reached))
			above[c] += tied[c]
		}
		start = end
	}
}

func cutIf(reached bool, old, next swingCut) swingCut {
	return [2]swingCut{old, next}[indicator(reached)]
}

func (r *ShareReport) addPoint(p *sharePoint, top int) {
	gain := p.gain()
	for _, c := range [2]Half{p.kind.half(), allHalves} {
		col := &r.Columns[c]
		w := [numGainSets]float64{
			allSet: 1, unionSet: p.kind.union(), swingSet: col.cut.weights()[cmp.Compare(p.swing, col.cut.swing)+1],
			topSet: float64(indicator(swingBin(p.swing) >= top)),
		}
		for set, weight := range w {
			col.buckets[p.bucket][set].addWeighted(sums{1, gain}, weight)
		}
	}
}

func (c *ShareColumn) total() {
	c.sets = c.weighted(tagreport.UnitWeights())
}

func (c *ShareColumn) weighted(w *tagreport.Weights) setSums {
	var total setSums
	for b, weight := range w {
		for set := range total {
			total[set].addWeighted(c.buckets[b][set], weight)
		}
	}
	return total
}

func (t *setSums) share(set gainSet) float64 {
	return t[set].gain / t[allSet].gain
}

func (r *ShareReport) resample() {
	source := chess.SplitMix(tagreport.ResampleSeed)
	var w tagreport.Weights
	var draws [NumHalves + 1][numGainSets + 1][]float64
	for range tagreport.Resamples {
		tagreport.DrawWeights(&source, &w)
		for c := range r.Columns {
			t := r.Columns[c].weighted(&w)
			for set := unionSet; set < numGainSets; set++ {
				draws[c][set] = append(draws[c][set], t.share(set))
			}
			draws[c][numGainSets] = append(draws[c][numGainSets], t.share(swingSet)-t.share(unionSet))
		}
	}
	for c := range r.Columns {
		r.Columns[c].interval(&draws[c])
	}
}

func (c *ShareColumn) interval(draws *[numGainSets + 1][]float64) {
	z := quantile(meanTail)
	for set := unionSet; set < numGainSets; set++ {
		half := z * spread(draws[set])
		c.low[set], c.high[set] = c.sets.share(set)-half, c.sets.share(set)+half
	}
	diff, half := c.sets.share(swingSet)-c.sets.share(unionSet), z*spread(draws[numGainSets])
	c.diffLow, c.diffHigh = diff-half, diff+half
}
