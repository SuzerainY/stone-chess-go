package board

import (
	"os"
	"slices"
	"testing"
)

const deepPerftVariable = "STONE_PERFT_DEEP"

type perftCase struct {
	name  string
	fen   string
	depth uint
	nodes uint64
}

var fastPerft = []perftCase{
	{"start position", startFEN, 5, 4865609},
	{"Kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 4, 4085603},
	{"CPW position 3", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 5, 674624},
	{"CPW position 4", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 4, 422333},
	{"CPW position 4 mirrored", "r2q1rk1/pP1p2pp/Q4n2/bbp1p3/Np6/1B3NBn/pPPP1PPP/R3K2R b KQ - 0 1", 4, 422333},
	{"CPW position 5", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 4, 2103487},
	{"CPW position 6", "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", 4, 3894594},
	{"an en passant capture that would expose the king", "3k4/3p4/8/K1P4r/8/8/8/8 b - - 0 1", 6, 1134888},
	{"an en passant capture that would expose the king, mirrored", "8/8/4k3/8/2p5/8/B2P2K1/8 w - - 0 1", 6, 1015133},
	{"an en passant capture that gives check", "8/8/1k6/2b5/2pP4/8/5K2/8 b - d3 0 1", 6, 1440467},
	{"kingside castling that gives check", "5k2/8/8/8/8/8/8/4K2R w K - 0 1", 6, 661072},
	{"queenside castling that gives check", "3k4/8/8/8/8/8/8/R3K3 w Q - 0 1", 6, 803711},
	{"castling rights lost by moves and captures", "r3k2r/1b4bq/8/8/8/8/7B/R3K2R w KQkq - 0 1", 4, 1274206},
	{"castling prevented by attacked squares", "r3k2r/8/3Q4/8/8/5q2/8/R3K2R b KQkq - 0 1", 4, 1720476},
	{"promotion out of check", "2K2r2/4P3/8/8/8/8/8/3k4 w - - 0 1", 6, 3821001},
	{"discovered check", "8/8/1P2K3/8/2n5/1q6/8/5k2 b - - 0 1", 5, 1004658},
	{"promotion that gives check", "4k3/1P6/8/8/8/8/K7/8 w - - 0 1", 6, 217342},
	{"underpromotion that gives check", "8/P1k5/K7/8/8/8/8/8 w - - 0 1", 6, 92683},
	{"self stalemate", "K1k5/8/P7/8/8/8/8/8 w - - 0 1", 6, 2217},
	{"stalemate and checkmate after promotion", "8/k1P5/8/1K6/8/8/8/8 w - - 0 1", 7, 567584},
	{"stalemate and checkmate with queen and knight", "8/8/2k5/5q2/5n2/8/5K2/8 b - - 0 1", 4, 23527},
	{"double check through the king's square", "k7/8/8/8/8/3n4/8/r3K2R w K - 0 1", 5, 228142},
	{"en passant captures the checking pawn", "8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1", 6, 111840},
	{"a double push blocks a rank check", "8/8/8/8/r6K/8/4P3/k7 w - - 0 1", 5, 52446},
	{"two en passant capturers, one pinned on its file", "3k4/8/8/8/3pPp2/8/8/3RK3 b - e3 0 1", 5, 64706},
	{"an en passant capture along the pin line", "8/8/8/6k1/4Pp2/8/8/2B1K3 b - e3 0 1", 5, 35652},
	{"two en passant capturers, one pinned on a diagonal", "8/8/5B2/8/3pPp2/2k5/8/7K b - e3 0 1", 5, 87885},
	{"a pinned pawn promotes by capturing its pinner", "4k2b/6P1/8/8/8/8/8/K7 w - - 0 1", 5, 31810},
	{"queenside castling with b1 attacked", "1r2k3/8/8/8/8/8/8/R3K2R w KQ - 0 1", 4, 142850},
	{"the 218-move position", "R6R/3Q4/1Q4Q1/4Q3/2Q4Q/Q4Q2/pp1Q4/kBNN1KB1 w - - 0 1", 4, 85043},
	{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", 1, 0},
	{"checkmate", "7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", 1, 0},
}

var shallowerCheckedPerft = []perftCase{
	{"start position", startFEN, 4, 197281},
	{"Kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
	{"CPW position 6", "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", 3, 89890},
}

var deepPerft = []perftCase{
	{"start position", startFEN, 6, 119060324},
	{"Kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 5, 193690690},
	{"CPW position 3", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 7, 178633661},
	{"CPW position 4", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 6, 706045033},
	{"CPW position 5", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 5, 89941194},
	{"CPW position 6", "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", 5, 164075551},
}

func checkedPerft(t *testing.T, p *Position, depth uint) uint64 {
	if depth == 0 {
		return 1
	}
	var list MoveList
	p.GenerateLegal(&list)
	before := *p
	var nodes uint64
	for _, m := range list.Moves() {
		u := p.Make(m)
		if p.hash != p.computeHash() {
			t.Fatalf("%v from %q: hash %#016x, from scratch %#016x", m, before.FEN(), p.hash, p.computeHash())
		}
		checkChanges(t, &before, m, p)
		nodes += checkedPerft(t, p, depth-1)
		p.Unmake(m, u)
		if *p != before {
			t.Fatalf("%v from %q: unmake gives %q", m, before.FEN(), p.FEN())
		}
	}
	return nodes
}

func TestPerftOfDepthZeroIsOne(t *testing.T) {
	p := mustParse(t, startFEN)
	if got := p.Perft(0); got != 1 {
		t.Fatalf("Perft(0) = %d, want 1", got)
	}
	if got, keys := p.PerftMakeLeaves(0); got != 1 || keys != p.hash {
		t.Fatalf("PerftMakeLeaves(0) = %d, %#016x, want 1, %#016x", got, keys, p.hash)
	}
}

func leafKeySum(p *Position, depth uint) uint64 {
	if depth == 0 {
		return p.computeHash()
	}
	var sum uint64
	for _, m := range legalMoves(p) {
		u := p.Make(m)
		sum += leafKeySum(p, depth-1)
		p.Unmake(m, u)
	}
	return sum
}

func TestPerftMakeLeavesMakesEveryLeafOfTheFastSet(t *testing.T) {
	for _, c := range fastPerft {
		p := mustParse(t, c.fen)
		depth := c.depth - 1
		nodes, keys := p.PerftMakeLeaves(depth)
		wantNodes, wantKeys := p.Perft(depth), leafKeySum(&p, depth)
		if nodes != wantNodes || keys != wantKeys || (wantNodes > 0 && wantKeys == 0) {
			t.Errorf("%s: PerftMakeLeaves(%d) = %d nodes, leaf keys %#016x; want %d, %#016x (non-zero)",
				c.name, depth, nodes, keys, wantNodes, wantKeys)
		}
	}
}

func checkedPerftCases(t *testing.T) []perftCase {
	t.Helper()
	cases := slices.Clone(fastPerft)
	for _, shallower := range shallowerCheckedPerft {
		i := slices.IndexFunc(cases, func(c perftCase) bool { return c.name == shallower.name })
		if i < 0 {
			t.Fatalf("no fast perft case is named %q", shallower.name)
		}
		cases[i] = shallower
	}
	return cases
}

func TestPerftFastSetWithEveryMoveChecked(t *testing.T) {
	for _, c := range checkedPerftCases(t) {
		p := mustParse(t, c.fen)
		if got := checkedPerft(t, &p, c.depth); got != c.nodes {
			t.Errorf("%s: checked perft(%d) of %q = %d, want %d", c.name, c.depth, c.fen, got, c.nodes)
		}
	}
}

func TestPerftFastSet(t *testing.T) {
	for _, c := range fastPerft {
		p := mustParse(t, c.fen)
		if got := p.Perft(c.depth); got != c.nodes {
			t.Errorf("%s: perft(%d) of %q = %d, want %d", c.name, c.depth, c.fen, got, c.nodes)
		}
	}
}

func TestPerftDeepSet(t *testing.T) {
	if os.Getenv(deepPerftVariable) != "1" {
		t.Skipf("set %s=1 to run the deep perft set", deepPerftVariable)
	}
	for _, c := range deepPerft {
		p := mustParse(t, c.fen)
		if got := p.Perft(c.depth); got != c.nodes {
			t.Errorf("%s: perft(%d) of %q = %d, want %d", c.name, c.depth, c.fen, got, c.nodes)
		}
	}
}

func TestPerftDoesNotAllocate(t *testing.T) {
	p := mustParse(t, fastPerft[1].fen)
	if allocs := testing.AllocsPerRun(10, func() { p.Perft(3) }); allocs != 0 {
		t.Fatalf("Perft allocates %v times per run", allocs)
	}
	if allocs := testing.AllocsPerRun(10, func() { p.PerftMakeLeaves(3) }); allocs != 0 {
		t.Fatalf("PerftMakeLeaves allocates %v times per run", allocs)
	}
}

const benchmarkPerftDepth = 4

func benchmarkPerft(b *testing.B, count func(*Position, uint) uint64) {
	p, err := ParseFEN(startFEN)
	if err != nil {
		b.Fatal(err)
	}
	var nodes uint64
	for b.Loop() {
		nodes += count(&p, benchmarkPerftDepth)
	}
	b.ReportMetric(float64(nodes)/b.Elapsed().Seconds(), "nodes/s")
}

func BenchmarkPerft(b *testing.B) {
	benchmarkPerft(b, (*Position).Perft)
}

func BenchmarkPerftMakeLeaves(b *testing.B) {
	benchmarkPerft(b, func(p *Position, depth uint) uint64 {
		nodes, _ := p.PerftMakeLeaves(depth)
		return nodes
	})
}
