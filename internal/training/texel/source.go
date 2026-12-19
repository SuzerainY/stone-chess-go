package texel

import (
	"bytes"
	"fmt"
	"go/format"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	sourceHeader = "package eval\n\nimport \"github.com/SuzerainY/stone-chess-go/internal/chess\"\n\n" +
		"var weights = newWeights(\n&namedWeights{\n"
	rankEightFirst chess.Square = 56
)

var (
	halfKeys   = [...]string{"middlegame", "endgame"}
	pieceNames = [chess.NumPieceTypes]string{
		chess.Pawn: "Pawn", chess.Knight: "Knight", chess.Bishop: "Bishop",
		chess.Rook: "Rook", chess.Queen: "Queen", chess.King: "King",
	}
	rowEnds = [chess.NumFiles]string{" ", " ", " ", " ", " ", " ", " ", "\n"}
)

func GoSource(w *eval.Weights) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(sourceHeader)
	for k := range eval.NumNamed {
		fmt.Fprintf(&b, "%s: %d,\n", eval.WeightIdentifier(k), w[k])
	}
	b.WriteString("},\n&placementTables{\n")
	for h, key := range halfKeys {
		fmt.Fprintf(&b, "%s: {\n", key)
		for pt, name := range pieceNames {
			fmt.Fprintf(&b, "chess.%s: {\n", name)
			writeTable(&b, w, h, chess.PieceType(pt))
			b.WriteString("},\n")
		}
		b.WriteString("},\n")
	}
	b.WriteString("},\n)\n")
	source, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format the weights: %w", err)
	}
	return source, nil
}

func writeTable(b *bytes.Buffer, w *eval.Weights, h int, pt chess.PieceType) {
	for i := range chess.NoSquare {
		fmt.Fprintf(b, "%d,%s", w[placementIndex(h, pt, i^rankEightFirst)], rowEnds[i.File()])
	}
}

func placementIndex(h int, pt chess.PieceType, sq chess.Square) int {
	mg, eg := eval.PlacementWeights(pt, sq)
	return [...]int{mg, eg}[h]
}
