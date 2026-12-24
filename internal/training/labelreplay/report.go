package labelreplay

import (
	"fmt"
	"slices"
	"strings"
)

const percent = 100

type Report struct {
	Sampled     int
	Nodes       []uint64
	Cut         int
	Finished    int
	FinishNodes uint64
	Moved       int
	Changed     int
	SearchMates [numSides]int
	GameMates   [numSides]int
}

func (r *Report) add(t *task, o *outcome) {
	if t.uniform {
		r.Sampled++
		r.Nodes = append(r.Nodes, o.nodes)
	}
	if !t.cut {
		return
	}
	r.Cut++
	r.GameMates[t.gameMate]++
	if !o.finished {
		return
	}
	r.Finished++
	r.FinishNodes += o.finishNodes
	r.Moved += indicator(o.moved)
	r.Changed += indicator(o.changed)
	r.SearchMates[o.searchMate]++
}

func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "labels %d, mean nodes %.0f, median nodes %d\n", r.Sampled, r.meanNodes(), r.medianNodes())
	fmt.Fprintf(&b, "cut labels %d, finished %d within %d nodes, mean nodes to finish %.0f\n",
		r.Cut, r.Finished, FinishNodes, float64(r.FinishNodes)/float64(max(r.Finished, 1)))
	fmt.Fprintf(&b, "finished: score moved more than %d cp %s, best move changed %s, "+
		"mate found by the mover %s, against the mover %s\n", MovedScore, r.ofFinished(r.Moved),
		r.ofFinished(r.Changed), r.ofFinished(r.SearchMates[moverMates]), r.ofFinished(r.SearchMates[moverMated]))
	fmt.Fprintf(&b, "game checkmate within %d plies: by the mover %s, of the mover %s\n", MateHorizon,
		r.ofCut(r.GameMates[moverMates]), r.ofCut(r.GameMates[moverMated]))
	return b.String()
}

func (r *Report) meanNodes() float64 {
	total := uint64(0)
	for _, n := range r.Nodes {
		total += n
	}
	return float64(total) / float64(max(len(r.Nodes), 1))
}

func (r *Report) medianNodes() uint64 {
	if len(r.Nodes) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(r.Nodes))
	return sorted[(len(sorted)-1)/2]
}

func (r *Report) ofFinished(n int) string {
	return countText(n, r.Finished)
}

func (r *Report) ofCut(n int) string {
	return countText(n, r.Cut)
}

func countText(n, whole int) string {
	return fmt.Sprintf("%d %.2f%%", n, percent*float64(n)/float64(max(whole, 1)))
}
