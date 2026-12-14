package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRunRefusesArguments(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"16"}, &out); !errors.Is(err, errUsage) || out.Len() != 0 {
		t.Fatalf("an argument gives %v and %q, want the usage error and no output", err, out.String())
	}
}

func TestRunWritesTheCutoffReport(t *testing.T) {
	var out strings.Builder
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "bench: ") {
		t.Fatalf("the report starts %q, want the bench line", out.String())
	}
}
