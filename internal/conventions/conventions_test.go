package conventions

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const module = "github.com/SuzerainY/stone-chess-go"

var layers = map[string][]string{
	"cmd/stone":         {"internal/uci"},
	"cmd/stone-wasm":    {"internal/uci"},
	"cmd/randommover":   {"internal/uci", "internal/board", "internal/chess", "internal/version"},
	"cmd/endgamestarts": {"internal/endgamestarts", "internal/chess"},
	"cmd/gamereview":    {"internal/gamereview"},
	"cmd/gauntlet":      {"internal/gauntlet"},
	"cmd/pgoclean":      {"internal/pgoclean"},
	"cmd/regression":    {"internal/regression"},
	"cmd/searchstats":   {"internal/searchstats"},
	"cmd/training": {
		"internal/training/openings", "internal/training/selfplay", "internal/training/positions",
		"internal/training/netdata", "internal/training/texel", "internal/training/shelter",
		"internal/training/residuals", "internal/training/startkinds", "internal/training/labelreplay",
		"internal/training/labelstats", "internal/training/relabel", "internal/training/imbalance",
		"internal/training/drawnendings", "internal/training/positiontags", "internal/training/tagreport",
		"internal/training/tagcorpus",
		"internal/eval", "internal/eval/nnue", "internal/bench", "internal/search",
		"internal/board", "internal/version",
	},
	"internal/endgamestarts": {"internal/board", "internal/chess"},
	"internal/gamereview": {
		"internal/uciclient", "internal/notation", "internal/eval", "internal/board", "internal/chess",
	},
	"internal/gauntlet":    {"internal/uciclient"},
	"internal/pgoclean":    {},
	"internal/searchstats": {"internal/bench", "internal/search"},
	"internal/regression":  {"internal/uciclient", "internal/notation", "internal/board", "internal/chess"},
	"internal/training/openings": {
		"internal/search", "internal/notation", "internal/board", "internal/chess",
	},
	"internal/training/positions": {
		"internal/training/selfplay", "internal/training/startkinds", "internal/search", "internal/eval",
		"internal/notation", "internal/board",
		"internal/chess",
	},
	"internal/training/texel":      {"internal/eval", "internal/board", "internal/chess"},
	"internal/training/startkinds": {"internal/eval", "internal/board", "internal/chess"},
	"internal/training/labelreplay": {
		"internal/training/selfplay", "internal/training/startkinds", "internal/search", "internal/board",
		"internal/chess",
	},
	"internal/training/labelstats": {
		"internal/training/selfplay", "internal/eval", "internal/notation", "internal/board", "internal/chess",
	},
	"internal/training/netdata": {
		"internal/training/selfplay", "internal/training/startkinds", "internal/training/positiontags",
		"internal/search", "internal/eval", "internal/notation", "internal/board", "internal/chess",
	},
	"internal/training/positiontags": {"internal/training/startkinds", "internal/board", "internal/chess"},
	"internal/training/tagcorpus":    {"internal/training/positiontags", "internal/board", "internal/chess"},
	"internal/training/tagreport": {
		"internal/training/positiontags", "internal/training/netdata", "internal/chess",
	},
	"internal/training/drawnendings": {
		"internal/training/imbalance", "internal/training/netdata", "internal/training/selfplay", "internal/board",
		"internal/chess",
	},
	"internal/training/imbalance": {
		"internal/training/netdata", "internal/training/selfplay", "internal/uciclient", "internal/notation",
		"internal/board", "internal/chess",
	},
	"internal/training/relabel": {
		"internal/training/netdata", "internal/training/selfplay", "internal/training/startkinds", "internal/search",
		"internal/eval", "internal/notation", "internal/board", "internal/chess",
	},
	"internal/training/shelter": {
		"internal/training/positions", "internal/eval", "internal/board", "internal/chess",
	},
	"internal/training/residuals": {
		"internal/training/positions", "internal/eval", "internal/board", "internal/chess",
	},
	"internal/training/selfplay": {
		"internal/training/startkinds", "internal/search", "internal/eval", "internal/eval/nnue", "internal/notation",
		"internal/board", "internal/chess",
	},
	"internal/notation":  {"internal/board", "internal/chess"},
	"internal/uciclient": {},
	"internal/uci": {
		"internal/bench", "internal/search", "internal/board", "internal/chess", "internal/version",
	},
	"internal/bench":       {"internal/search", "internal/board"},
	"internal/search":      {"internal/eval", "internal/eval/nnue", "internal/board", "internal/chess"},
	"internal/eval":        {"internal/board", "internal/chess"},
	"internal/eval/nnue":   {"internal/board", "internal/chess"},
	"internal/board":       {"internal/chess"},
	"internal/chess":       {},
	"internal/version":     {},
	"internal/conventions": {},
}

