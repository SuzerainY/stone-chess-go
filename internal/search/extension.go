package search

const extensionPliesPerIteration = 2

func (s *Searcher) fullDepth(depth, ply int) int {
	if s.frameAt(ply).inCheck && uint(ply-1) < uint(s.extensionLimit-1) {
		s.extended++
		return depth
	}
	return depth - 1
}

func (s *Searcher) Extended() uint64 {
	return s.extended
}
