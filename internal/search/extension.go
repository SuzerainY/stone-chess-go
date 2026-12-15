package search

const extensionPliesPerIteration = 2

func (s *Searcher) fullDepth(depth, ply int) int {
	if s.frames[ply].inCheck && ply > 0 && ply < s.extensionLimit {
		s.extended++
		return depth
	}
	return depth - 1
}

func (s *Searcher) Extended() uint64 {
	return s.extended
}
