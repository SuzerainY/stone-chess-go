package notation

import (
	"errors"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	startFEN      = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	castlingFEN   = "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	enPassantFEN  = "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1"
	promotionFEN  = "3r3k/4P3/8/8/8/8/8/4K3 w - - 0 1"
	twoKnightsFEN = "4k3/8/8/8/8/8/8/1N3N1K w - - 0 1"
	twoRooksFEN   = "4k3/8/8/R7/8/8/8/R6K w - - 0 1"
	threeQueenFEN = "8/7k/8/8/8/Q7/8/Q1Q4K w - - 0 1"
	pinnedFEN     = "4k3/4r3/8/8/8/8/4N3/1N2K3 w - - 0 1"
	foolsMateFEN  = "rnbqkbnr/pppp1ppp/8/4p3/6P1/5P2/PPPPP2P/RNBQKBNR b KQkq g3 0 2"
	kiwipeteFEN   = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
	underpromoFEN = "n1n5/PPPk4/8/8/8/8/4Kppp/5N1N b - - 0 1"
)

func position(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatalf("ParseFEN(%q): %v", fen, err)
	}
	return p
}

func legalMove(t *testing.T, p *board.Position, text string) chess.Move {
	t.Helper()
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if m.String() == text {
			return m
		}
	}
	t.Fatalf("%s: %s is not a legal move", p.FEN(), text)
	return 0
}

func TestSANWritesEachKindOfMove(t *testing.T) {
	cases := []struct {
		name, fen, move, san string
	}{
		{"pawn push", startFEN, "e2e4", "e4"},
		{"knight move", startFEN, "g1f3", "Nf3"},
		{"kingside castling", castlingFEN, "e1g1", "O-O"},
		{"queenside castling", castlingFEN, "e1c1", "O-O-O"},
		{"capture with check", castlingFEN, "a1a8", "Rxa8+"},
		{"en passant", enPassantFEN, "e5d6", "exd6"},
		{"promotion with check", promotionFEN, "e7e8q", "e8=Q+"},
		{"capturing underpromotion", promotionFEN, "e7d8n", "exd8=N"},
		{"file disambiguation", twoKnightsFEN, "b1d2", "Nbd2"},
		{"other file disambiguation", twoKnightsFEN, "f1d2", "Nfd2"},
		{"rank disambiguation", twoRooksFEN, "a1a3", "R1a3"},
		{"other rank disambiguation", twoRooksFEN, "a5a3", "R5a3"},
		{"square disambiguation", threeQueenFEN, "a1b2", "Qa1b2"},
		{"rank where the file is shared", threeQueenFEN, "a3b2", "Q3b2"},
		{"file where the rank is shared", threeQueenFEN, "c1b2", "Qcb2"},
		{"pinned rival needs no disambiguation", pinnedFEN, "b1c3", "Nc3"},
		{"checkmate", foolsMateFEN, "d8h4", "Qh4#"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := position(t, c.fen)
			if got := SAN(&p, legalMove(t, &p, c.move)); got != c.san {
				t.Errorf("SAN(%s, %s) = %q, want %q", c.fen, c.move, got, c.san)
			}
		})
	}
}

func TestParseSANIgnoresCheckAndAnnotationSuffixes(t *testing.T) {
	p := position(t, foolsMateFEN)
	want := legalMove(t, &p, "d8h4")
	for _, text := range []string{"Qh4", "Qh4#", "Qh4+", "Qh4#!", "Qh4!?"} {
		if got, err := ParseSAN(&p, text); err != nil || got != want {
			t.Errorf("ParseSAN(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
}

func TestParseSANRejectsTextThatIsNotALegalMovesSAN(t *testing.T) {
	cases := []struct {
		name, fen, text string
	}{
		{"illegal move", startFEN, "e5"},
		{"missing disambiguation", twoKnightsFEN, "Nd2"},
		{"needless disambiguation", startFEN, "Ngf3"},
		{"lower-case promotion", promotionFEN, "e8=q"},
		{"castling with zeros", castlingFEN, "0-0"},
		{"long algebraic", startFEN, "e2e4"},
		{"empty", startFEN, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := position(t, c.fen)
			if m, err := ParseSAN(&p, c.text); !errors.Is(err, ErrNoSuchMove) {
				t.Errorf("ParseSAN(%q) = %v, %v; want ErrNoSuchMove", c.text, m, err)
			}
		})
	}
}

func TestEveryLegalMoveHasAUniqueSANThatParsesBack(t *testing.T) {
	fens := []string{startFEN, castlingFEN, enPassantFEN, promotionFEN, threeQueenFEN, kiwipeteFEN, underpromoFEN}
	for _, fen := range fens {
		p := position(t, fen)
		var list board.MoveList
		p.GenerateLegal(&list)
		seen := map[string]chess.Move{}
		for _, m := range list.Moves() {
			san := SAN(&p, m)
			if other, ok := seen[san]; ok {
				t.Errorf("%s: %s and %s both write %q", fen, other, m, san)
			}
			seen[san] = m
			if got, err := ParseSAN(&p, san); err != nil || got != m {
				t.Errorf("%s: ParseSAN(%q) = %v, %v; want %v", fen, san, got, err, m)
			}
		}
	}
}

func TestSANLeavesThePositionUnchanged(t *testing.T) {
	p := position(t, kiwipeteFEN)
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		SAN(&p, m)
		if p.FEN() != kiwipeteFEN {
			t.Fatalf("after SAN(%s) the position is %s", m, p.FEN())
		}
	}
}
