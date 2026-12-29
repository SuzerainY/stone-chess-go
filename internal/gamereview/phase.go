package gamereview

import (
	"strconv"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	heavyBucket = iota
	middleBucket
	lightBucket
	numBuckets
)

const (
	heavyFloor   = 17
	lightCeiling = 8
)

var phaseBuckets = phaseBucketTable()

var bucketNames = [numBuckets]string{heavyBucket: "17-24", middleBucket: "9-16", lightBucket: "0-8"}

func phaseBucketTable() [eval.MaxPhase + 1]int {
	var buckets [eval.MaxPhase + 1]int
	for phase := range buckets {
		buckets[phase] = phaseBucket(phase)
	}
	return buckets
}

func phaseBucket(phase int) int {
	switch {
	case phase >= heavyFloor:
		return heavyBucket
	case phase > lightCeiling:
		return middleBucket
	default:
		return lightBucket
	}
}

func depthSummary(s *table, reviews []review) {
	depths := map[string][numBuckets][]int{}
	for i := range reviews {
		r := &reviews[i]
		for m := range r.stoneMoves() {
			if depthMeasured(m) {
				byBucket := depths[r.timeControl.text]
				bucket := phaseBuckets[m.phase]
				byBucket[bucket] = append(byBucket[bucket], m.eval.depth)
				depths[r.timeControl.text] = byBucket
			}
		}
	}
	for _, tc := range timeControlOrder(reviews) {
		for bucket, values := range depths[tc.text] {
			depthRows(s, tc.text+" "+bucketNames[bucket], values)
		}
	}
}

func depthRows(s *table, group string, depths []int) {
	if len(depths) == 0 {
		return
	}
	s.add("depth", group, "moves", strconv.Itoa(len(depths)))
	s.add("depth", group, "median", strconv.Itoa(nearestRank(depths, medianFraction)))
	s.add("depth", group, "p10", strconv.Itoa(nearestRank(depths, tenthFraction)))
}
