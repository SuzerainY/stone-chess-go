package eval

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	cpwPosition4         = "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1"
	cpwPosition4Mirrored = "r2q1rk1/pP1p2pp/Q4n2/bbp1p3/Np6/1B3NBn/pPPP1PPP/R3K2R b KQ - 0 1"
	castlingOrder        = "KQkq"
)

var testFENs = []string{
	"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	cpwPosition4,
	"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
	"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10",
	"8/8/1k6/2b5/2pP4/8/5K2/8 b - d3 0 1",
	"8/8/8/4k3/8/8/8/R3K3 w Q - 0 1",
}

func mustParse(t testing.TB, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mirroredFEN(fen string) string {
	fields := strings.Fields(fen)
	ranks := strings.Split(fields[0], "/")
	slices.Reverse(ranks)
	fields[0] = swapCase(strings.Join(ranks, "/"))
	fields[1] = map[string]string{"w": "b", "b": "w"}[fields[1]]
	fields[2] = mirroredCastling(fields[2])
	fields[3] = mirroredEnPassant(fields[3])
	return strings.Join(fields, " ")
}

func swapCase(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	}, s)
}

func mirroredCastling(rights string) string {
	letters := []rune(swapCase(rights))
	slices.SortFunc(letters, func(a, b rune) int {
		return strings.IndexRune(castlingOrder, a) - strings.IndexRune(castlingOrder, b)
	})
	return string(letters)
}

func mirroredEnPassant(square string) string {
	return strings.NewReplacer("3", "6", "6", "3").Replace(square)
}

func TestMirroredFENMatchesThePublishedMirrorOfCPWPosition4(t *testing.T) {
	if got, want := mustParse(t, mirroredFEN(cpwPosition4)), mustParse(t, cpwPosition4Mirrored); got != want {
		t.Fatalf("mirroredFEN(%q) = %q, want %q", cpwPosition4, got.FEN(), want.FEN())
	}
}

func TestMirroringTwiceGivesTheSamePosition(t *testing.T) {
	for _, fen := range testFENs {
		if got, want := mustParse(t, mirroredFEN(mirroredFEN(fen))), mustParse(t, fen); got != want {
			t.Fatalf("mirroring %q twice gives %q", fen, got.FEN())
		}
	}
}
