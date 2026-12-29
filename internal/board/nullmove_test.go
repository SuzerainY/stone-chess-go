package board

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var nullMoveCases = []struct {
	name, before, after string
}{
	{
		"the side changes and the clocks advance as after a move",
		"rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 2",
		"rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 3",
	},
	{
		"the en passant square lapses",
		"rnbqkbnr/ppp1pppp/8/8/3pP3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 3",
		"rnbqkbnr/ppp1pppp/8/8/3pP3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 4",
	},
	{
		"the halfmove clock restarts",
		"4k3/8/8/8/8/8/8/R3K3 w - - 37 60",
		"4k3/8/8/8/8/8/8/R3K3 b - - 0 60",
	},
	{
		"the fullmove number stays at its maximum",
		"4k3/8/8/8/8/8/8/R3K3 b - - 12 65535",
		"4k3/8/8/8/8/8/8/R3K3 w - - 0 65535",
	},
}

func checkMakeNullUnmakeNull(t *testing.T, p *Position) {
	t.Helper()
	before := *p
	u := p.MakeNull()
	checkInvariants(t, p)
	if p.hash != p.computeHash() {
		t.Fatalf("null move from %q: hash %#016x, from scratch %#016x", before.FEN(), p.hash, p.computeHash())
	}
	p.UnmakeNull(u)
	if *p != before {
		t.Fatalf("null move from %q: unmake gives %q", before.FEN(), p.FEN())
	}
}

func TestMakeNullWritesThePositionWithTheOtherSideToMove(t *testing.T) {
	for _, c := range nullMoveCases {
		p := mustParse(t, c.before)
		checkMakeNullUnmakeNull(t, &p)
		p.MakeNull()
		if got := p.FEN(); got != c.after {
			t.Errorf("%s: a null move from %q gives %q, want %q", c.name, c.before, got, c.after)
		}
		if want := mustParse(t, c.after).hash; p.hash != want {
			t.Errorf("%s: hash %#016x, parsing the result gives %#016x", c.name, p.hash, want)
		}
	}
}

func TestMakeNullThenUnmakeNullRestoresEveryPositionOfRandomPlayouts(t *testing.T) {
	rng := chess.SplitMix(playoutSeed)
	checked := 0
	for _, fen := range slices.Concat(perftFENs, saturatedClockFENs) {
		p := mustParse(t, fen)
		var made []madeMove
		for range playoutPlies {
			moves := legalMoves(&p)
			if len(moves) == 0 {
				break
			}
			if !p.InCheck() {
				checkMakeNullUnmakeNull(t, &p)
				checked++
			}
			m := moves[rng.Next()%uint64(len(moves))]
			made = append(made, madeMove{m, p.Make(m)})
		}
		for _, mm := range slices.Backward(made) {
			p.Unmake(mm.move, mm.undo)
		}
	}
	if checked == 0 {
		t.Fatal("no null move was checked")
	}
}

func TestRepetitionScanStopsAtANullMove(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/8/R3K3 w - - 60 80")
	afterNull := p.hash ^ keys.side
	for i := range p.history.keys {
		p.history.keys[i] = afterNull
	}
	p.history.plies = HistoryKeys
	p.MakeNull()
	if p.Repeated() || p.IsDraw(1) {
		t.Fatal("a position after a null move repeats one from before it")
	}
}

func TestRepetitionScanReachesBackToTheNullMove(t *testing.T) {
	p := mustParse(t, startFEN)
	p.MakeNull()
	for uci := range strings.FieldsSeq("g8f6 g1f3 f6g8 f3g1") {
		p.Make(findMove(t, &p, uci))
	}
	if !p.Repeated() || !p.IsDraw(5) {
		t.Fatal("the position just after a null move does not repeat four plies later")
	}
}

func TestMakeNullAndUnmakeNullDoNotAllocate(t *testing.T) {
	p := mustParse(t, startFEN)
	allocs := testing.AllocsPerRun(100, func() {
		u := p.MakeNull()
		p.UnmakeNull(u)
	})
	if allocs != 0 {
		t.Fatalf("a null move and its unmake allocate %v times", allocs)
	}
}
