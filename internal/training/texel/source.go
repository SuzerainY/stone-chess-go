package texel

import (
	"bytes"
	"fmt"
	"go/format"

	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

func GoSource(w *eval.Weights) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("package eval\n\nvar weights = Weights{\n")
	for k := range eval.NumTuned {
		fmt.Fprintf(&b, "%s: %d,\n", eval.WeightIdentifier(k), w[k])
	}
	b.WriteString("}\n")
	source, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format the weights: %w", err)
	}
	return source, nil
}
