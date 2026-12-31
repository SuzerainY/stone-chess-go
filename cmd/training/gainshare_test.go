package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

func gainShare(f *depthGainFiles) (string, error) {
	var out strings.Builder
	err := run([]string{"gain-share", "-shallow", f.shallow, "-deep", f.deep, "-chosen", f.chosen, f.games}, &out,
		io.Discard)
	return out.String(), err
}

func writeChosen(t *testing.T, f *depthGainFiles, text string) {
	t.Helper()
	f.chosen = filepath.Join(t.TempDir(), "chosen.txt")
	writeLabelFile(t, f.chosen, []byte(text))
}

func TestGainShareReadsTheChosenTypesAndHashesEveryInput(t *testing.T) {
	f := newDepthGainFiles(t)
	types, err := typesHead()
	if err != nil {
		t.Fatal(err)
	}
	writeChosen(t, &f, types+"thin-shield\nsafe-checks\n")
	report, err := gainShare(&f)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"gain-share, training ", types,
		fmt.Sprintf("shallow %x %s\n", sha256.Sum256(readBytes(t, f.shallow)), f.shallow),
		fmt.Sprintf("positions %d paired, %d left out by the relabel\n", f.paired, f.leftOut),
		fmt.Sprintf("chosen %x %s\n", sha256.Sum256(readBytes(t, f.chosen)), f.chosen),
		"chosen: thin-shield safe-checks\n",
		fmt.Sprintf(" %12d\n", f.paired),
	} {
		if !strings.Contains(report, line) {
			t.Errorf("no %q in\n%s", line, report)
		}
	}
}

func TestGainShareTakesTheChosenFileDepthGainWrites(t *testing.T) {
	f := newDepthGainFiles(t)
	f.chosen = filepath.Join(t.TempDir(), "chosen.txt")
	if _, err := depthGain(&f); err != nil {
		t.Fatal(err)
	}
	if _, err := gainShare(&f); err != nil {
		t.Fatal(err)
	}
}

func TestGainShareRefusesAChosenFileItCannotUse(t *testing.T) {
	types, err := typesHead()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, text string
		want       error
	}{
		{"another list", "position types 0.0.0 00\nthin-shield\n", errOtherTypes},
		{"an unknown type", types + "thin-shield\nno-such-type\n", errUnknownType},
	}
	f := depthGainFiles{games: labelledGames(t), shallow: "s", deep: "d"}
	for _, c := range cases {
		writeChosen(t, &f, c.text)
		if _, err := gainShare(&f); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if _, ok := positiontypes.TagNamed("no-such-type"); ok {
		t.Fatal("the unknown type's name is a type")
	}
}
