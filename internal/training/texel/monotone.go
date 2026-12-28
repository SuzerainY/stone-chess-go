package texel

import "github.com/SuzerainY/stone-chess-go/v2/internal/eval"

var monotoneTables = newMonotoneTables()

type block struct {
	sum  float64
	size int
}

func (b *block) mean() float64 {
	return b.sum / float64(b.size)
}

func newMonotoneTables() [][]int {
	var tables [][]int
	for _, pt := range mobilePieces {
		for h := range numHalves {
			table := make([]int, eval.MobilityCounts(pt))
			for count := range table {
				table[count] = mobilityIndex(h, pt, count)
			}
			tables = append(tables, table)
		}
	}
	danger := make([]int, eval.DangerEntries())
	for units := range danger {
		danger[units] = eval.DangerWeight(units)
	}
	return append(tables, danger)
}

func project(p *Params) {
	for _, table := range monotoneTables {
		projectTable(p, table)
	}
}

func projectTable(p *Params, table []int) {
	blocks := make([]block, 0, len(table))
	for _, k := range table {
		b := block{sum: p[k], size: 1}
		for len(blocks) > 0 && blocks[len(blocks)-1].mean() > b.mean() {
			last := blocks[len(blocks)-1]
			b = block{sum: b.sum + last.sum, size: b.size + last.size}
			blocks = blocks[:len(blocks)-1]
		}
		blocks = append(blocks, b)
	}
	i := 0
	for _, b := range blocks {
		for range b.size {
			p[table[i]] = b.mean()
			i++
		}
	}
}
