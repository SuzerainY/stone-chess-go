package search

import (
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const testHashMB = 1

var suiteFENs = []string{
	"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
	"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10",
}

func positionAfter(t testing.TB, fen, moves string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	for uci := range strings.FieldsSeq(moves) {
		p.Make(legalMove(t, &p, uci))
	}
	return p
}

func legalMove(t testing.TB, p *board.Position, uci string) chess.Move {
	t.Helper()
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if m.String() == uci {
			return m
		}
	}
	t.Fatalf("%s is not legal in %q", uci, p.FEN())
	return 0
}

func ignoreInfo(Info) {}

func searchTo(t testing.TB, fen, moves string, depth int) Result {
	t.Helper()
	p := positionAfter(t, fen, moves)
	return NewSearcher(ignoreInfo, time.Now, testHashMB).Search(&p, &Limits{Depth: depth, Nodes: NoNodeLimit})
}
