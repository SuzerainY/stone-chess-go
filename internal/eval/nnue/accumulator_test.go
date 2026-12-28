package nnue

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const kiwipete = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"

func parsed(t testing.TB, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRefreshSumsTheBiasAndTheWeightsOfEveryPiece(t *testing.T) {
	n := toyNet(t)
	p := parsed(t, kiwipete)
	var a Accumulator
	n.Refresh(&a, &p)
	for perspective := range chess.Color(chess.NumColors) {
		want := n.featureBias
		for sq := range chess.Square(chess.NumSquares) {
			if pc := p.PieceOn(sq); pc != chess.NoPiece {
				for i := range want {
					want[i] += n.featureWeights[features[perspective][pc][sq]][i]
				}
			}
		}
		if a[perspective] != want {
			t.Fatalf("perspective %v: accumulator differs from the sum of its inputs", perspective)
		}
	}
}

func TestRefreshOverwritesWhatTheAccumulatorHeld(t *testing.T) {
	n := toyNet(t)
	p := parsed(t, "8/8/4k3/8/8/3K4/8/8 w - - 0 1")
	var fresh, reused Accumulator
	n.Refresh(&fresh, &p)
	for i := range reused[chess.White] {
		reused[chess.White][i], reused[chess.Black][i] = 1, -1
	}
	n.Refresh(&reused, &p)
	if reused != fresh {
		t.Fatal("a refreshed accumulator kept something of what it held")
	}
}
