package conventions

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var userDirectory = regexp.MustCompile(`(?i:[a-z]:[\\/]users[\\/])|/home/|/Users/`)

func TestPGOProfileNamesNoUserDirectory(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "cmd", "stone", "default.pgo"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if found := userDirectory.Find(profile); found != nil {
		t.Fatalf("cmd/stone/default.pgo names a user directory, %q; make pgo cleans it", found)
	}
}
