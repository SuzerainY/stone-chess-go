package selfplay

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

func testHeader() Header {
	return Header{Recipe: testRecipe(), Engine: "0.3.1-0.20261218-642cec3", Bench: 2840232, Evaluation: "ab12"}
}

func TestAHeaderReadsBackAsTheHeaderItWasWrittenFrom(t *testing.T) {
	h := testHeader()
	got, err := ParseHeader(h.Format())
	if err != nil || got != h {
		t.Fatalf("ParseHeader = %+v, %v, want %+v", got, err, h)
	}
}

func TestAHeaderIsReadOnlyIfItIsExactlyAsWritten(t *testing.T) {
	h := testHeader()
	text := h.Format()
	tests := []struct {
		name, text string
		want       error
	}{
		{"a renamed key", strings.Replace(text, "ply-cap", "plycap", 1), errHeader},
		{"a missing line", strings.Replace(text, "hash-mb 1\n", "", 1), errHeader},
		{"an extra line", text + "workers 6\n", errHeader},
		{"a leading zero", strings.Replace(text, "nodes 200\n", "nodes 0200\n", 1), errHeader},
		{"an engine with a space", strings.Replace(text, "engine ", "engine Stone ", 1), errHeader},
		{"a ply cap within the random plies", strings.Replace(text, "ply-cap 60", "ply-cap 8", 1), ErrPlyCap},
	}
	for _, tt := range tests {
		if _, err := ParseHeader(tt.text); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestValidateRefusesEachValueOutsideItsRange(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *Recipe)
		want   error
	}{
		{"no nodes", func(r *Recipe) { r.Nodes = 0 }, ErrNodes},
		{"too many nodes", func(r *Recipe) { r.Nodes = MaxNodes + 1 }, ErrNodes},
		{"no start nodes", func(r *Recipe) { r.StartNodes = 0 }, ErrNodes},
		{"a soft node limit over the nodes", func(r *Recipe) { r.SoftNodes = r.Nodes + 1 }, ErrSoftNodes},
		{"a negative start bound", func(r *Recipe) { r.StartMaxScore = -1 }, ErrStartScore},
		{"a start bound at mate", func(r *Recipe) { r.StartMaxScore = search.MateBound }, ErrStartScore},
		{"negative random plies", func(r *Recipe) { r.RandomPlies.Min = -1 }, ErrRandomPlies},
		{"too many random plies", func(r *Recipe) { r.RandomPlies.Max = MaxRandomPlies + 1 }, ErrRandomPlies},
		{"a range upside down", func(r *Recipe) { r.RandomPlies.Min = r.RandomPlies.Max + 1 }, ErrRandomPlies},
		{"a ply cap at the most random plies", func(r *Recipe) { r.PlyCap = r.RandomPlies.Max }, ErrPlyCap},
		{"a ply cap too high", func(r *Recipe) { r.PlyCap = MaxPlyCap + 1 }, ErrPlyCap},
		{"no hash", func(r *Recipe) { r.HashMB = 0 }, ErrHash},
		{"starts with no SHA-256", func(r *Recipe) { r.Starts.Count = 1 }, ErrStarts},
		{"a SHA-256 with no starts", func(r *Recipe) { r.Starts = startsRecipe(0).Starts }, ErrStarts},
	}
	for _, tt := range tests {
		r := testRecipe()
		tt.change(&r)
		if err := r.Validate(); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
	r := testRecipe()
	if err := r.Validate(); err != nil {
		t.Fatalf("the test recipe: %v", err)
	}
	r.SoftNodes = r.Nodes
	if err := r.Validate(); err != nil {
		t.Fatalf("a soft node limit equal to the nodes: %v", err)
	}
}

func FuzzParseHeader(f *testing.F) {
	h := testHeader()
	f.Add(h.Format())
	book := Header{Recipe: bookRecipe(3), Engine: "e", Bench: 1, Evaluation: "ab"}
	book.Recipe.SoftNodes = 10
	f.Add(book.Format())
	book.Recipe.BranchRates = [startkinds.NumKinds]int{startkinds.Attacking: 1, startkinds.Locked: MaxBranchRate}
	f.Add(book.Format())
	f.Fuzz(func(t *testing.T, text string) {
		got, err := ParseHeader(text)
		if err == nil && got.Format() != text {
			t.Fatalf("%q read as a header written as %q", text, got.Format())
		}
	})
}

func startsRecipe(count int) Recipe {
	r := testRecipe()
	r.Starts = StartSet{SHA256: strings.Repeat("0f", sha256Bytes), Count: count}
	return r
}

func TestAStartsRunAlternatesHalvesInBlocksAndUsesEachStartOnce(t *testing.T) {
	const games = 200
	r := startsRecipe(games / 2)
	used := make([]int, games/2)
	for n := range uint64(games) {
		if r.Attacking(n) != (n%(2*HalfBlock) >= HalfBlock) {
			t.Fatalf("game %d attacking %v", n, r.Attacking(n))
		}
		if r.Attacking(n) {
			used[StartIndex(n)]++
		}
	}
	for i, count := range used {
		if count != 1 {
			t.Errorf("start %d used %d times", i, count)
		}
	}
	plain := testRecipe()
	if plain.Attacking(HalfBlock) {
		t.Error("a run with no starts has an attacking game")
	}
}

func TestAHeaderWithOrWithoutASoftNodeLimitAndStartsReadsBack(t *testing.T) {
	soft, softWithStarts := testRecipe(), startsRecipe(7)
	soft.SoftNodes, softWithStarts.SoftNodes = 50, soft.Nodes
	for _, r := range []Recipe{testRecipe(), startsRecipe(7), soft, softWithStarts} {
		h := Header{Recipe: r, Engine: "e", Bench: 1, Evaluation: "ab"}
		got, err := ParseHeader(h.Format())
		if err != nil || got != h {
			t.Errorf("ParseHeader(%q) = %+v, %v", h.Format(), got, err)
		}
	}
}

func TestAHeaderWrittenBeforeSoftNodeLimitsReadsAsARunWithout(t *testing.T) {
	const text = "seed 1\nnodes 200\nstart-nodes 200\nstart-max-score 300\nrandom-plies 8\nply-cap 60\n" +
		"hash-mb 1\nengine 0.3.1-0.20261218-642cec3\nbench 2840232\nevaluation ab12\n"
	if got, err := ParseHeader(text); err != nil || got != testHeader() {
		t.Fatalf("ParseHeader = %+v, %v, want %+v", got, err, testHeader())
	}
}

func TestASoftNodeLimitIsReadOnlyIfItIsWrittenAsFormatWritesIt(t *testing.T) {
	r := startsRecipe(7)
	r.SoftNodes = 50
	text := (&Header{Recipe: r, Engine: "e", Bench: 1, Evaluation: "ab"}).Format()
	tests := []struct {
		name, text string
		want       error
	}{
		{"a zero limit", strings.Replace(text, "soft-nodes 50", "soft-nodes 0", 1), errHeader},
		{"a limit after the starts", strings.Replace(text, "soft-nodes 50\n", "", 1) + "soft-nodes 50\n", errHeader},
		{"a limit over the nodes", strings.Replace(text, "soft-nodes 50", "soft-nodes 201", 1), ErrSoftNodes},
	}
	for _, tt := range tests {
		if _, err := ParseHeader(tt.text); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestAHeaderNamesItsStartsByALowercaseSHA256AndACount(t *testing.T) {
	h := Header{Recipe: startsRecipe(7), Engine: "e", Bench: 1, Evaluation: "ab"}
	text := h.Format()
	sum := h.Recipe.Starts.SHA256
	tests := []struct {
		name, text string
		want       error
	}{
		{"an uppercase SHA-256", strings.Replace(text, sum, strings.ToUpper(sum), 1), ErrStarts},
		{"a short SHA-256", strings.Replace(text, sum, sum[2:], 1), ErrStarts},
		{"a negative count", strings.Replace(text, " 7\n", " -7\n", 1), ErrStarts},
		{"no count", strings.Replace(text, " 7\n", "\n", 1), errHeader},
		{"no starts", strings.Replace(text, " 7\n", " 0\n", 1), errHeader},
	}
	for _, tt := range tests {
		if _, err := ParseHeader(tt.text); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, err, tt.want)
		}
	}
}
