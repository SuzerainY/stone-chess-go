package search

type Researches struct {
	Searched  uint64
	FailedLow uint64
}

func (r *Researches) record(score, alpha int) {
	r.Searched++
	if score <= alpha {
		r.FailedLow++
	}
}

func (r *Researches) Add(other *Researches) {
	r.Searched += other.Searched
	r.FailedLow += other.FailedLow
}

func (s *Searcher) Researches() Researches {
	return s.researches
}
