package texel

import (
	"bytes"
	"fmt"
	"go/format"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	sourceHeader = "package eval\n\nimport \"github.com/SuzerainY/stone-chess-go/v2/internal/chess\"\n\n" +
		"var weights = newWeights(\n&namedWeights{\n"
	rankEightFirst chess.Square = 56
	valuesPerRow                = 10
)

var (
	halfKeys   = [...]string{"middlegame", "endgame"}
	pieceNames = [chess.NumPieceTypes]string{
		chess.Pawn: "Pawn", chess.Knight: "Knight", chess.Bishop: "Bishop",
		chess.Rook: "Rook", chess.Queen: "Queen", chess.King: "King",
	}
	rowEnds      = [chess.NumFiles]string{" ", " ", " ", " ", " ", " ", " ", "\n"}
	placedPieces = [...]chess.PieceType{chess.Pawn, chess.Knight, chess.Bishop, chess.Rook, chess.Queen, chess.King}
	mobilePieces = [...]chess.PieceType{chess.Knight, chess.Bishop, chess.Rook, chess.Queen}
)

func GoSource(w *eval.Weights) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(sourceHeader)
	for k := range eval.NumNamed {
		fmt.Fprintf(&b, "%s: %d,\n", eval.WeightIdentifier(k), w[k])
	}
	writeTables(&b, "placementTables", placedPieces[:], w, writePlacement)
	writeTables(&b, "mobilityTables", mobilePieces[:], w, writeMobility)
	writeDanger(&b, w)
	b.WriteString("},\n)\n")
	source, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format the weights: %w", err)
	}
	return source, nil
}

type tableWriter func(b *bytes.Buffer, w *eval.Weights, h int, pt chess.PieceType)

func writeTables(b *bytes.Buffer, kind string, pieces []chess.PieceType, w *eval.Weights, write tableWriter) {
	fmt.Fprintf(b, "},\n&%s{\n", kind)
	for h, key := range halfKeys {
		fmt.Fprintf(b, "%s: {\n", key)
		for _, pt := range pieces {
			fmt.Fprintf(b, "chess.%s: {\n", pieceNames[pt])
			write(b, w, h, pt)
			b.WriteString("},\n")
		}
		b.WriteString("},\n")
	}
}

func writePlacement(b *bytes.Buffer, w *eval.Weights, h int, pt chess.PieceType) {
	for i := range chess.NoSquare {
		fmt.Fprintf(b, "%d,%s", w[placementIndex(h, pt, i^rankEightFirst)], rowEnds[i.File()])
	}
}

func writeMobility(b *bytes.Buffer, w *eval.Weights, h int, pt chess.PieceType) {
	n := eval.MobilityCounts(pt)
	for row := 0; row < n; row += valuesPerRow {
		for count := row; count < min(row+valuesPerRow, n); count++ {
			fmt.Fprintf(b, "%d, ", w[mobilityIndex(h, pt, count)])
		}
		b.WriteString("\n")
	}
}

func writeDanger(b *bytes.Buffer, w *eval.Weights) {
	b.WriteString("},\n&dangerTable{\n")
	n := eval.DangerEntries()
	for row := 0; row < n; row += valuesPerRow {
		for units := row; units < min(row+valuesPerRow, n); units++ {
			fmt.Fprintf(b, "%d, ", w[eval.DangerWeight(units)])
		}
		b.WriteString("\n")
	}
}

func mobilityIndex(h int, pt chess.PieceType, count int) int {
	mg, eg := eval.MobilityWeights(pt, count)
	return [...]int{mg, eg}[h]
}

func placementIndex(h int, pt chess.PieceType, sq chess.Square) int {
	mg, eg := eval.PlacementWeights(pt, sq)
	return [...]int{mg, eg}[h]
}
