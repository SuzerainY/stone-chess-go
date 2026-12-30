package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/tagcorpus"
)

const earlierVersions = "versions.txt"

var (
	earlierCorpus = []string{"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w", "k7/8/8/8/8/8/8/7K b"}
	drawnTags     = []positiontypes.Tag{positiontypes.RookEnding, positiontypes.Outpost}
)

func tagCorpus(t *testing.T, args ...string) error {
	t.Helper()
	return run(append([]string{"tag-corpus"}, args...), io.Discard, io.Discard)
}

func earlierRelease() positiontypes.Release {
	r := positiontypes.Release{Version: "1.0.0", Source: "earlier", Lines: len(earlierCorpus)}
	for tag := range positiontypes.NumTags {
		r.Tags = append(r.Tags, positiontypes.ReleasedTag{Bit: int(tag), Name: tag.String(), AllMembers: true})
	}
	return r
}

func writeEarlier(t *testing.T, versions string) string {
	t.Helper()
	dir := t.TempDir()
	var packed bytes.Buffer
	if err := positiontypes.WriteCorpus(&packed, earlierCorpus); err != nil {
		t.Fatal(err)
	}
	err := errors.Join(os.WriteFile(filepath.Join(dir, corpusFileName), packed.Bytes(), fileMode),
		os.WriteFile(filepath.Join(dir, earlierVersions), []byte(versions), fileMode))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func readCorpusFile(t *testing.T, path string) []string {
	t.Helper()
	lines, err := positiontypes.ReadCorpus(bytes.NewReader(readBytes(t, path)))
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func readRelease(t *testing.T, path string) positiontypes.Release {
	t.Helper()
	releases, err := positiontypes.ParseReleases(bytes.NewReader(readBytes(t, path)))
	if err != nil || len(releases) != 1 {
		t.Fatalf("%s: %d releases, %v", path, len(releases), err)
	}
	return releases[0]
}

func TestTagCorpusAppendsItsDrawsToTheCorpusAndWritesTheirVersionsEntry(t *testing.T) {
	release := earlierRelease()
	games, earlier := labelledGames(t), writeEarlier(t, release.Format())
	out := filepath.Join(t.TempDir(), "corpus")
	err := tagCorpus(t, "-out", out, "-version", "1.1.0", "-real", "20", "-tags", "rook-ending,outpost",
		"-corpus", filepath.Join(earlier, corpusFileName), "-versions", filepath.Join(earlier, earlierVersions), games)
	if err != nil {
		t.Fatal(err)
	}
	corpus := readCorpusFile(t, filepath.Join(out, corpusFileName))
	release = readRelease(t, filepath.Join(out, releaseFileName))
	source := sha256Text(readBytes(t, filepath.Join(games, headerName)))
	if release.Version != "1.1.0" || release.Source != source || release.Lines != len(corpus) ||
		release.Corpus != positiontypes.CorpusHash(corpus) || len(release.Tags) != int(positiontypes.NumTags) {
		t.Errorf("the entry %s from %s over %d lines does not describe the %d-line corpus", release.Version,
			release.Source, release.Lines, len(corpus))
	}
	if !slices.Equal(corpus[:min(len(corpus), len(earlierCorpus))], earlierCorpus) {
		t.Error("the corpus does not start with the earlier corpus")
	}
	checkDraws(t, corpus, &release)
	draws := fmt.Sprintf("corpus lines %d, then %d\n", len(earlierCorpus), len(corpus))
	if !strings.HasPrefix(readText(t, filepath.Join(out, drawsFileName)), draws) {
		t.Errorf("the draws file does not start %q", draws)
	}
}

func checkDraws(t *testing.T, corpus []string, release *positiontypes.Release) {
	t.Helper()
	sets := labelledTags(t, netdata.Train)
	lines, overridden := len(earlierCorpus)+min(20, len(sets)), false
	for _, tag := range drawnTags {
		members := countOf(sets, tag)
		lines += min(members, tagcorpus.PerSide) + min(len(sets)-members, tagcorpus.PerSide)
		overridden = overridden || members >= tagcorpus.PerSide
	}
	if !overridden {
		t.Fatal("no drawn tag has a full draw of members, so no earlier mark is replaced")
	}
	if len(corpus) != lines {
		t.Errorf("%d corpus lines, want %d", len(corpus), lines)
	}
	for tag := range positiontypes.NumTags {
		want := !slices.Contains(drawnTags, tag) || countOf(sets, tag) < tagcorpus.PerSide
		if release.Tags[tag].AllMembers != want {
			t.Errorf("%s: all-members mark %v, want %v", tag, release.Tags[tag].AllMembers, want)
		}
	}
}

func TestTagCorpusDrawsEveryTagUnlessToldWhichToDraw(t *testing.T) {
	out := filepath.Join(t.TempDir(), "corpus")
	for _, c := range []struct {
		args []string
		want positiontypes.Set
	}{
		{nil, 1<<positiontypes.NumTags - 1},
		{[]string{"-tags", "rook-ending,outpost"}, 1<<positiontypes.RookEnding | 1<<positiontypes.Outpost},
	} {
		o, err := parseTagCorpusOptions(append(c.args, "-out", out, "-version", "1.0.0", "games"), io.Discard)
		if err != nil || o.tags != c.want {
			t.Errorf("%q: tags %b, %v; want %b", c.args, o.tags, err, c.want)
		}
	}
}

func TestTagCorpusRefusesBeforeReadingTheGames(t *testing.T) {
	out, missing := filepath.Join(t.TempDir(), "corpus"), filepath.Join(t.TempDir(), "no-games")
	drawTo := []string{"-out", out, "-version", "1.0.0"}
	earlier, renamed := earlierRelease(), earlierRelease()
	renamed.Tags[positiontypes.Outpost].Name = positiontypes.RookEnding.String()
	valid := earlier.Format()
	cases := []struct {
		name     string
		args     []string
		versions string
		want     error
	}{
		{"no version", []string{"-out", out}, valid, errTagCorpusUsage},
		{"no out", []string{"-version", "1.0.0"}, valid, errTagCorpusUsage},
		{"a negative real sample", []string{"-out", out, "-version", "1.0.0", "-real", "-1"}, valid, errTagCorpusUsage},
		{"an unknown tag", []string{"-out", out, "-version", "1.0.0", "-tags", "trapped-piece"}, valid, errUnknownTag},
		{"an existing out", []string{"-out", t.TempDir(), "-version", "1.0.0"}, valid, os.ErrExist},
		{"an empty versions file", drawTo, "", errNoRelease},
		{"a malformed versions file", drawTo, "version 1\n", positiontypes.ErrReleases},
		{"a released bit renamed", drawTo, renamed.Format(), errReleasedBit},
	}
	for _, c := range cases {
		versions := filepath.Join(writeEarlier(t, c.versions), earlierVersions)
		err := tagCorpus(t, slices.Concat(c.args, []string{"-versions", versions, missing})...)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
