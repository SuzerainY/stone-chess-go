package selfplay

import (
	"encoding/hex"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
)

func TestTheEvaluationFingerprintIsTheEmbeddedNetsSHA256(t *testing.T) {
	sum := nnue.EmbeddedSHA256()
	if got, want := EvaluationFingerprint(), hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("the evaluation fingerprint is %s, want the embedded net's SHA-256 %s", got, want)
	}
}

func TestTheHCEFingerprintIsV1sEvaluation(t *testing.T) {
	const v1 = "18bc51bf4003708818dd63e19cdcd42dd532349416b470bc4643009c77533e03"
	if got := HCEFingerprint(); got != v1 {
		t.Fatalf("the hand-written evaluation's fingerprint is %s, want v1.0.0's %s", got, v1)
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
