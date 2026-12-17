package main

import (
	"errors"
	"io"
	"testing"
)

func TestUnknownOrMissingCommandsAreRefused(t *testing.T) {
	for _, args := range [][]string{nil, {"books"}, {"-out", "x"}} {
		if err := run(args, io.Discard, io.Discard); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) = %v, want %v", args, err, errUsage)
		}
	}
}

func TestRunPassesTheArgumentsToTheCommand(t *testing.T) {
	if err := run([]string{"book"}, io.Discard, io.Discard); !errors.Is(err, errNoDirectory) {
		t.Errorf("book without -out gives %v, want %v", err, errNoDirectory)
	}
	if err := run([]string{"book-check"}, io.Discard, io.Discard); !errors.Is(err, errCheckUsage) {
		t.Errorf("book-check without a directory gives %v, want %v", err, errCheckUsage)
	}
}
