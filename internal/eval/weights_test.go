package eval

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const weightCount = "numNamed"

func TestEveryWeightIsReadOutsideTheTable(t *testing.T) {
	files := packageSources(t)
	reads := map[string]int{}
	for _, name := range weightNames(files) {
		reads[name] = 0
	}
	if len(reads) != int(numNamed) {
		t.Fatalf("found %d weight constants, want %d", len(reads), numNamed)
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
	if !slices.Equal(names, weightIdentifiers[:numNamed]) {
		t.Errorf("identifiers %q, constants %q", weightIdentifiers, names)
	}
	if WeightIdentifier(NumTuned) != "noWeight" {
		t.Errorf("weight %d is %s, want the sentinel", NumTuned, WeightIdentifier(NumTuned))
	}
}

func TestAPlacementWeightsIdentifierNamesItsPieceHalfAndSquare(t *testing.T) {
	mg, eg := PlacementWeights(chess.Knight, chess.F3)
	if WeightIdentifier(mg) != "nMG@f3" || WeightIdentifier(eg) != "nEG@f3" {
		t.Errorf("a knight on f3 is %s and %s", WeightIdentifier(mg), WeightIdentifier(eg))
	}
}

func TestPlacementWeightsFillTheRangeBetweenTheNamedWeightsAndMobility(t *testing.T) {
	seen := map[weight]bool{}
	for h := range numPlacedHalves {
		for pt := range chess.NoPieceType {
			for sq := range chess.NoSquare {
				seen[placementWeight(half(h), pt, sq)] = true
			}
		}
	}
	assertFills(t, seen, firstPlacement, firstMobility)
}

func TestMobilityWeightsFillTheRangeBetweenPlacementAndDanger(t *testing.T) {
	seen := map[weight]bool{}
	for h := range numPlacedHalves {
		for pt := range chess.NoPieceType {
			for count := range MobilityCounts(pt) {
				seen[mobilityWeight(half(h), pt, count)] = true
			}
		}
	}
	assertFills(t, seen, firstMobility, firstDanger)
}

func TestDangerWeightsFillTheRangeBetweenMobilityAndTheSentinel(t *testing.T) {
	seen := map[weight]bool{}
	for units := range dangerEntries {
		seen[dangerWeight(units)] = true
	}
	assertFills(t, seen, firstDanger, noWeight)
}

func assertFills(t *testing.T, seen map[weight]bool, first, end weight) {
	t.Helper()
	for k := first; k < end; k++ {
		if !seen[k] {
			t.Fatalf("weight %d (%s) is in the range but nothing gives it", k, WeightIdentifier(int(k)))
		}
	}
	if len(seen) != int(end-first) {
		t.Fatalf("%d weights, want %d", len(seen), end-first)
	}
}

func TestAMobilityWeightsIdentifierNamesItsPieceHalfAndCount(t *testing.T) {
	mg, eg := MobilityWeights(chess.Bishop, 7)
	if WeightIdentifier(mg) != "bMG#7" || WeightIdentifier(eg) != "bEG#7" {
		t.Errorf("a bishop seeing 7 squares is %s and %s", WeightIdentifier(mg), WeightIdentifier(eg))
	}
}

func TestOnlyKnightsBishopsRooksAndQueensHaveMobility(t *testing.T) {
	want := [chess.NumPieceTypes]int{chess.Knight: 9, chess.Bishop: 14, chess.Rook: 15, chess.Queen: 28}
	for pt := range chess.NoPieceType {
		if MobilityCounts(pt) != want[pt] {
			t.Errorf("%s has %d mobility counts, want %d", pt, MobilityCounts(pt), want[pt])
		}
	}
}

func TestTheStoredTablesListRankEightFirst(t *testing.T) {
	var tables placementTables
	tables[endgame][chess.Rook][0] = 1
	w := newWeights(&namedWeights{}, &tables, &mobilityTables{}, &dangerTable{})
	if w[placementWeight(endgame, chess.Rook, chess.A8)] != 1 {
		t.Fatal("the first entry of a stored table is not a8")
	}
}
