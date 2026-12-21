package conventions

import (
	"go/ast"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	raceListPath   = "scripts/ci/race.txt"
	raceShards     = 3
	raceAll        = "all"
	raceTool       = "tool"
	raceNone       = "none"
	raceListFields = 3
)

type raceEntry struct {
	shard        int
	dir          string
	pullRequests string
	run          *regexp.Regexp
}

func readRaceList(t *testing.T) map[string]raceEntry {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(raceListPath)))
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]raceEntry{}
	for line := range strings.Lines(string(text)) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		e := parseRaceEntry(t, line)
		if _, ok := entries[e.dir]; ok {
			t.Errorf("%s: %s is listed twice", raceListPath, e.dir)
		}
		entries[e.dir] = e
	}
	return entries
}

func parseRaceEntry(t *testing.T, line string) raceEntry {
	t.Helper()
	fields := strings.Fields(line)
	if len(fields) != raceListFields {
		t.Fatalf("%s: %q is not a shard, a package and what races on a pull request", raceListPath, line)
	}
	shard, err := strconv.Atoi(fields[0])
	if err != nil || shard < 1 || shard > raceShards {
		t.Fatalf("%s: %q has no shard from 1 to %d", raceListPath, line, raceShards)
	}
	e := raceEntry{shard: shard, dir: fields[1], pullRequests: fields[2]}
	switch {
	case e.pullRequests == raceAll || e.pullRequests == raceTool || e.pullRequests == raceNone:
	case strings.HasPrefix(e.pullRequests, "^"):
		e.run, err = regexp.Compile(e.pullRequests)
		if err != nil {
			t.Fatalf("%s: %q: %v", raceListPath, line, err)
		}
	default:
		t.Fatalf("%s: %q races %q on a pull request, not all, tool, none or a -run pattern",
			raceListPath, line, fields[2])
	}
	return e
}

func TestEveryPackageIsInExactlyOneRaceShard(t *testing.T) {
	entries := readRaceList(t)
	dirs := packageDirs(repo(t))
	for _, dir := range dirs {
		if _, ok := entries[dir]; !ok {
			t.Errorf("%s is in no race shard of %s", dir, raceListPath)
		}
	}
	var shardSizes [raceShards + 1]int
	for dir, e := range entries {
		shardSizes[e.shard]++
		if !slices.Contains(dirs, dir) {
			t.Errorf("%s lists %s, which is no Go package", raceListPath, dir)
		}
	}
	for shard := 1; shard <= raceShards; shard++ {
		if shardSizes[shard] == 0 {
			t.Errorf("race shard %d of %s holds no package", shard, raceListPath)
		}
	}
}

func TestGoroutinesAreRaceTestedOnPullRequestsOrNamedTools(t *testing.T) {
	entries := readRaceList(t)
	for _, f := range repo(t) {
		if strings.HasSuffix(f.path, browserTestSuffix) {
			continue
		}
		e := entries[f.dir()]
		for _, decl := range f.ast.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && startsGoroutine(fn) && !racesOnPullRequests(e, f, fn) {
				t.Errorf("%s: %s starts a goroutine, but %s races none of it on a pull request (%q)",
					f.at(fn.Pos()), fn.Name.Name, raceListPath, e.pullRequests)
			}
		}
	}
}

func racesOnPullRequests(e raceEntry, f file, fn *ast.FuncDecl) bool {
	switch {
	case e.pullRequests == raceAll || e.pullRequests == raceTool:
		return true
	case e.run != nil:
		return strings.HasSuffix(f.path, "_test.go") && e.run.MatchString(fn.Name.Name)
	}
	return false
}

func startsGoroutine(fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			found = true
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			found = found || ok && sel.Sel.Name == "Go"
		}
		return !found
	})
	return found
}

func TestEveryRaceRunPatternSelectsATest(t *testing.T) {
	selected := map[string]bool{}
	entries := readRaceList(t)
	for _, f := range repo(t) {
		e := entries[f.dir()]
		if e.run != nil && strings.HasSuffix(f.path, "_test.go") && selectsATest(f, e.run) {
			selected[e.dir] = true
		}
	}
	for dir, e := range entries {
		if e.run != nil && !selected[dir] {
			t.Errorf("%s: the pattern %q for %s selects no test, so its race run would test nothing",
				raceListPath, e.pullRequests, dir)
		}
	}
}

func selectsATest(f file, run *regexp.Regexp) bool {
	for _, decl := range f.ast.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && strings.HasPrefix(fn.Name.Name, "Test") && run.MatchString(fn.Name.Name) {
			return true
		}
	}
	return false
}
