package main

import (
	"io"
	"os"
	"testing"
)

func TestInputWithoutArgsIsStdin(t *testing.T) {
	if input(nil) != os.Stdin {
		t.Fatal("input(nil) is not os.Stdin")
	}
}

func TestInputRunsArgsAsOneCommandThenQuits(t *testing.T) {
	got, err := io.ReadAll(input([]string{"go", "depth", "5"}))
	if err != nil {
		t.Fatal(err)
	}
	if want := "go depth 5\nquit\n"; string(got) != want {
		t.Fatalf("input = %q, want %q", got, want)
	}
}
