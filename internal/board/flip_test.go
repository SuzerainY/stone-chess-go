package board

import (
	"strings"
	"testing"
	"unicode"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func flippedFEN(fen string) string {
	fields := strings.Fields(fen)
	ranks := strings.Split(fields[0], "/")
	for i, j := 0, len(ranks)-1; i < j; i, j = i+1, j-1 {
		ranks[i], ranks[j] = ranks[j], ranks[i]
	}
	side := map[string]string{"w": "b", "b": "w"}[fields[1]]
	castling := "-"
	if fields[2] != "-" {
		castling = sortedRights(swapCase(fields[2]))
	}
	ep := fields[3]
	if ep != "-" {
		ep = ep[:1] + map[byte]string{'3': "6", '6': "3"}[ep[1]]
	}
	return strings.Join(append([]string{swapCase(strings.Join(ranks, "/")), side, castling, ep}, fields[4:]...), " ")
}

func swapCase(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	}, s)
}

func sortedRights(rights string) string {
	var b strings.Builder
	for _, r := range "KQkq" {
		if strings.ContainsRune(rights, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func positionsForFlipping(t *testing.T) []Position {
	t.Helper()
	var all []Position
	for _, fen := range perftFENs {
		p, err := ParseFEN(fen)
		if err != nil {
			t.Fatal(err)
		}
		rng := chess.SplitMix(uint64(len(all)) + 1)
		for range 40 {
			all = append(all, p)
			var moves MoveList
			p.GenerateLegal(&moves)
			if moves.Len() == 0 {
				break
			}
			p.Make(moves.Moves()[rng.Below(moves.Len())])
		}
	}
	return all
}

func TestTheFlippedKeyIsTheKeyOfTheColourFlippedPosition(t *testing.T) {
	for _, p := range positionsForFlipping(t) {
		flipped, err := ParseFEN(flippedFEN(p.FEN()))
		if err != nil {
			t.Fatalf("%q flips to %q: %v", p.FEN(), flippedFEN(p.FEN()), err)
		}
		if p.FlippedKey() != flipped.Key() {
			t.Fatalf("%q: flipped key %#016x, the flipped position %q has key %#016x", p.FEN(), p.FlippedKey(),
				flipped.FEN(), flipped.Key())
		}
		if flipped.FlippedKey() != p.Key() {
			t.Fatalf("%q: flipping twice does not give the position's own key", p.FEN())
		}
	}
}

func TestTheFlippedKeyKeepsCastlingRightsAndOnlyALiveEnPassantSquare(t *testing.T) {
	tests := []struct {
		name, fen, flipped string
	}{
		{
			"one-sided rights and a live capture", "r3k2r/8/8/3pP3/8/8/8/R3K2R w Kq d6 0 1",
			"r3k2r/8/8/8/3Pp3/8/8/R3K2R b Qk d3 0 1",
		},
		{
			"a double push no pawn can take", "r3k2r/8/8/3p4/8/8/8/R3K2R w Kq d6 0 1",
			"r3k2r/8/8/8/3P4/8/8/R3K2R b Qk - 0 1",
		},
	}
	for _, tt := range tests {
		p, err := ParseFEN(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		flipped, err := ParseFEN(tt.flipped)
		if err != nil {
			t.Fatal(err)
		}
		if p.FlippedKey() != flipped.Key() {
			t.Errorf("%s: flipped key %#016x, want the key of %q, %#016x", tt.name, p.FlippedKey(), tt.flipped,
				flipped.Key())
		}
	}
}
