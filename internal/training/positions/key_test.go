package positions

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

var keyFENs = []string{
	startFEN,
	"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
	"r2q1rk1/pP1p2pp/Q4n2/bbp1p3/Np6/1B3NBn/pPPP1PPP/R3K2R b KQ - 0 1",
	"4k3/8/8/3pP3/8/8/8/4K2R w K d6 0 1",
	"4k3/8/8/8/3Pp3/8/8/4K3 b - d3 0 1",
}

func keyOfPosition(t *testing.T, fen string) string {
	t.Helper()
	p := positionOf(t, fen)
	return keyOf(p.FEN(), p.Side())
}

func TestMirroringAnEPDTwiceGivesItBack(t *testing.T) {
	for _, fen := range keyFENs {
		epd := epdOf(fen)
		if got := mirroredEPD(mirroredEPD(epd)); got != epd {
			t.Errorf("%q mirrored twice = %q", epd, got)
		}
	}
}

func TestTheMirrorOfCPWPosition4IsItsPublishedMirror(t *testing.T) {
	got := mirroredEPD(epdOf(keyFENs[2]))
	if want := epdOf(keyFENs[3]); got != want {
		t.Errorf("mirror = %q, want %q", got, want)
	}
}

func TestAPositionAndItsColourFlipShareAKey(t *testing.T) {
	for _, fen := range keyFENs {
		flipped := mirroredEPD(epdOf(fen))
		if got, want := keyOfPosition(t, flipped), keyOfPosition(t, fen); got != want {
			t.Errorf("key of the flip of %q = %q, want %q", fen, got, want)
		}
	}
}

func TestEveryKeyHasWhiteToMove(t *testing.T) {
	for _, fen := range keyFENs {
		p := positionOf(t, fen)
		key := positionOf(t, keyOfPosition(t, fen))
		if key.Side() != chess.White || key.Occupancy(chess.White).Count() != p.Occupancy(p.Side()).Count() {
			t.Errorf("key of %q = %q, want the position seen with White to move", fen, key.FEN())
		}
	}
}

func TestTheKeyIgnoresTheClocks(t *testing.T) {
	if keyOfPosition(t, "4k3/8/8/8/8/8/8/4K2R w K - 0 1") != keyOfPosition(t, "4k3/8/8/8/8/8/8/4K2R w K - 31 60") {
		t.Error("the clocks changed the key")
	}
}

func TestAnEnPassantSquareWithNoLegalCaptureIsNotInTheKey(t *testing.T) {
	p := board.StartPosition()
	m, err := notation.ParseUCI(&p, "e2e4")
	if err != nil {
		t.Fatal(err)
	}
	p.Make(m)
	want := keyOfPosition(t, "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq - 0 1")
	if got := keyOf(p.FEN(), p.Side()); got != want {
		t.Errorf("key after 1.e4 = %q, want %q", got, want)
	}
}

func TestAPositionWithAUsableEnPassantSquareHasAnotherKey(t *testing.T) {
	if keyOfPosition(t, keyFENs[4]) == keyOfPosition(t, "4k3/8/8/3pP3/8/8/8/4K2R w K - 0 1") {
		t.Error("a usable en passant square was left out of the key")
	}
}
