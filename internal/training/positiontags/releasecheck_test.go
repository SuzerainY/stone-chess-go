package positiontags

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

const gzipTrailer = 8

type summaries map[string]Summary

func (m summaries) summarise(corpus []string) (Summary, error) {
	key := strings.Join(corpus, "\n")
	if s, ok := m[key]; ok {
		return s, nil
	}
	s, err := Summarise(corpus)
	m[key] = s
	return s, err
}

func madeUpCorpus(t *testing.T) []string {
	t.Helper()
	var corpus []string
	for _, e := range allExamples(t) {
		p := mustParse(t, e.fen)
		if line := CorpusLine(&p); !slices.Contains(corpus, line) {
			corpus = append(corpus, line)
		}
	}
	return corpus
}

func everyTagAll() *[NumTags]bool {
	var all [NumTags]bool
	for t := range all {
		all[t] = true
	}
	return &all
}

func releaseOf(t *testing.T, cache summaries, version string, corpus []string) Release {
	t.Helper()
	s, err := cache.summarise(corpus)
	if err != nil {
		t.Fatal(err)
	}
	return NewRelease(version, "source", corpus, &s, everyTagAll())
}

type releaseCase struct {
	name     string
	releases []Release
	version  string
	corpus   []string
	want     error
}

func releaseCases(t *testing.T, cache summaries) []releaseCase {
	t.Helper()
	corpus := madeUpCorpus(t)
	half := corpus[:len(corpus)/2]
	at := func(version string) Release { return releaseOf(t, cache, version, corpus) }
	first, firstOfHalf := at("1.0.0"), releaseOf(t, cache, "1.0.0", half)
	edited := slices.Clone(corpus)
	edited[0], edited[1] = edited[1], edited[0]
	renamed, changed, fewer, stale := at("1.0.0"), at("1.0.0"), at("1.0.0"), at("1.0.0")
	renamed.Tags[3].Name = "phase-opening"
	changed.Tags[5].Fingerprint[0] ^= 1
	fewer.Tags = fewer.Tags[:NumTags-1]
	fewerPatched, changedPatched := at("1.2.3"), at("1.2.3")
	fewerPatched.Tags = fewerPatched.Tags[:NumTags-1]
	changedPatched.Tags[5].Fingerprint[0] ^= 1
	intoContext, outOfContext := at("1.0.0"), at("1.0.0")
	intoContext.Tags[PhasePawnEnding].Context = false
	outOfContext.Tags[RookEnding].Context = true
	stale.Tags[7].Members++
	return []releaseCase{
		{"a draft with no release", nil, "0.1.0", nil, nil},
		{"a draft with a release", []Release{first}, "0.2.0", corpus, errDraftReleased},
		{"a first release", []Release{first}, "1.0.0", corpus, nil},
		{"a version with no entry", []Release{first}, "1.0.1", corpus, errUnreleased},
		{"an edited corpus", []Release{first}, "1.0.0", edited, errCorpusEdited},
		{"a corpus past the release", []Release{firstOfHalf}, "1.0.0", corpus, errCorpusUnreleased},
		{"a stale entry", []Release{stale}, "1.0.0", corpus, errReleaseStale},
		{"a renamed bit", []Release{renamed}, "1.0.0", corpus, errBitMoved},
		{"a patch with nothing changed", []Release{first, at("1.0.1")}, "1.0.1", corpus, nil},
		{"a minor with nothing changed", []Release{first, at("1.1.0")}, "1.1.0", corpus, errBump},
		{"a patch after appending", []Release{firstOfHalf, at("1.0.1")}, "1.0.1", corpus, nil},
		{"a minor for a new tag", []Release{fewer, at("1.1.0")}, "1.1.0", corpus, nil},
		{"a patch for a new tag", []Release{fewer, at("1.0.1")}, "1.0.1", corpus, errBump},
		{"a major for a new tag", []Release{fewer, at("2.0.0")}, "2.0.0", corpus, errBump},
		{"a major for a changed tag", []Release{changed, at("2.0.0")}, "2.0.0", corpus, nil},
		{"a minor for a changed tag", []Release{changed, at("1.1.0")}, "1.1.0", corpus, errBump},
		{"a major for a renamed bit", []Release{renamed, at("2.0.0")}, "2.0.0", corpus, errBitMoved},
		{"a minor resets the patch", []Release{fewerPatched, at("1.3.0")}, "1.3.0", corpus, nil},
		{"a minor keeping the patch", []Release{fewerPatched, at("1.3.3")}, "1.3.3", corpus, errBump},
		{"a major resets the rest", []Release{changedPatched, at("2.0.0")}, "2.0.0", corpus, nil},
		{"a major keeping the rest", []Release{changedPatched, at("2.2.3")}, "2.2.3", corpus, errBump},
		{"a major for a type moved into context", []Release{intoContext, at("2.0.0")}, "2.0.0", corpus, nil},
		{"a patch for a type moved into context", []Release{intoContext, at("1.0.1")}, "1.0.1", corpus, errBump},
		{"a major for a type moved out of context", []Release{outOfContext, at("2.0.0")}, "2.0.0", corpus, nil},
		{"a minor for a type moved out of context", []Release{outOfContext, at("1.1.0")}, "1.1.0", corpus, errBump},
		{"falling versions", []Release{at("1.1.0"), at("1.0.5")}, "1.0.5", corpus, errVersionOrder},
	}
}

