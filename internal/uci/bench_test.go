package uci

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

func TestBench(t *testing.T) {
	got := run(t, "bench\n")
	if len(got) != 1 || !regexp.MustCompile(`^\d+ nodes \d+ nps$`).MatchString(got[0]) {
		t.Fatalf("got %q, want one '<n> nodes <n> nps' line", got)
	}
}

func TestBenchHashDefaultsToTheFingerprintSize(t *testing.T) {
	tests := []struct {
		args []string
		want int
	}{{nil, search.DefaultHashMB}, {[]string{"256"}, 256}, {[]string{"1"}, 1}}
	for _, tt := range tests {
		if got, err := parseBenchHash(tt.args); err != nil || got != tt.want {
			t.Errorf("bench %q = %d MB, %v, want %d MB", tt.args, got, err, tt.want)
		}
	}
}

func TestBadBenchArgumentsAreRejectedWithOneInfoString(t *testing.T) {
	tests := []struct {
		args string
		want error
	}{{"0", errOptionValue}, {"32769", errOptionValue}, {"x", errOptionValue}, {"16 2", errBench}}
	for _, tt := range tests {
		if _, err := parseBenchHash(strings.Fields(tt.args)); !errors.Is(err, tt.want) {
			t.Errorf("bench %s = %v, want %v", tt.args, err, tt.want)
		}
	}
	got := run(t, "bench 0\nbench 16 2\n")
	if len(got) != 2 || slices.ContainsFunc(got, func(line string) bool {
		return !strings.HasPrefix(line, "info string bench failed: ")
	}) {
		t.Fatalf("got %q, want two rejections", got)
	}
}
