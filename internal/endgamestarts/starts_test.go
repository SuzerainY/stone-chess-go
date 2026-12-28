package endgamestarts

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	testSeed  = 7
	testCount = 50
	manCount  = 3
)

var endings = []struct {
	name  string
	piece chess.PieceType
}{
	{"KRK", chess.Rook},
	{"KQK", chess.Queen},
}

func parse(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func forEachStart(t *testing.T, check func(t *testing.T, i int, fen string, p *board.Position, piece chess.PieceType)) {
	t.Helper()
	for _, e := range endings {
		t.Run(e.name, func(t *testing.T) {
			starts := Generate(testSeed, testCount, e.piece)
			if len(starts) != testCount {
				t.Fatalf("generated %d starts, want %d", len(starts), testCount)
			}
			for i, fen := range starts {
				p := parse(t, fen)
				check(t, i, fen, &p, e.piece)
			}
		})
	}
}

func TestEveryStartParsesToItself(t *testing.T) {
	forEachStart(t, func(t *testing.T, _ int, fen string, p *board.Position, _ chess.PieceType) {
		if p.FEN() != fen {
			t.Errorf("%q parses and writes back as %q", fen, p.FEN())
		}
	})
}

func TestEveryStartIsTwoKingsAndThePiece(t *testing.T) {
	forEachStart(t, func(t *testing.T, _ int, fen string, p *board.Position, piece chess.PieceType) {
		strong := p.Side()
		men := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
		kings := p.Pieces(chess.WhiteKing) | p.Pieces(chess.BlackKing)
		extra := p.Pieces(chess.NewPiece(strong, piece))
		if men.Count() != manCount || kings.Count() != chess.NumColors || extra.Count() != 1 {
			t.Errorf("%q is not two kings and a %v for the side to move", fen, piece)
		}
	})
}

func TestStrongerSideAlternatesWhiteFirst(t *testing.T) {
	forEachStart(t, func(t *testing.T, i int, fen string, p *board.Position, _ chess.PieceType) {
		if want := chess.Color(i % chess.NumColors); p.Side() != want {
			t.Errorf("start %d %q has %v to move, want %v", i, fen, p.Side(), want)
		}
	})
}

func TestExactlyHalfHaveWhiteStronger(t *testing.T) {
	for _, e := range endings {
		white := 0
		for _, fen := range Generate(testSeed, testCount, e.piece) {
			p := parse(t, fen)
			if p.Pieces(chess.NewPiece(chess.White, e.piece)) != 0 {
				white++
			}
		}
		if white != testCount/2 {
			t.Errorf("%s: White is stronger in %d of %d, want %d", e.name, white, testCount, testCount/2)
		}
	}
}

func TestClocksStartAtZero(t *testing.T) {
	forEachStart(t, func(t *testing.T, _ int, fen string, _ *board.Position, _ chess.PieceType) {
		if !strings.HasSuffix(fen, " - - 0 1") {
			t.Errorf("%q: want no castling, no en passant, halfmove clock 0 and move 1", fen)
		}
	})
}

func TestNoStartRepeats(t *testing.T) {
	for _, e := range endings {
		starts := Generate(testSeed, MaxStarts, e.piece)
		sorted := slices.Clone(starts)
		slices.Sort(sorted)
		if len(slices.Compact(sorted)) != len(starts) {
			t.Errorf("%s: %d starts hold a duplicate", e.name, len(starts))
		}
	}
}

func TestSameSeedGivesTheSameStarts(t *testing.T) {
	for _, e := range endings {
		first, second := Generate(testSeed, testCount, e.piece), Generate(testSeed, testCount, e.piece)
		if !slices.Equal(first, second) {
			t.Errorf("%s: seed %d gave %q, then %q", e.name, testSeed, first, second)
		}
	}
}

func TestDifferentSeedsGiveDifferentStarts(t *testing.T) {
	for _, e := range endings {
		first, second := Generate(testSeed, testCount, e.piece), Generate(testSeed+1, testCount, e.piece)
		if slices.Equal(first, second) {
			t.Errorf("%s: seeds %d and %d both gave %q", e.name, testSeed, testSeed+1, first)
		}
	}
}

func TestEverySquareCanHoldEveryMan(t *testing.T) {
	for _, e := range endings {
		var seen [chess.NumPieces]chess.Bitboard
		for _, fen := range Generate(testSeed, MaxStarts, e.piece) {
			p := parse(t, fen)
			for pc := range chess.Piece(chess.NumPieces) {
				seen[pc] |= p.Pieces(pc)
			}
		}
		for _, pc := range []chess.Piece{
			chess.WhiteKing, chess.BlackKing,
			chess.NewPiece(chess.White, e.piece), chess.NewPiece(chess.Black, e.piece),
		} {
			if seen[pc] != ^chess.Bitboard(0) {
				t.Errorf("%s: %v never stands on %064b", e.name, pc, ^seen[pc])
			}
		}
	}
}

func TestPlacementWritesRunsOfEmptySquares(t *testing.T) {
	tests := []struct {
		squares []chess.Square
		want    string
	}{
		{nil, "8/8/8/8/8/8/8/8"},
		{[]chess.Square{chess.A1}, "8/8/8/8/8/8/8/K7"},
		{[]chess.Square{chess.H8}, "7K/8/8/8/8/8/8/8"},
		{[]chess.Square{chess.D4, chess.E4}, "8/8/8/8/3KK3/8/8/8"},
		{[]chess.Square{chess.A8, chess.H1}, "K7/8/8/8/8/8/8/7K"},
		{[]chess.Square{chess.C4, chess.F4}, "8/8/8/8/2K2K2/8/8/8"},
		{[]chess.Square{chess.A2, chess.C2, chess.H2}, "8/8/8/8/8/8/K1K4K/8"},
	}
	for _, tt := range tests {
		grid := []byte(emptyBoard)
		for _, sq := range tt.squares {
			grid[gridIndex(sq)] = 'K'
		}
		if got := emptyRuns.Replace(string(grid)); got != tt.want {
			t.Errorf("kings on %v write %q, want %q", tt.squares, got, tt.want)
		}
	}
}
