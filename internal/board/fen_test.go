package board

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func mustParse(t testing.TB, fen string) Position {
	t.Helper()
	p, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("ParseFEN(%q): %v", fen, err)
	}
	return p
}

type startObservations struct {
	e1, d8, e4         chess.Piece
	pieces             int
	side               chess.Color
	castling           CastlingRights
	ep                 chess.Square
	halfmove, fullmove uint16
	hashFromScratch    bool
}

func TestParseFENReadsEveryFieldOfTheStartPosition(t *testing.T) {
	p := mustParse(t, startFEN)
	checkInvariants(t, &p)
	got := startObservations{
		p.board[chess.E1], p.board[chess.D8], p.board[chess.E4], p.occupied().Count(),
		p.side, p.castling, p.ep, p.halfmove, p.fullmove, p.hash == p.computeHash(),
	}
	want := startObservations{
		chess.WhiteKing, chess.BlackQueen, chess.NoPiece, 32,
		chess.White, WhiteKingside | WhiteQueenside | BlackKingside | BlackQueenside, chess.NoSquare, 0, 1, true,
	}
	if got != want {
		t.Fatalf("start position reads as %+v, want %+v", got, want)
	}
}

var rejectionCases = []struct {
	name string
	fen  string
	err  error
}{
	{"three fields", "4k3/8/8/8/8/8/8/4K3 w -", ErrFieldCount},
	{"seven fields", "4k3/8/8/8/8/8/8/4K3 w - - 0 1 x", ErrFieldCount},
	{"seven ranks", "4k3/8/8/8/8/8/4K3 w - - 0 1", ErrPlacement},
	{"a rank of nine squares", "4k4/8/8/8/8/8/8/4K3 w - - 0 1", ErrPlacement},
	{"a rank of seven squares", "4k2/8/8/8/8/8/8/4K3 w - - 0 1", ErrPlacement},
	{"a piece past the h file", "4k3/8/8/8/8/8/8/4K3P w - - 0 1", ErrPlacement},
	{"an unknown piece letter", "4k3/8/8/8/8/8/8/4K2X w - - 0 1", ErrPlacement},
	{"a dot instead of a piece", "4k3/8/8/8/8/8/8/4K2. w - - 0 1", ErrPlacement},
	{"a zero count of empty squares", "4k3/08/8/8/8/8/8/4K3 w - - 0 1", ErrPlacement},
	{"a side to move other than w or b", "4k3/8/8/8/8/8/8/4K3 W - - 0 1", ErrSideToMove},
	{"a repeated castling right", "r3k2r/8/8/8/8/8/8/R3K2R w KQkqK - 0 1", ErrCastling},
	{"an unknown castling letter", "r3k2r/8/8/8/8/8/8/R3K2R w KX - 0 1", ErrCastling},
	{"an en passant square on rank 3 with White to move", "4k3/8/8/8/4P3/8/8/4K3 w - e3 0 1", ErrEnPassant},
	{"an en passant square on rank 5", "4k3/8/8/4p3/8/8/8/4K3 w - e5 0 1", ErrEnPassant},
	{"an en passant square off the board", "4k3/8/8/8/8/8/8/4K3 w - i6 0 1", ErrEnPassant},
	{"a negative halfmove clock", "4k3/8/8/8/8/8/8/4K3 w - - -1 1", ErrClock},
	{"a halfmove clock above 65535", "4k3/8/8/8/8/8/8/4K3 w - - 65536 1", ErrClock},
	{"a fullmove number that is not a number", "4k3/8/8/8/8/8/8/4K3 w - - 0 x", ErrClock},
	{"no white king", "4k3/8/8/8/8/8/8/8 w - - 0 1", ErrIllegalPosition},
	{"two black kings", "3kk3/8/8/8/8/8/8/4K3 w - - 0 1", ErrIllegalPosition},
	{"a white pawn on rank 8", "P3k3/8/8/8/8/8/8/4K3 w - - 0 1", ErrIllegalPosition},
	{"a black pawn on rank 1", "4k3/8/8/8/8/8/8/p3K3 w - - 0 1", ErrIllegalPosition},
	{"nine white pawns", "4k3/8/8/8/8/P7/PPPPPPPP/4K3 w - - 0 1", ErrIllegalPosition},
	{"a second queen with all eight pawns", "4k3/8/8/8/8/8/PPPPPPPP/QQ2K3 w - - 0 1", ErrIllegalPosition},
	{"three knights with all eight pawns", "4k3/8/8/8/8/8/PPPPPPPP/NNN1K3 w - - 0 1", ErrIllegalPosition},
	{"the side not to move in check", "4k3/8/8/8/8/8/8/4K2r b - - 0 1", ErrIllegalPosition},
	{"three pieces giving check", "k3r3/8/5n2/8/4K3/8/8/1b6 w - - 0 1", ErrIllegalPosition},
	{"adjacent kings", "8/8/8/8/8/8/8/3kK3 w - - 0 1", ErrIllegalPosition},
}

