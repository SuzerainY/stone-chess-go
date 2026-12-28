package texel

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const committedWeights = "../../eval/weightvalues.go"

func parsedWeights(t *testing.T, source []byte) eval.Weights {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "weightvalues.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var w eval.Weights
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		readLiteral(t, lit, &w)
		return false
	})
	return w
}

func readLiteral(t *testing.T, lit *ast.CompositeLit, w *eval.Weights) {
	t.Helper()
	switch typeName(lit) {
	case "namedWeights":
		for _, e := range lit.Elts {
			kv := nodeAs[*ast.KeyValueExpr](t, e)
			w[namedIndex(t, nodeAs[*ast.Ident](t, kv.Key).Name)] = literalInt(t, kv.Value)
		}
	case "placementTables":
		for h, half := range lit.Elts {
			readHalf(t, h, keyedLiteral(t, half), w)
		}
	case "mobilityTables":
		for h, half := range lit.Elts {
			readMobilityHalf(t, h, keyedLiteral(t, half), w)
		}
	case "dangerTable":
		for units, e := range lit.Elts {
			w[eval.DangerWeight(units)] = literalInt(t, e)
		}
	default:
		t.Fatalf("a literal of type %q", typeName(lit))
	}
}

func typeName(lit *ast.CompositeLit) string {
	if id, ok := lit.Type.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func readHalf(t *testing.T, h int, tables *ast.CompositeLit, w *eval.Weights) {
	t.Helper()
	for pt, table := range tables.Elts {
		for i, e := range keyedLiteral(t, table).Elts {
			w[placementIndex(h, chess.PieceType(pt), chess.Square(i)^rankEightFirst)] = literalInt(t, e)
		}
	}
}

func readMobilityHalf(t *testing.T, h int, tables *ast.CompositeLit, w *eval.Weights) {
	t.Helper()
	for _, table := range tables.Elts {
		pt := pieceTypeNamed(t, nodeAs[*ast.SelectorExpr](t, nodeAs[*ast.KeyValueExpr](t, table).Key).Sel.Name)
		for count, e := range keyedLiteral(t, table).Elts {
			w[mobilityIndex(h, pt, count)] = literalInt(t, e)
		}
	}
}

func pieceTypeNamed(t *testing.T, name string) chess.PieceType {
	t.Helper()
	for pt, n := range pieceNames {
		if n == name {
			return chess.PieceType(pt)
		}
	}
	t.Fatalf("no piece type is named %s", name)
	return chess.NoPieceType
}

func nodeAs[N ast.Node](t *testing.T, n ast.Node) N {
	t.Helper()
	as, ok := n.(N)
	if !ok {
		t.Fatalf("a %T where the weights file has a %T", n, as)
	}
	return as
}

func keyedLiteral(t *testing.T, e ast.Expr) *ast.CompositeLit {
	t.Helper()
	return nodeAs[*ast.CompositeLit](t, nodeAs[*ast.KeyValueExpr](t, e).Value)
}

func namedIndex(t *testing.T, name string) int {
	t.Helper()
	for k := range eval.NumNamed {
		if eval.WeightIdentifier(k) == name {
			return k
		}
	}
	t.Fatalf("no weight is named %s", name)
	return 0
}

func literalInt(t *testing.T, e ast.Expr) int {
	t.Helper()
	sign := 1
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		sign, e = -1, u.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		t.Fatalf("%T is not an integer literal", e)
	}
	n, err := strconv.Atoi(lit.Value)
	if err != nil {
		t.Fatal(err)
	}
	return sign * n
}

func TestTheWrittenWeightsParseBackToTheSameValues(t *testing.T) {
	source := chess.NumberedSplitMix(9, 2)
	p := randomParams(&source, weightCap)
	w := Rounded(&p)
	text, err := GoSource(&w)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsedWeights(t, text); got != w {
		for k := range eval.NumTuned {
			if got[k] != w[k] {
				t.Errorf("%s = %d, want %d", eval.WeightIdentifier(k), got[k], w[k])
			}
		}
	}
}

func TestWritingTheCurrentWeightsGivesTheCommittedFile(t *testing.T) {
	committed, err := os.ReadFile(committedWeights)
	if err != nil {
		t.Fatal(err)
	}
	w := eval.CurrentWeights()
	text, err := GoSource(&w)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(text, committed) {
		t.Errorf("wrote\n%s\nthe committed file is\n%s", text, committed)
	}
}
