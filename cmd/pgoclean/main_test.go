package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeProfile(t *testing.T, path string, raw []byte) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), profileMode); err != nil {
		t.Fatal(err)
	}
}

func readProfile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if _, err := out.ReadFrom(zr); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func stringEntry(s string) []byte {
	return append([]byte{6<<3 | 2, byte(len(s))}, s...)
}

func TestRunWritesTheCleanedProfile(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "cpu.pprof"), filepath.Join(dir, "default.pgo")
	writeProfile(t, in, stringEntry("/tmp/go-build1/bench.test"))
	if err := run([]string{in, out}); err != nil {
		t.Fatal(err)
	}
	if got, want := readProfile(t, out), stringEntry("bench.test"); !bytes.Equal(got, want) {
		t.Fatalf("wrote %q, want %q", got, want)
	}
}

func TestRunNeedsAnInputAndAnOutput(t *testing.T) {
	for _, args := range [][]string{nil, {"cpu.pprof"}, {"cpu.pprof", "default.pgo", "extra"}} {
		if err := run(args); !errors.Is(err, errUsage) {
			t.Errorf("run(%q) = %v, want %v", args, err, errUsage)
		}
	}
}

func TestRunWritesNothingForAnInputThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "cpu.pprof"), filepath.Join(dir, "default.pgo")
	writeProfile(t, in, []byte{0x80})
	if err := run([]string{in, out}); err == nil {
		t.Fatal("run succeeded on a truncated profile")
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("output exists after a failed run: %v", err)
	}
}

func TestRunReportsAMissingInput(t *testing.T) {
	dir := t.TempDir()
	if err := run([]string{filepath.Join(dir, "missing"), filepath.Join(dir, "out")}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("run = %v, want %v", err, os.ErrNotExist)
	}
}
