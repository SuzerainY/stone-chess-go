package eval

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const weightCount = "numWeights"

func TestEveryWeightIsReadOutsideTheTable(t *testing.T) {
	files := packageSources(t)
	reads := map[string]int{}
	for _, name := range weightNames(files) {
		reads[name] = 0
	}
	if len(reads) != int(numWeights) {
		t.Fatalf("found %d weight constants, want %d", len(reads), numWeights)
	}
	for _, f := range files {
		ast.Inspect(f, weightReadCounter(reads))
	}
	for name, n := range reads {
		if n == 0 {
			t.Errorf("weight %s is never read outside the table", name)
		}
	}
}

func TestEachWeightsHalfIsTheOneItsNameGives(t *testing.T) {
	for i, name := range weightNames(packageSources(t)) {
		if want := halfNamed(name); weightHalves[i] != want {
			t.Errorf("%s is in half %d, its name says %d", name, weightHalves[i], want)
		}
	}
}

func halfNamed(name string) half {
	switch {
	case name == "tempoMG":
		return sideToMove
	case strings.Contains(name, "EG"):
		return endgame
	default:
		return middlegame
	}
}

func packageSources(t *testing.T) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	fset := token.NewFileSet()
	for _, p := range slices.DeleteFunc(paths, isTestFile) {
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return files
}

func isTestFile(path string) bool {
	return strings.HasSuffix(path, "_test.go")
}

func declaresWeights(n ast.Node) bool {
	g, ok := n.(*ast.GenDecl)
	if !ok || g.Tok != token.CONST {
		return false
	}
	first, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok {
		return false
	}
	typ, ok := first.Type.(*ast.Ident)
	return ok && typ.Name == "weight"
}

func weightNames(files []*ast.File) []string {
	var names []string
	for _, f := range files {
		for _, d := range f.Decls {
			names = append(names, constantNames(d)...)
		}
	}
	return slices.DeleteFunc(names, func(name string) bool { return name == weightCount })
}

func constantNames(d ast.Decl) []string {
	g, ok := d.(*ast.GenDecl)
	if !ok || !declaresWeights(g) {
		return nil
	}
	var names []string
	for _, s := range g.Specs {
		if v, ok := s.(*ast.ValueSpec); ok {
			names = append(names, v.Names[0].Name)
		}
	}
	return names
}

func weightReadCounter(reads map[string]int) func(ast.Node) bool {
	var visit func(ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			ast.Inspect(n.Value, visit)
			return false
		case *ast.Ident:
			if _, ok := reads[n.Name]; ok {
				reads[n.Name]++
			}
		}
		return !declaresWeights(n)
	}
	return visit
}

func TestEachWeightsIdentifierIsItsConstantsName(t *testing.T) {
	names := weightNames(packageSources(t))
	if !slices.Equal(names, weightIdentifiers[:]) {
		t.Errorf("identifiers %q, constants %q", weightIdentifiers, names)
	}
	if WeightIdentifier(NumTuned) != "noWeight" {
		t.Errorf("weight %d is %s, want the sentinel", NumTuned, WeightIdentifier(NumTuned))
	}
}
