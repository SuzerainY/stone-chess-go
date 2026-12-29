package board

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

var noChange = PieceSquare{chess.NoPiece, chess.NoSquare}

func appliedChanges(t *testing.T, before *Position, c Changes) [chess.NumSquares]chess.Piece {
	t.Helper()
	placement := before.board
	for _, r := range c.Removed {
		if r.Piece == chess.NoPiece {
			continue
		}
		if placement[r.Square] != r.Piece {
			t.Fatalf("%q: removes %v from %v, which holds %v", before.FEN(), r.Piece, r.Square, placement[r.Square])
		}
		placement[r.Square] = chess.NoPiece
	}
	for _, a := range c.Added {
		if a.Piece == chess.NoPiece {
			continue
		}
		if placement[a.Square] != chess.NoPiece {
			t.Fatalf("%q: adds %v to %v, which still holds %v", before.FEN(), a.Piece, a.Square, placement[a.Square])
		}
		placement[a.Square] = a.Piece
	}
	return placement
}

func checkChanges(t *testing.T, before *Position, m chess.Move, after *Position) {
	t.Helper()
	c := before.Changes(m)
	if c.Added[1].Piece == chess.NoPiece && c.Added[1] != noChange {
		t.Fatalf("%v from %q: no second addition is written %v", m, before.FEN(), c.Added[1])
	}
	if appliedChanges(t, before, c) != after.board {
		t.Fatalf("%v from %q: the changes %+v do not give %q", m, before.FEN(), c, after.FEN())
	}
}

func TestChangesOfEachKindOfMove(t *testing.T) {
	cases := []struct {
		name, fen, move string
		want            Changes
	}{
		{
			"a quiet move", startFEN, "g1f3",
			Changes{
				[2]PieceSquare{{chess.WhiteKnight, chess.G1}, {chess.NoPiece, chess.F3}},
				[2]PieceSquare{{chess.WhiteKnight, chess.F3}, noChange},
			},
		},
		{
			"a queen takes a queen", "4k3/8/8/3q4/3Q4/8/8/4K3 w - - 0 1", "d4d5",
			Changes{
				[2]PieceSquare{{chess.WhiteQueen, chess.D4}, {chess.BlackQueen, chess.D5}},
				[2]PieceSquare{{chess.WhiteQueen, chess.D5}, noChange},
			},
		},
		{
			"en passant", "8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1", "e4d3",
			Changes{
				[2]PieceSquare{{chess.BlackPawn, chess.E4}, {chess.WhitePawn, chess.D4}},
				[2]PieceSquare{{chess.BlackPawn, chess.D3}, noChange},
			},
		},
		{
			"a knight underpromotion with a capture", "1r2k3/P7/8/8/8/8/8/4K3 w - - 0 1", "a7b8n",
			Changes{
				[2]PieceSquare{{chess.WhitePawn, chess.A7}, {chess.BlackRook, chess.B8}},
				[2]PieceSquare{{chess.WhiteKnight, chess.B8}, noChange},
			},
		},
		{
			"Black castles queenside", "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1", "e8c8",
			Changes{
				[2]PieceSquare{{chess.BlackKing, chess.E8}, {chess.BlackRook, chess.A8}},
				[2]PieceSquare{{chess.BlackKing, chess.C8}, {chess.BlackRook, chess.D8}},
			},
		},
	}
	for _, c := range cases {
		p := mustParse(t, c.fen)
		if got := p.Changes(findMove(t, &p, c.move)); got != c.want {
			t.Errorf("%s: %s gives %+v, want %+v", c.name, c.move, got, c.want)
		}
	}
}

func TestChangesDoNotAllocate(t *testing.T) {
	positions, moves := everyPerftMove(t)
	var sink Changes
	allocs := testing.AllocsPerRun(100, func() {
		for i := range positions {
			for _, m := range moves[i] {
				sink = positions[i].Changes(m)
			}
		}
	})
	if allocs != 0 || sink.Removed[0].Piece == chess.NoPiece {
		t.Fatalf("Changes allocate %v times per run", allocs)
	}
}

func BenchmarkChanges(b *testing.B) {
	positions, moves := everyPerftMove(b)
	var sink Changes
	for b.Loop() {
		for i := range positions {
			for _, m := range moves[i] {
				sink = positions[i].Changes(m)
			}
		}
	}
	if sink.Removed[0].Piece == chess.NoPiece {
		b.Fatal("no move was read")
	}
}