func TestTheReleaseChecks(t *testing.T) {
	cache := summaries{}
	for _, c := range releaseCases(t, cache) {
		err := checkReleases(c.releases, c.version, c.corpus, cache.summarise)
		if (c.want == nil) != (err == nil) || !errors.Is(err, c.want) && c.want != nil {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}

func TestATagNeedsFiftyMembersAndNonMembersUnlessItTookAllItsMembers(t *testing.T) {
	r := Release{Positions: 1000, Tags: []ReleasedTag{{Name: "a", Members: 50}, {Name: "b", Members: 950}}}
	if err := checkCoverage(&r); err != nil {
		t.Errorf("50 members and 50 non-members: %v", err)
	}
	r.Tags[0].Members = 49
	if err := checkCoverage(&r); !errors.Is(err, errUncovered) {
		t.Errorf("49 members: %v, want %v", err, errUncovered)
	}
	r.Tags[0].AllMembers = true
	if err := checkCoverage(&r); err != nil {
		t.Errorf("49 members, all the training set has: %v", err)
	}
	r.Tags[1].Members = 951
	if err := checkCoverage(&r); !errors.Is(err, errUncovered) {
		t.Errorf("49 non-members: %v, want %v", err, errUncovered)
	}
}

func TestAReleaseReadsBackAsWritten(t *testing.T) {
	cache := summaries{}
	corpus := madeUpCorpus(t)
	releases := []Release{releaseOf(t, cache, "1.0.0", corpus[:3]), releaseOf(t, cache, "1.1.0", corpus)}
	releases[1].Tags[4].AllMembers = false
	text := releases[0].Format() + releases[1].Format()
	got, err := ParseReleases(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Format()+got[1].Format() != text {
		t.Errorf("read back %d releases:\n%s", len(got), text)
	}
}

func TestParseReleasesRefuses(t *testing.T) {
	sum := strings.Repeat("ab", 32)
	head := "version 1.0.0\nsource s\ncorpus 2 " + sum + "\npositions 9\nset " + sum + "\n"
	for name, text := range map[string]string{
		"a line before a version": "source x\n",
		"a bad version":           "version 1.0\n",
		"a short hash":            "version 1.0.0\nset abcd\n",
		"an unknown key":          "version 1.0.0\ncolour blue\n",
		"a bad tag draw":          head + "tag 0 phase-pawn-ending " + sum + " 3 some specific\n\n",
		"a bad member count":      head + "tag 0 phase-pawn-ending " + sum + " x all specific\n\n",
		"a negative member count": head + "tag 0 phase-pawn-ending " + sum + " -3 all specific\n\n",
		"a bad corpus count":      "version 1.0.0\ncorpus x " + sum + "\n",
		"a version alone":         "version 1.0.0\n\n",
		"a bad tag kind":          head + "tag 0 phase-pawn-ending " + sum + " 3 all general\n\n",
		"a tag without its kind":  head + "tag 0 phase-pawn-ending " + sum + " 3 all\n\n",
		"a missing source":        strings.Replace(head, "source s\n", "", 1) + "\n",
		"a repeated key":          head + "positions 9\n\n",
		"keys out of order":       strings.Replace(head, "source s\n", "", 1) + "source s\n\n",
		"a count with a sign":     strings.Replace(head, "positions 9", "positions +9", 1) + "\n",
		"no blank line after":     head,
	} {
		if _, err := ParseReleases(strings.NewReader(text)); !errors.Is(err, ErrReleases) {
			t.Errorf("%s: %v, want %v", name, err, ErrReleases)
		}
	}
}

func FuzzParseReleases(f *testing.F) {
	sum := strings.Repeat("ab", 32)
	f.Add("version 1.0.0\nsource s\ncorpus 2 " + sum + "\npositions 9\nset " + sum + "\ntag 0 a " + sum + " 3 all context\n\n")
	f.Add("version 0.0.0")
	f.Fuzz(func(t *testing.T, text string) {
		releases, err := ParseReleases(strings.NewReader(text))
		if err == nil && formatReleases(releases) != text {
			t.Fatalf("%q was accepted but formats as %q", text, formatReleases(releases))
		}
	})
}

func TestTheCorpusReadsBackAsWrittenAndRefusesBadLines(t *testing.T) {
	corpus := madeUpCorpus(t)
	var packed strings.Builder
	if err := WriteCorpus(&packed, corpus); err != nil {
		t.Fatal(err)
	}
	got, err := ReadCorpus(strings.NewReader(packed.String()))
	if err != nil || !slices.Equal(got, corpus) {
		t.Fatalf("read back %d of %d lines: %v", len(got), len(corpus), err)
	}
	for _, line := range []string{
		"8/8/8/8/8/8/8/8 w",
		"4k3/8/8/8/8/8/8/4K2R w KQ",
		"4k3/8/8/8/8/8/8/4K3  w",
		"4k3/8/8/8/8/8/8/4R1K1 b",
	} {
		if _, err := Summarise([]string{line}); !errors.Is(err, ErrCorpusLine) {
			t.Errorf("%q: %v, want %v", line, err, ErrCorpusLine)
		}
	}
}

func TestTheCorpusMovesTheFingerprint(t *testing.T) {
	cache := summaries{}
	without, err := cache.summarise(nil)
	if err != nil {
		t.Fatal(err)
	}
	with, err := cache.summarise(madeUpCorpus(t)[:1])
	if err != nil {
		t.Fatal(err)
	}
	if without.Set == with.Set || with.Positions != without.Positions+1 {
		t.Errorf("one corpus line left the fingerprint or the count where they were")
	}
}

func TestTheCorpusHashIsTheSHA256OfTheUnzippedFile(t *testing.T) {
	corpus := madeUpCorpus(t)
	var packed bytes.Buffer
	if err := WriteCorpus(&packed, corpus); err != nil {
		t.Fatal(err)
	}
	unzip, err := gzip.NewReader(&packed)
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(unzip)
	if err != nil {
		t.Fatal(err)
	}
	if CorpusHash(corpus) != sha256.Sum256(text) {
		t.Error("the corpus hash is not what sha256sum says of the unzipped file")
	}
}

func TestACorpusCutShortOrDamagedIsRefused(t *testing.T) {
	var packed bytes.Buffer
	if err := WriteCorpus(&packed, madeUpCorpus(t)); err != nil {
		t.Fatal(err)
	}
	whole := packed.Bytes()
	for n := range len(whole) {
		if lines, err := ReadCorpus(bytes.NewReader(whole[:n])); err == nil {
			t.Fatalf("the first %d of %d bytes read as %d lines", n, len(whole), len(lines))
		}
	}
	for _, at := range []int{len(whole) / 2, len(whole) - gzipTrailer} {
		damaged := bytes.Clone(whole)
		damaged[at] ^= 0xff
		if lines, err := ReadCorpus(bytes.NewReader(damaged)); err == nil {
			t.Errorf("a damaged byte %d of %d read as %d lines", at, len(whole), len(lines))
		}
	}
}
