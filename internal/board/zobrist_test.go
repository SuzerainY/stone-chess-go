package board

import (
	"fmt"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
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
