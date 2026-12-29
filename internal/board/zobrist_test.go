package board

import (
	"fmt"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type namedKey struct {
	name string
	key  uint64
}

func randomKeys() []namedKey {
	var all []namedKey
	for p := range chess.NoPiece {
		for sq := range chess.NoSquare {
			all = append(all, namedKey{fmt.Sprintf("piece %v on %v", p, sq), keys.pieces[p][sq]})
		}
	}
	for rights := 1; rights < castlingCombinations; rights++ {
		all = append(all, namedKey{fmt.Sprintf("castling %04b", rights), keys.castling[rights]})
	}
	for sq := range chess.NoSquare {
		all = append(all, namedKey{fmt.Sprintf("en passant on %v", sq), keys.enPassant[sq]})
	}
	return append(all, namedKey{"side to move", keys.side})
}

func TestZobristKeysAreNonZeroAndDistinct(t *testing.T) {
	const want = chess.NumPieces*chess.NumSquares + castlingCombinations - 1 + chess.NumSquares + 1
	all := randomKeys()
	if len(all) != want {
		t.Fatalf("%d keys, want %d", len(all), want)
	}
	seen := map[uint64]string{}
	for _, k := range all {
		if k.key == 0 {
			t.Errorf("%s has key 0", k.name)
		}
		if other, ok := seen[k.key]; ok {
			t.Errorf("%s and %s share key %#016x", other, k.name, k.key)
		}
		seen[k.key] = k.name
	}
}

func TestZobristNoneEntriesAreZero(t *testing.T) {
	for sq := range chess.NoSquare {
		if k := keys.pieces[chess.NoPiece][sq]; k != 0 {
			t.Errorf("no piece on %v has key %#016x, want 0", sq, k)
		}
	}
	if keys.castling[0] != 0 {
		t.Errorf("no castling rights has key %#016x, want 0", keys.castling[0])
	}
	if keys.enPassant[chess.NoSquare] != 0 {
		t.Errorf("no en passant square has key %#016x, want 0", keys.enPassant[chess.NoSquare])
	}
}

func TestStandardHashesStayPinned(t *testing.T) {
	cases := []struct {
		fen  string
		hash uint64
	}{
		{startFEN, 0xd98a001a8524aedf},
		{"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 0x8b4449ff77fe6386},
		{"r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1", 0x51553ac8ce687d5f},
		{"2kr3r/8/8/8/8/8/8/R3K2R w KQ - 1 2", 0x37bd10183a86ed74},
	}
	for _, c := range cases {
		if got := mustParse(t, c.fen).hash; got != c.hash {
			t.Errorf("%q hashes to %#016x, want %#016x", c.fen, got, c.hash)
		}
	}
}

func TestHashOfAnEmptyBoardWithWhiteToMoveIsZero(t *testing.T) {
	p := emptyPosition()
	if h := p.computeHash(); h != 0 {
		t.Fatalf("hash = %#016x, want 0", h)
	}
}

func TestHashIsTheXorOfTheKeysOfEveryPart(t *testing.T) {
	p := positionWith(placement{chess.WhiteKnight, chess.G1}, placement{chess.BlackKing, chess.E8})
	p.side, p.castling, p.ep = chess.Black, 0b0011, chess.E3
	want := keys.pieces[chess.WhiteKnight][chess.G1] ^ keys.pieces[chess.BlackKing][chess.E8] ^
		keys.side ^ keys.castling[0b0011] ^ keys.enPassant[chess.E3]
	if got := p.computeHash(); got != want {
		t.Fatalf("hash = %#016x, want %#016x", got, want)
	}
}

func TestHashChangesWithEveryPartButNotWithTheClocks(t *testing.T) {
	base := positionWith(placement{chess.WhiteKing, chess.E1}, placement{chess.BlackKing, chess.E8})
	changes := map[string]func(*Position){
		"a piece added":            func(p *Position) { p.put(chess.WhitePawn, chess.E4) },
		"black to move":            func(p *Position) { p.side = chess.Black },
		"castling rights":          func(p *Position) { p.castling = 0b1000 },
		"an en passant square":     func(p *Position) { p.ep = chess.D6 },
		"the same piece elsewhere": func(p *Position) { p.pieces[chess.WhiteKing] = chess.D1.Bitboard() },
	}
	for name, change := range changes {
		p := base
		change(&p)
		if p.computeHash() == base.computeHash() {
			t.Errorf("%s leaves the hash unchanged", name)
		}
	}
	clocks := base
	clocks.halfmove, clocks.fullmove = 57, 30
	if clocks.computeHash() != base.computeHash() {
		t.Error("the clocks change the hash")
	}
}

func TestKeyIsTheIncrementalHashAndIgnoresMoveOrder(t *testing.T) {
	viaKnights := mustParse(t, startFEN)
	viaPawns := mustParse(t, startFEN)
	for _, text := range []string{"g1f3", "g8f6", "e2e4", "e7e5"} {
		viaKnights.Make(findMove(t, &viaKnights, text))
	}
	for _, text := range []string{"e2e4", "e7e5", "g1f3", "g8f6"} {
		viaPawns.Make(findMove(t, &viaPawns, text))
	}
	if viaKnights.Key() != viaKnights.computeHash() || viaKnights.Key() != viaPawns.Key() {
		t.Fatalf("keys %#016x and %#016x, want both %#016x",
			viaKnights.Key(), viaPawns.Key(), viaKnights.computeHash())
	}
}