var catchAllNames = []string{"base", "common", "helper", "helpers", "lib", "misc", "shared", "util", "utils"}

type file struct {
	path string
	fset *token.FileSet
	ast  *ast.File
}

func (f file) dir() string {
	return path.Dir(f.path)
}

func (f file) base() string {
	return path.Base(f.path)
}

func (f file) at(pos token.Pos) string {
	return f.path + ":" + strings.TrimPrefix(f.fset.Position(pos).String(), f.path+":")
}

var loadRepo = sync.OnceValues(func() ([]file, error) {
	root := os.DirFS(filepath.Join("..", ".."))
	fset := token.NewFileSet()
	var files []file
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata"):
			return fs.SkipDir
		case d.IsDir() || path.Ext(p) != ".go":
			return nil
		}
		f, err := parse(root, fset, p)
		files = append(files, f)
		return err
	})
	return files, err
})

func parse(root fs.FS, fset *token.FileSet, p string) (file, error) {
	src, err := fs.ReadFile(root, p)
	if err != nil {
		return file{}, err
	}
	f, err := parser.ParseFile(fset, p, src, parser.ParseComments)
	return file{path: p, fset: fset, ast: f}, err
}

func repo(t *testing.T) []file {
	t.Helper()
	files, err := loadRepo()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func packageDirs(files []file) []string {
	dirs := make([]string, 0, len(files))
	for _, f := range files {
		dirs = append(dirs, f.dir())
	}
	slices.Sort(dirs)
	return slices.Compact(dirs)
}

func TestGoCodeLivesInCmdOrInternal(t *testing.T) {
	for _, f := range repo(t) {
		if !strings.HasPrefix(f.path, "cmd/") && !strings.HasPrefix(f.path, "internal/") {
			t.Errorf("%s: Go code belongs under cmd/ or internal/", f.path)
		}
	}
}

func TestCommentsAreOnlyPackageDocsAndDirectives(t *testing.T) {
	for _, f := range repo(t) {
		for _, g := range f.ast.Comments {
			if !isPackageDoc(f, g) && !isDirectives(g) {
				t.Errorf("%s: comment not allowed; express it with names, types and tests (AGENTS.md)", f.at(g.Pos()))
			}
		}
	}
}

func isPackageDoc(f file, g *ast.CommentGroup) bool {
	return g == f.ast.Doc && f.base() == "doc.go"
}

func isDirectives(g *ast.CommentGroup) bool {
	return !slices.ContainsFunc(g.List, func(c *ast.Comment) bool {
		return !strings.HasPrefix(c.Text, "//go:")
	})
}

func TestEveryPackageHasADocFile(t *testing.T) {
	documented := map[string]bool{}
	for _, f := range repo(t) {
		documented[f.dir()] = documented[f.dir()] || (f.base() == "doc.go" && f.ast.Doc != nil && len(f.ast.Decls) == 0)
	}
	for _, dir := range packageDirs(repo(t)) {
		if !documented[dir] {
			t.Errorf("%s: needs a doc.go holding only the package doc comment", dir)
		}
	}
}

func TestEveryPackageIsInTheLayersTable(t *testing.T) {
	for _, dir := range packageDirs(repo(t)) {
		if _, ok := layers[dir]; !ok {
			t.Errorf("%s: add the package to the layers table in conventions_test.go", dir)
		}
	}
}

func TestLayersTableListsOnlyExistingPackages(t *testing.T) {
	dirs := packageDirs(repo(t))
	for dir := range layers {
		if !slices.Contains(dirs, dir) {
			t.Errorf("%s: in the layers table but has no Go files", dir)
		}
	}
}

func TestImportsFollowTheLayers(t *testing.T) {
	for _, f := range repo(t) {
		for _, imp := range f.ast.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if !importAllowed(f.dir(), p) {
				t.Errorf("%s: %s may not import %q (layers table in conventions_test.go)", f.at(imp.Pos()), f.dir(), p)
			}
		}
	}
}

func importAllowed(dir, p string) bool {
	rel, internal := strings.CutPrefix(p, module+"/")
	return isStdlib(p) || (internal && (rel == dir || slices.Contains(layers[dir], rel)))
}

func isStdlib(p string) bool {
	first, _, _ := strings.Cut(p, "/")
	return !strings.Contains(first, ".")
}

func TestNoCatchAllNames(t *testing.T) {
	for _, f := range repo(t) {
		stem := strings.TrimSuffix(strings.TrimSuffix(f.base(), ".go"), "_test")
		for _, name := range []string{path.Base(f.dir()), stem} {
			if slices.Contains(catchAllNames, name) {
				t.Errorf("%s: %q is a catch-all name; name it after what it does", f.path, name)
			}
		}
	}
}
