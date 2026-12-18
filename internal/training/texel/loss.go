package texel

import (
	"math"
	"sync"
	"sync/atomic"
)

const blockSize = 4096

type sums struct {
	loss     float64
	gradient Params
}

func sigmoid(k, score float64) float64 {
	return 1 / (1 + math.Exp(-k*score))
}

func (s *Set) Loss(k float64, p *Params, workers int) float64 {
	return s.sums(k, p, workers).loss
}

func (s *Set) sums(k float64, p *Params, workers int) sums {
	blocks := (s.Len() + blockSize - 1) / blockSize
	parts := make([]sums, blocks)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for b := int(next.Add(1) - 1); b < blocks; b = int(next.Add(1) - 1) {
				s.addBlock(b, k, p, &parts[b])
			}
		})
	}
	wg.Wait()
	var total sums
	for i := range parts {
		total.add(&parts[i])
	}
	total.scale(1 / float64(s.Len()))
	return total
}

func (s *Set) addBlock(b int, k float64, p *Params, out *sums) {
	for i := b * blockSize; i < min((b+1)*blockSize, s.Len()); i++ {
		predicted := sigmoid(k, s.score(i, p))
		miss := predicted - s.results[i]
		out.loss += miss * miss
		slope := 2 * miss * predicted * (1 - predicted) * k
		for j := s.starts[i]; j < s.starts[i+1]; j++ {
			out.gradient[s.columns[j]] += slope * float64(s.values[j])
		}
	}
}

func (t *sums) add(o *sums) {
	t.loss += o.loss
	for k := range t.gradient {
		t.gradient[k] += o.gradient[k]
	}
}

func (t *sums) scale(f float64) {
	t.loss *= f
	for k := range t.gradient {
		t.gradient[k] *= f
	}
}