func TestParseFENRejects(t *testing.T) {
	for _, c := range rejectionCases {
		if _, err := ParseFEN(c.fen); !errors.Is(err, c.err) {
			t.Errorf("%s: ParseFEN(%q) = %v, want %v", c.name, c.fen, err, c.err)
		}
	}
}

func TestParseFENErrorsNameTheInput(t *testing.T) {
	const fen = "4k3/8/8/8/8/8/8/4K3 x - - 0 1"
	if _, err := ParseFEN(fen); err == nil || !strings.Contains(err.Error(), `"`+fen+`"`) {
		t.Fatalf("ParseFEN(%q) = %v, want an error quoting the input", fen, err)
	}
}

var normalisationCases = []struct {
	name, fen, want string
}{
	{
		"a castling right without its rook is dropped",
		"4k3/8/8/8/8/8/8/4K3 w K - 0 1", "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
	},
	{
		"a castling right with the king off its square is dropped",
		"4k3/8/8/8/8/8/8/3K3R w K - 0 1", "4k3/8/8/8/8/8/8/3K3R w - - 0 1",
	},
	{
		"only the castling rights that match the placement are kept",
		"r3k3/8/8/8/8/8/8/R3K2R w KQkq - 0 1", "r3k3/8/8/8/8/8/8/R3K2R w KQq - 0 1",
	},
	{
		"castling rights in any order",
		"r3k2r/8/8/8/8/8/8/R3K2R w qkQK - 0 1", "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
	},
	{
		"an en passant square no pawn can capture to is cleared",
		"4k3/8/8/4p3/8/8/8/4K3 w - e6 0 1", "4k3/8/8/4p3/8/8/8/4K3 w - - 0 1",
	},
	{
		"an en passant square with no pawn in front of it is cleared",
		"4k3/8/8/3P4/8/8/8/4K3 w - e6 0 1", "4k3/8/8/3P4/8/8/8/4K3 w - - 0 1",
	},
	{
		"an en passant square whose pawn's start square is occupied is cleared",
		"4k3/4p3/8/3Pp3/8/8/8/4K3 w - e6 0 1", "4k3/4p3/8/3Pp3/8/8/8/4K3 w - - 0 1",
	},
	{
		"an occupied en passant square is cleared",
		"4k3/8/4n3/3Pp3/8/8/8/4K3 w - e6 0 1", "4k3/8/4n3/3Pp3/8/8/8/4K3 w - - 0 1",
	},
	{
		"an en passant capture that exposes the king along the rank is cleared",
		"3k4/8/8/K1Pp3r/8/8/8/8 w - d6 0 1", "3k4/8/8/K1Pp3r/8/8/8/8 w - - 0 1",
	},
	{
		"an en passant capture by a pinned pawn is cleared",
		"4r1k1/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "4r1k1/8/8/3pP3/8/8/8/4K3 w - - 0 1",
	},
	{
		"an en passant capture that leaves a discovered check unanswered is cleared",
		"3bk3/8/8/3Pp3/7K/8/8/8 w - e6 0 1", "3bk3/8/8/3Pp3/7K/8/8/8 w - - 0 1",
	},
	{
		"missing clocks become 0 and 1",
		"4k3/8/8/8/8/8/8/4K3 w - -", "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
	},
	{
		"a missing fullmove number becomes 1",
		"4k3/8/8/8/8/8/8/4K3 w - - 7", "4k3/8/8/8/8/8/8/4K3 w - - 7 1",
	},
	{
		"fullmove number 0 becomes 1",
		"4k3/8/8/8/8/8/8/4K3 w - - 0 0", "4k3/8/8/8/8/8/8/4K3 w - - 0 1",
	},
}

