package positiontypes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	coverageMinimum = 50
	versionsPath    = "versions.txt"
)

type bump uint8

const (
	patchBump bump = iota
	minorBump
	majorBump
)

var (
	errDraftReleased    = errors.New("a draft version has no released entry")
	errUnreleased       = errors.New("the last released entry is not Version")
	errCorpusEdited     = errors.New("the corpus is append-only, but a released prefix changed")
	errCorpusUnreleased = errors.New("the corpus has lines past the last release")
	errBitMoved         = errors.New("a released bit no longer has its name")
	errReleaseStale     = errors.New("the last release does not match the tags over its corpus")
	errUncovered        = errors.New("a tag has too few members or non-members in the corpus")
	errBump             = errors.New("the version is not the smallest bump the change needs")
	errVersionOrder     = errors.New("released versions must rise")
)

type summariser func(corpus []string) (Summary, error)

func readReleases(t *testing.T) []Release {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", versionsPath))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	releases, err := ParseReleases(f)
	if err != nil {
		t.Fatal(err)
	}
	return releases
}

func checkReleases(releases []Release, version string, corpus []string, summarise summariser) error {
	current, err := parseSemver(version)
	if err != nil {
		return err
	}
	if current[0] == 0 {
		return errorIf(len(releases) > 0, errDraftReleased)
	}
	if len(releases) == 0 || releases[len(releases)-1].Version != version {
		return errUnreleased
	}
	errs := []error{checkOrder(releases), checkCorpus(releases, corpus)}
	for i := range releases {
		errs = append(errs, checkBits(&releases[i]))
	}
	last := &releases[len(releases)-1]
	errs = append(errs, checkLast(last, corpus, summarise), checkCoverage(last))
	if len(releases) > 1 {
		errs = append(errs, checkBump(&releases[len(releases)-2], current, corpus, summarise))
	}
	return errors.Join(errs...)
}

func errorIf(broken bool, err error) error {
	if broken {
		return err
	}
	return nil
}

func checkOrder(releases []Release) error {
	for i := 1; i < len(releases); i++ {
		before, errBefore := parseSemver(releases[i-1].Version)
		after, errAfter := parseSemver(releases[i].Version)
		if errBefore != nil || errAfter != nil || !semverBefore(before, after) {
			return fmt.Errorf("%w: %s then %s", errVersionOrder, releases[i-1].Version, releases[i].Version)
		}
	}
	return nil
}

func semverBefore(a, b semver) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func checkCorpus(releases []Release, corpus []string) error {
	for i := range releases {
		r := &releases[i]
		if r.Lines > len(corpus) || CorpusHash(corpus[:r.Lines]) != r.Corpus {
			return fmt.Errorf("%w: release %s, its first %d lines", errCorpusEdited, r.Version, r.Lines)
		}
	}
	return errorIf(releases[len(releases)-1].Lines != len(corpus), errCorpusUnreleased)
}

func checkBits(r *Release) error {
	for _, released := range r.Tags {
		if released.Bit >= int(NumTags) || Tag(released.Bit).String() != released.Name {
			return fmt.Errorf("%w: release %s, bit %d %s", errBitMoved, r.Version, released.Bit, released.Name)
		}
	}
	return nil
}

func checkLast(last *Release, corpus []string, summarise summariser) error {
	if len(last.Tags) != int(NumTags) {
		return fmt.Errorf("%w: it lists %d tags, the table %d", errReleaseStale, len(last.Tags), NumTags)
	}
	released := corpus[:min(last.Lines, len(corpus))]
	s, err := summarise(released)
	if err != nil {
		return err
	}
	var all [NumTags]bool
	for i := range last.Tags {
		all[i] = last.Tags[i].AllMembers
	}
	want := NewRelease(last.Version, last.Source, released, &s, &all)
	return errorIf(want.Format() != last.Format(), errReleaseStale)
}

func checkCoverage(last *Release) error {
	for _, released := range last.Tags {
		members := released.Members >= coverageMinimum || released.AllMembers
		if !members || last.Positions-released.Members < coverageMinimum {
			return fmt.Errorf("%w: %s, %d of %d", errUncovered, released.Name, released.Members, last.Positions)
		}
	}
	return nil
}

func requiredBump(previous *Release, s *Summary) bump {
	for _, released := range previous.Tags {
		moved := released.Bit >= int(NumTags) || Tag(released.Bit).String() != released.Name
		if moved || s.Tags[released.Bit].Fingerprint != released.Fingerprint ||
			contextMask.Has(Tag(released.Bit)) != released.Context {
			return majorBump
		}
	}
	return bump(indicator(len(previous.Tags) < int(NumTags)))
}

func bumped(v semver, b bump) semver {
	return [3]semver{{v[0], v[1], v[2] + 1}, {v[0], v[1] + 1, 0}, {v[0] + 1, 0, 0}}[b]
}

func checkBump(previous *Release, current semver, corpus []string, summarise summariser) error {
	s, err := summarise(corpus[:min(previous.Lines, len(corpus))])
	if err != nil {
		return err
	}
	from, err := parseSemver(previous.Version)
	if err != nil {
		return err
	}
	if want := bumped(from, requiredBump(previous, &s)); want != current {
		return fmt.Errorf("%w: from %s, want %d.%d.%d", errBump, previous.Version, want[0], want[1], want[2])
	}
	return nil
}

func TestTheVersionsFileAgreesWithVersionTheTableAndTheCorpus(t *testing.T) {
	corpus, err := EmbeddedCorpus()
	if err != nil {
		t.Fatal(err)
	}
	if err := checkReleases(readReleases(t), Version, corpus, Summarise); err != nil {
		t.Error(err)
	}
}
