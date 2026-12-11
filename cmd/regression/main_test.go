package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRequestReadsTheEngineAndTheSuite(t *testing.T) {
	r, err := parseRequest([]string{"-engine", "stone.exe", "suite.epd"})
	if err != nil || r != (request{engine: "stone.exe", suite: "suite.epd"}) {
		t.Errorf("parseRequest = %+v, %v", r, err)
	}
}

func TestParseRequestRejectsMissingArguments(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no engine", []string{"suite.epd"}, errEngine},
		{"no suite", []string{"-engine", "stone.exe"}, errSuite},
		{"two suites", []string{"-engine", "stone.exe", "a.epd", "b.epd"}, errSuite},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := parseRequest(c.args); !errors.Is(err, c.want) {
				t.Errorf("parseRequest(%q) = %v, want %v", c.args, err, c.want)
			}
		})
	}
}

func TestRunRejectsAMalformedSuiteBeforeStartingTheEngine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suite.epd")
	if err := os.WriteFile(path, []byte("not a suite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "no-such-engine")
	err := run(t.Context(), []string{"-engine", missing, path}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "parse "+path) {
		t.Errorf("run = %v, want a parse error naming %s", err, path)
	}
}

func TestRunReportsAMissingSuiteFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "suite.epd")
	err := run(t.Context(), []string{"-engine", "stone.exe", missing}, io.Discard)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("run = %v, want os.ErrNotExist", err)
	}
}
