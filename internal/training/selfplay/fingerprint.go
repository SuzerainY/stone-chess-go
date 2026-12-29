package selfplay

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval/nnue"
)

const (
	fingerprintSeed      = 1
	fingerprintPositions = 10_000
	fingerprintWalk      = 40
)

func EvaluationFingerprint() string {
	sum := nnue.EmbeddedSHA256()
	return hex.EncodeToString(sum[:])
}

func HCEFingerprint() string {
	h := sha256.New()
	source := chess.SplitMix(fingerprintSeed)
	p := board.StartPosition()
	var value [4]byte
	for i := range fingerprintPositions {
		binary.LittleEndian.PutUint32(value[:], uint32(int32(eval.Evaluate(&p))))
		h.Write(value[:])
		walk(&p, i, &source)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func walk(p *board.Position, step int, source *chess.SplitMix) {
	legal := sortedLegal(p)
	if len(legal) == 0 || (step+1)%fingerprintWalk == 0 {
		*p = board.StartPosition()
		return
	}
	p.Make(legal[source.Below(len(legal))])
}
