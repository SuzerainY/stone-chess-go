package board

func (p *Position) Perft(depth uint) uint64 {
	if depth == 0 {
		return 1
	}
	var list MoveList
	p.GenerateLegal(&list)
	if depth == 1 {
		return uint64(list.Len())
	}
	var nodes uint64
	for _, m := range list.Moves() {
		u := p.Make(m)
		nodes += p.Perft(depth - 1)
		p.Unmake(m, u)
	}
	return nodes
}

func (p *Position) PerftMakeLeaves(depth uint) (uint64, uint64) {
	if depth == 0 {
		return 1, p.hash
	}
	var list MoveList
	p.GenerateLegal(&list)
	var nodes, leafKeySum uint64
	for _, m := range list.Moves() {
		u := p.Make(m)
		n, keys := p.PerftMakeLeaves(depth - 1)
		p.Unmake(m, u)
		nodes += n
		leafKeySum += keys
	}
	return nodes, leafKeySum
}