func TestParseFENNormalises(t *testing.T) {
	for _, c := range normalisationCases {
		if got, want := mustParse(t, c.fen), mustParse(t, c.want); got != want {
			t.Errorf("%s: ParseFEN(%q) differs from ParseFEN(%q)", c.name, c.fen, c.want)
		}
	}
}

var acceptanceCases = []struct {
	name  string
	fen   string
	check func(Position) bool
}{
	{
		"a halfmove clock above 100",
		"4k3/8/8/8/8/8/8/4K3 w - - 150 80",
		func(p Position) bool { return p.halfmove == 150 && p.fullmove == 80 },
	},
	{
		"a double check",
		"4r1k1/8/8/8/8/3n4/8/4K3 w - - 0 1",
		func(p Position) bool { return p.checkers(chess.White).Count() == 2 },
	},
	{
		"a double check no move could give",
		"4r1k1/8/8/8/8/8/8/r3K3 w - - 0 1",
		func(p Position) bool { return p.checkers(chess.White).Count() == 2 },
	},
	{
		"an en passant square with a legal capture, kept and hashed",
		"4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1",
		func(p Position) bool { return p.ep == chess.E6 && p.hash == p.computeHash() },
	},
	{
		"an en passant capture that takes the checking pawn",
		"4k3/8/8/3Pp3/5K2/8/8/8 w - e6 0 1",
		func(p Position) bool { return p.ep == chess.E6 },
	},
	{
		"an en passant square on rank 3 with Black to move",
		"4k3/8/8/8/3pP3/8/8/4K3 b - e3 0 1",
		func(p Position) bool { return p.ep == chess.E3 },
	},
	{
		"an en passant square kept by the free capturer when the other is pinned",
		"4r1k1/8/8/2PpP3/8/8/8/4K3 w - d6 0 1",
		func(p Position) bool { return p.ep == chess.D6 },
	},
	{
		"an en passant square kept when the first capturer tried is pinned",
		"2r3k1/8/8/2PpP3/8/8/8/2K5 w - d6 0 1",
		func(p Position) bool { return p.ep == chess.D6 },
	},
	{
		"a halfmove clock beside an en passant square, both kept as given",
		"4k3/8/8/3Pp3/8/8/8/4K3 w - e6 5 1",
		func(p Position) bool { return p.ep == chess.E6 && p.halfmove == 5 },
	},
}

func TestParseFENAccepts(t *testing.T) {
	for _, c := range acceptanceCases {
		if p := mustParse(t, c.fen); !c.check(p) {
			t.Errorf("%s: ParseFEN(%q) = %+v", c.name, c.fen, p)
		}
	}
}

func TestEnPassantKeysDifferWhenTheSquareIsKept(t *testing.T) {
	with := mustParse(t, "4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1")
	without := mustParse(t, "4k3/8/8/3Pp3/8/8/8/4K3 w - - 0 1")
	if with.hash == without.hash {
		t.Fatal("a kept en passant square does not change the hash")
	}
}

func TestParseFENAcceptsEveryPerftPosition(t *testing.T) {
	for _, fen := range perftFENs {
		p := mustParse(t, fen)
		checkInvariants(t, &p)
		if p.hash != p.computeHash() {
			t.Errorf("ParseFEN(%q): hash %#016x, from scratch %#016x", fen, p.hash, p.computeHash())
		}
	}
}

func TestParseFENKeepsTheEnPassantSquaresOfThePerftPositions(t *testing.T) {
	for _, c := range []struct {
		fen string
		ep  chess.Square
	}{
		{"8/8/1k6/2b5/2pP4/8/5K2/8 b - d3 0 1", chess.D3},
		{"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1", chess.D3},
	} {
		if p := mustParse(t, c.fen); p.ep != c.ep {
			t.Errorf("ParseFEN(%q): ep %v, want %v", c.fen, p.ep, c.ep)
		}
	}
}

