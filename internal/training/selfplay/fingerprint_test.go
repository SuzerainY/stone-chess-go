package selfplay

import (
	"encoding/hex"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

func TestTheFingerprintIsASHA256ThatComesOutTheSameEveryTime(t *testing.T) {
	first := EvaluationFingerprint()
	if bytes, err := hex.DecodeString(first); err != nil || len(bytes) != 32 {
		t.Fatalf("fingerprint %q is not a SHA-256 in hex", first)
	}
	if second := EvaluationFingerprint(); second != first {
		t.Fatalf("two fingerprints: %s and %s", first, second)
	}
}

func TestTheFingerprintWalkRestartsFromTheStartEveryWalk(t *testing.T) {
	source := chess.SplitMix(fingerprintSeed)
	p := board.StartPosition()
	start := p.FEN()
	for step := range fingerprintWalk {
		if step > 0 && p.FEN() == start {
			t.Fatalf("the walk was back at the start after %d steps", step)
		}
		walk(&p, step, &source)
	}
	if p.FEN() != start {
		t.Fatalf("after %d steps the walk is at %s, want the start", fingerprintWalk, p.FEN())
	}
}
