package texel

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const committedWeights = "../../eval/weightvalues.go"

func parsedWeights(t *testing.T, source []byte) map[string]int {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "weightvalues.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]int{}
	ast.Inspect(f, func(n ast.Node) bool {
		kv, ok := n.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			t.Fatalf("a key of type %T", kv.Key)
		}
		values[key.Name] = literalInt(t, kv.Value)
		return false
	})
	return values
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
	values := parsedWeights(t, text)
	if len(values) != eval.NumTuned {
		t.Fatalf("%d weights written, want %d", len(values), eval.NumTuned)
	}
	for k := range eval.NumTuned {
		if got := values[eval.WeightIdentifier(k)]; got != w[k] {
			t.Errorf("%s = %d, want %d", eval.WeightIdentifier(k), got, w[k])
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
