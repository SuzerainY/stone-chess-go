package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
	"github.com/SuzerainY/stone-chess-go/internal/training/positiontags"
	"github.com/SuzerainY/stone-chess-go/internal/training/tagcorpus"
)

func tagCorpus(t *testing.T, args ...string) error {
	t.Helper()
	return run(append([]string{"tag-corpus"}, args...), io.Discard, io.Discard)
}

func readCorpusFile(t *testing.T, path string) []string {
	t.Helper()
	lines, err := positiontags.ReadCorpus(bytes.NewReader(readBytes(t, path)))
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func readRelease(t *testing.T, path string) positiontags.Release {
	t.Helper()
	releases, err := positiontags.ParseReleases(bytes.NewReader(readBytes(t, path)))
	if err != nil || len(releases) != 1 {
		t.Fatalf("%s: %d releases, %v", path, len(releases), err)
	}
	return releases[0]
}

func trainMembers(t *testing.T, games string) ([positiontags.NumTags]int, int) {
	t.Helper()
	sets := selectedTags(t, games, netdata.Train)
	var members [positiontags.NumTags]int
	for _, s := range sets {
		for tag := range positiontags.NumTags {
			members[tag] += indicatorOf(s.Has(tag))
		}
	}
	return members, len(sets)
}

func checkDraws(t *testing.T, games string, realCount int, corpus []string, release *positiontags.Release) {
	t.Helper()
	members, records := trainMembers(t, games)
	lines := min(realCount, records)
	for tag := range positiontags.NumTags {
		lines += min(members[tag], tagcorpus.PerSide) + min(records-members[tag], tagcorpus.PerSide)
		if release.Tags[tag].AllMembers != (members[tag] < tagcorpus.PerSide) {
			t.Errorf("%s: %d members in the set, all-members mark %v", tag, members[tag], release.Tags[tag].AllMembers)
		}
	}
	if len(corpus) != lines {
		t.Errorf("%d corpus lines, want %d", len(corpus), lines)
	}
}

func releaseOver(
	t *testing.T, version, source string, corpus []string, marks *positiontags.Release,
) positiontags.Release {
	t.Helper()
	summary, err := positiontags.Summarise(corpus)
	if err != nil {
		t.Fatal(err)
	}
	var all [positiontags.NumTags]bool
	for _, tag := range marks.Tags {
		all[tag.Bit] = tag.AllMembers
	}
	return positiontags.NewRelease(version, source, corpus, &summary, &all)
}

func TestTagCorpusWritesTheCorpusAndItsReleaseEntry(t *testing.T) {
	games := labelledGames(t)
	out := filepath.Join(t.TempDir(), "corpus")
	if err := tagCorpus(t, "-out", out, "-version", "1.0.0", "-real", "20", games); err != nil {
		t.Fatal(err)
	}
	corpus := readCorpusFile(t, filepath.Join(out, corpusFileName))
	release := readRelease(t, filepath.Join(out, releaseFileName))
	checkDraws(t, games, 20, corpus, &release)
	source := sha256Text(readBytes(t, filepath.Join(games, headerName)))
	want := releaseOver(t, "1.0.0", source, corpus, &release)
	if got, want := release.Format(), want.Format(); got != want {
		t.Errorf("the release entry\n%s\nis not the corpus's\n%s", got, want)
	}
	if !strings.HasPrefix(readText(t, filepath.Join(out, drawsFileName)), "corpus lines 0, then ") {
		t.Error("the draws file does not start with the corpus lengths")
	}
}

func TestTagCorpusAppendsToAnExistingCorpusOnly(t *testing.T) {
	games := labelledGames(t)
	root := t.TempDir()
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	if err := tagCorpus(t, "-out", first, "-version", "1.0.0", "-real", "5", games); err != nil {
		t.Fatal(err)
	}
	err := tagCorpus(t, "-out", second, "-version", "1.1.0", "-tags", "outpost",
		"-corpus", filepath.Join(first, corpusFileName), "-versions", filepath.Join(first, releaseFileName), games)
	if err != nil {
		t.Fatal(err)
	}
	before := readCorpusFile(t, filepath.Join(first, corpusFileName))
	after := readCorpusFile(t, filepath.Join(second, corpusFileName))
	if len(after) <= len(before) || !slices.Equal(after[:len(before)], before) {
		t.Errorf("the second corpus of %d lines does not start with the first's %d", len(after), len(before))
	}
	previous := readRelease(t, filepath.Join(first, releaseFileName))
	next := readRelease(t, filepath.Join(second, releaseFileName))
	checkMarksCarried(t, &previous, &next)
}

func checkMarksCarried(t *testing.T, previous, next *positiontags.Release) {
	t.Helper()
	if !slices.ContainsFunc(previous.Tags, func(r positiontags.ReleasedTag) bool { return r.AllMembers }) {
		t.Fatal("the fixture has no tag with fewer members than a draw, so no mark to carry")
	}
	for tag := range positiontags.NumTags {
		if tag != positiontags.Outpost && next.Tags[tag].AllMembers != previous.Tags[tag].AllMembers {
			t.Errorf("%s: all-members mark %v, was %v and not drawn again", tag, next.Tags[tag].AllMembers,
				previous.Tags[tag].AllMembers)
		}
	}
}

func TestTagCorpusRefuses(t *testing.T) {
	games := labelledGames(t)
	existing := t.TempDir()
	cases := []struct {
		name string
		args []string
		want error
	}{
		{"no version", []string{"-out", filepath.Join(t.TempDir(), "c"), games}, errTagCorpusUsage},
		{"no out", []string{"-version", "1.0.0", games}, errTagCorpusUsage},
		{"a negative real sample", []string{"-out", "x", "-version", "1.0.0", "-real", "-1", games}, errTagCorpusUsage},
		{"an unknown tag", []string{"-out", "x", "-version", "1.0.0", "-tags", "trapped-piece", games}, errUnknownTag},
		{"an existing out", []string{"-out", existing, "-version", "1.0.0", games}, os.ErrExist},
	}
	for _, c := range cases {
		if err := tagCorpus(t, c.args...); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}
