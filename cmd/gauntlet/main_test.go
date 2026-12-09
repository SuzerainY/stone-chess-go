package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBadCommandLinesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no command", nil, errCommand},
		{"unknown command", []string{"estimate"}, errCommand},
		{"prepare without arguments", []string{"prepare"}, errPrepare},
		{"prepare with two arguments", []string{"prepare", "engines.tsv", "stone.exe"}, errPrepare},
		{"prepare with four arguments", []string{"prepare", "a", "b", "c", "d"}, errPrepare},
	}
	for _, c := range cases {
		if err := run(context.Background(), c.args, &strings.Builder{}); !errors.Is(err, c.want) {
			t.Errorf("%s: run = %v, want %v", c.name, err, c.want)
		}
	}
}

func TestPrintSlugsWritesOneSlugPerLine(t *testing.T) {
	var out strings.Builder
	if err := printSlugs(&out, []string{"rustic-alpha-2", "halogen3-0"}); err != nil {
		t.Fatalf("printSlugs: %v", err)
	}
	if got, want := out.String(), "rustic-alpha-2\nhalogen3-0\n"; got != want {
		t.Errorf("printed %q, want %q", got, want)
	}
}

func TestPreparePassesOnTheEngineListError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "engines.tsv")
	var out strings.Builder
	err := run(context.Background(), []string{"prepare", missing, "stone.exe", t.TempDir()}, &out)
	if !errors.Is(err, os.ErrNotExist) || out.Len() != 0 {
		t.Errorf("run = %v, printed %q; want ErrNotExist and nothing printed", err, out.String())
	}
}
