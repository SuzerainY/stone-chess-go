package board

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type placement struct {
	pc chess.Piece
	sq chess.Square
}

func positionWith(pieces ...placement) Position {
	p := emptyPosition()
	for _, x := range pieces {
		p.put(x.pc, x.sq)
	}
	return p
}

func checkInvariants(t *testing.T, p *Position) {
	t.Helper()
	var pieces [chess.NoPiece + 1]chess.Bitboard
	var colors [chess.NumColors]chess.Bitboard
	for sq := range chess.NoSquare {
		if pc := p.board[sq]; pc != chess.NoPiece {
			pieces[pc] |= sq.Bitboard()
			colors[pc.Color()] |= sq.Bitboard()
		}
	}
	if pieces != p.pieces || colors != p.colors {
		t.Fatalf("bitboards disagree with the mailbox: pieces %v colours %v, mailbox gives %v %v",
			p.pieces, p.colors, pieces, colors)
	}
}

func TestEmptyPositionHasNoPiecesAndNoEnPassantSquare(t *testing.T) {
	p := emptyPosition()
	checkInvariants(t, &p)
	if p.occupied() != 0 || p.ep != chess.NoSquare || p.side != chess.White || p.castling != 0 ||
		p.halfmove != 0 || p.fullmove != 1 {
		t.Fatalf("empty position = %+v", p)
	}
}

func TestPutKeepsTheMailboxAndBitboardsInAgreement(t *testing.T) {
	p := positionWith(
		placement{chess.WhiteKing, chess.E1},
		placement{chess.BlackKing, chess.E8},
		placement{chess.WhiteKnight, chess.G1},
		placement{chess.BlackPawn, chess.D5},
	)
	checkInvariants(t, &p)
	if p.board[chess.G1] != chess.WhiteKnight || p.board[chess.D5] != chess.BlackPawn ||
		p.board[chess.E4] != chess.NoPiece {
		t.Fatalf("mailbox g1 %v d5 %v e4 %v", p.board[chess.G1], p.board[chess.D5], p.board[chess.E4])
	}
	if p.occupied().Count() != 4 {
		t.Fatalf("%d squares occupied, want 4", p.occupied().Count())
	}
}

func TestPositionsBuiltInAnyOrderAreEqual(t *testing.T) {
	a := positionWith(placement{chess.WhiteRook, chess.A1}, placement{chess.BlackQueen, chess.D8})
	b := positionWith(placement{chess.BlackQueen, chess.D8}, placement{chess.WhiteRook, chess.A1})
	if a != b {
		t.Fatal("the same pieces placed in a different order give unequal positions")
	}
}

func TestRemoveFromAnEmptySquareChangesNothing(t *testing.T) {
	p := mustParse(t, startFEN)
	before := p
	p.remove(chess.E4)
	if p != before {
		t.Fatal("removing from an empty square changes the position")
	}
}

func TestRemoveTakesWhateverPieceIsOnTheSquare(t *testing.T) {
	p := mustParse(t, startFEN)
	p.remove(chess.E2)
	checkInvariants(t, &p)
	if p.board[chess.E2] != chess.NoPiece || p.occupied().Has(chess.E2) {
		t.Fatal("e2 is still occupied after removing its pawn")
	}
}

func TestPuttingNoPieceOnAnEmptySquareChangesNothing(t *testing.T) {
	p := mustParse(t, startFEN)
	before := p
	p.put(chess.NoPiece, chess.E4)
	if p != before {
		t.Fatal("putting NoPiece on an empty square changes the position")
	}
}

func TestPiecesAndSideReportThePosition(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/3PP3/4K3 b - - 0 1")
	if got, want := p.Pieces(chess.WhitePawn), chess.D2.Bitboard()|chess.E2.Bitboard(); got != want {
		t.Fatalf("Pieces(WhitePawn) = %v, want %v", got, want)
	}
	if got := p.Pieces(chess.BlackPawn); got != 0 {
		t.Fatalf("Pieces(BlackPawn) = %v, want none", got)
	}
	if got := p.Side(); got != chess.Black {
		t.Fatalf("Side() = %v, want Black", got)
	}
}

func TestHalfmoveIsTheFiftyMoveClock(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/3PP3/4K3 b - - 37 60")
	if got := p.Halfmove(); got != 37 {
		t.Fatalf("Halfmove() = %d, want 37", got)
	}
	p.Make(findMove(t, &p, "e8f8"))
	if got := p.Halfmove(); got != 38 {
		t.Fatalf("after a king move Halfmove() = %d, want 38", got)
	}
}

func TestCastlingIsTheRightsTheFENGivesAndThePlacementAllows(t *testing.T) {
	cases := []struct {
		fen  string
		want CastlingRights
	}{
		{"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1", WhiteKingside | WhiteQueenside | BlackKingside | BlackQueenside},
		{"r3k2r/8/8/8/8/8/8/R3K2R w Kq - 0 1", WhiteKingside | BlackQueenside},
		{"r3k2r/8/8/8/8/8/8/R3K1R1 w KQkq - 0 1", WhiteQueenside | BlackKingside | BlackQueenside},
		{"r3k2r/8/8/8/8/8/8/R3K2R w - - 0 1", NoCastling},
	}
	for _, c := range cases {
		p := mustParse(t, c.fen)
		if got := p.Castling(); got != c.want {
			t.Errorf("%s: Castling() = %04b, want %04b", c.fen, got, c.want)
		}
	}
}

func TestOccupancyIsTheSquaresOfEachColour(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/3PP3/4K3 b - - 0 1")
	if got, want := p.Occupancy(chess.White), chess.D2.Bitboard()|chess.E2.Bitboard()|chess.E1.Bitboard(); got != want {
		t.Fatalf("Occupancy(White) = %v, want %v", got, want)
	}
	if got, want := p.Occupancy(chess.Black), chess.E8.Bitboard(); got != want {
		t.Fatalf("Occupancy(Black) = %v, want %v", got, want)
	}
}

func TestPieceOnReadsTheMailbox(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/3PP3/4K3 b - - 0 1")
	pieces := map[chess.Square]chess.Piece{
		chess.D2: chess.WhitePawn, chess.E8: chess.BlackKing, chess.D4: chess.NoPiece,
	}
	for sq, want := range pieces {
		if got := p.PieceOn(sq); got != want {
			t.Fatalf("PieceOn(%v) = %v, want %v", sq, got, want)
		}
	}
}
