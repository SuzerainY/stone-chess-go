package selfplay

import (
	"errors"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/search"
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
		{"a negative start bound", func(r *Recipe) { r.StartMaxScore = -1 }, ErrStartScore},
		{"a start bound at mate", func(r *Recipe) { r.StartMaxScore = search.MateBound }, ErrStartScore},
		{"negative random plies", func(r *Recipe) { r.RandomPlies = -1 }, ErrRandomPlies},
		{"too many random plies", func(r *Recipe) { r.RandomPlies = MaxRandomPlies + 1 }, ErrRandomPlies},
		{"a ply cap at the random plies", func(r *Recipe) { r.PlyCap = r.RandomPlies }, ErrPlyCap},
		{"a ply cap too high", func(r *Recipe) { r.PlyCap = MaxPlyCap + 1 }, ErrPlyCap},
		{"no hash", func(r *Recipe) { r.HashMB = 0 }, ErrHash},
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
}

func FuzzParseHeader(f *testing.F) {
	h := testHeader()
	f.Add(h.Format())
	f.Fuzz(func(t *testing.T, text string) {
		got, err := ParseHeader(text)
		if err == nil && got.Format() != text {
			t.Fatalf("%q read as a header written as %q", text, got.Format())
		}
	})
}
