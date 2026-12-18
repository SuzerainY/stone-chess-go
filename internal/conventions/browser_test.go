package conventions

import (
	"go/ast"
	"strings"
	"testing"
)

const browserTestSuffix = "_wasm_test.go"

func TestBrowserTestsAreNamedSoTheBrowserRunFindsThem(t *testing.T) {
	for _, f := range repo(t) {
		if !strings.HasSuffix(f.path, browserTestSuffix) {
			continue
		}
		for _, decl := range f.ast.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && strings.HasPrefix(fn.Name.Name, "Test") && !strings.Contains(fn.Name.Name, "Wasm") {
				t.Errorf("%s: %s runs only under make wasm-test, which selects tests by Wasm in their names",
					f.at(fn.Pos()), fn.Name.Name)
			}
		}
	}
}
