package gauntlet

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeRoster(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "engines.tsv")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readArgs(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPrepareWritesTheFastchessArgumentsOfEveryEngineAndReturnsTheSlugs(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone 0.1.0")
	rustic := newFakeEngine(t, "rustic.exe", "id name Rustic Alpha 2", hashOption)
	halogen := newFakeEngine(t, "halogen.exe", "id name Halogen3.0", hashOption)
	engines := writeRoster(t, rosterText(
		row("Stone", "", "", "", ""),
		row("Rustic Alpha 2", "1720", "20", rustic.sum, rustic.path, "Hash=128"),
		row("Halogen3.0", "1991", "19", halogen.sum, halogen.path, "Hash=128"),
	))
	dir := filepath.Join(t.TempDir(), "args")
	slugs, err := Prepare(checkContext(t), engines, stone.path, dir)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if got, want := strings.Join(slugs, ","), "rustic-alpha-2,halogen3-0"; got != want {
		t.Errorf("slugs = %q, want %q", got, want)
	}
	files := map[string]string{
		StoneArgsFile:                    "-engine\ncmd=" + stone.path + "\nname=Stone\n",
		AnchorArgsFile("rustic-alpha-2"): "-engine\ncmd=" + rustic.path + "\nname=Rustic Alpha 2\noption.Hash=128\n",
		AnchorArgsFile("halogen3-0"):     "-engine\ncmd=" + halogen.path + "\nname=Halogen3.0\noption.Hash=128\n",
	}
	for name, want := range files {
		if got := readArgs(t, dir, name); got != want {
			t.Errorf("%s =\n%s\nwant\n%s", name, got, want)
		}
	}
}

func TestPrepareWritesNoArgumentsWhenAnEngineFailsItsCheck(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	anchor := newFakeEngine(t, "anchor.exe", "id name Halogen3.0", hashOption)
	engines := writeRoster(t, rosterText(
		row("Stone", "", "", "", ""),
		row("Halogen3.0", "1991", "19", anchor.sum, anchor.path, "Hash=4096"),
	))
	dir := filepath.Join(t.TempDir(), "args")
	if _, err := Prepare(checkContext(t), engines, stone.path, dir); err == nil {
		t.Fatal("Prepare succeeded with an out-of-range Hash")
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the arguments directory exists after a failed check: %v", err)
	}
}

func TestPrepareNamesTheEngineListInAParseError(t *testing.T) {
	engines := writeRoster(t, "name\tpath\n")
	_, err := Prepare(checkContext(t), engines, absolute(t, "/stone.exe"), t.TempDir())
	if !errors.Is(err, errHeader) || !strings.Contains(err.Error(), engines) {
		t.Errorf("Prepare = %v, want errHeader naming %s", err, engines)
	}
}

func TestPrepareRefusesAMissingEngineList(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "engines.tsv")
	_, err := Prepare(checkContext(t), missing, absolute(t, "/stone.exe"), t.TempDir())
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Prepare = %v, want ErrNotExist", err)
	}
}