var perftFENs = []string{
	startFEN,
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
	"r2q1rk1/pP1p2pp/Q4n2/bbp1p3/Np6/1B3NBn/pPPP1PPP/R3K2R b KQ - 0 1",
	"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10",
	"3k4/3p4/8/K1P4r/8/8/8/8 b - - 0 1",
	"8/8/4k3/8/2p5/8/B2P2K1/8 w - - 0 1",
	"8/8/1k6/2b5/2pP4/8/5K2/8 b - d3 0 1",
	"5k2/8/8/8/8/8/8/4K2R w K - 0 1",
	"3k4/8/8/8/8/8/8/R3K3 w Q - 0 1",
	"r3k2r/1b4bq/8/8/8/8/7B/R3K2R w KQkq - 0 1",
	"r3k2r/8/3Q4/8/8/5q2/8/R3K2R b KQkq - 0 1",
	"2K2r2/4P3/8/8/8/8/8/3k4 w - - 0 1",
	"8/8/1P2K3/8/2n5/1q6/8/5k2 b - - 0 1",
	"4k3/1P6/8/8/8/8/K7/8 w - - 0 1",
	"8/P1k5/K7/8/8/8/8/8 w - - 0 1",
	"K1k5/8/P7/8/8/8/8/8 w - - 0 1",
	"8/k1P5/8/1K6/8/8/8/8 w - - 0 1",
	"8/8/2k5/5q2/5n2/8/5K2/8 b - - 0 1",
	"k7/8/8/8/8/3n4/8/r3K2R w K - 0 1",
	"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1",
}

var sentinels = []error{
	ErrFieldCount, ErrPlacement, ErrSideToMove, ErrCastling, ErrEnPassant, ErrClock, ErrIllegalPosition,
}

func canonicalFENs() []string {
	fens := append([]string(nil), perftFENs...)
	for _, c := range normalisationCases {
		fens = append(fens, c.want)
	}
	for _, c := range acceptanceCases {
		fens = append(fens, c.fen)
	}
	return fens
}

func fuzzSeeds() []string {
	seeds := canonicalFENs()
	for _, c := range normalisationCases {
		seeds = append(seeds, c.fen)
	}
	for _, c := range rejectionCases {
		seeds = append(seeds, c.fen)
	}
	return seeds
}

func checkRoundTrip(t *testing.T, p *Position) {
	t.Helper()
	s := p.FEN()
	q, err := ParseFEN(s)
	if err != nil {
		t.Fatalf("the written FEN %q does not parse: %v", s, err)
	}
	if q != *p {
		t.Fatalf("the written FEN %q parses to %+v, want %+v", s, q, *p)
	}
	if again := q.FEN(); again != s {
		t.Fatalf("the written FEN %q is written again as %q", s, again)
	}
}

func checkWrapsASentinel(t *testing.T, s string, err error) {
	t.Helper()
	for _, sentinel := range sentinels {
		if errors.Is(err, sentinel) {
			return
		}
	}
	t.Fatalf("ParseFEN(%q) = %v, which wraps no sentinel", s, err)
}

func TestFENWritesACanonicalFENBackUnchanged(t *testing.T) {
	for _, fen := range canonicalFENs() {
		if p := mustParse(t, fen); p.FEN() != fen {
			t.Errorf("ParseFEN(%q).FEN() = %q", fen, p.FEN())
		}
	}
}

func TestFENWritesTheNormalisedForm(t *testing.T) {
	for _, c := range normalisationCases {
		if p := mustParse(t, c.fen); p.FEN() != c.want {
			t.Errorf("%s: ParseFEN(%q).FEN() = %q, want %q", c.name, c.fen, p.FEN(), c.want)
		}
	}
}

func TestFENRoundTripsEveryAcceptedFEN(t *testing.T) {
	for _, fen := range canonicalFENs() {
		p := mustParse(t, fen)
		checkRoundTrip(t, &p)
	}
	for _, c := range normalisationCases {
		p := mustParse(t, c.fen)
		checkRoundTrip(t, &p)
	}
}

func TestEveryRejectionWrapsASentinel(t *testing.T) {
	for _, c := range rejectionCases {
		_, err := ParseFEN(c.fen)
		checkWrapsASentinel(t, c.fen, err)
	}
}

func FuzzParseFEN(f *testing.F) {
	for _, s := range fuzzSeeds() {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		p, err := ParseFEN(s)
		if err != nil {
			checkWrapsASentinel(t, s, err)
			return
		}
		checkInvariants(t, &p)
		if p.hash != p.computeHash() {
			t.Fatalf("ParseFEN(%q): hash %#016x, from scratch %#016x", s, p.hash, p.computeHash())
		}
		checkRoundTrip(t, &p)
	})
}
