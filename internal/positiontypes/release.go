package positiontypes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	keyVersion   = "version"
	keySource    = "source"
	keyCorpus    = "corpus"
	keyPositions = "positions"
	keySet       = "set"
	keyTag       = "tag"
	allMembers   = "all"
	drawnMembers = "drawn"
	contextTag   = "context"
	specificTag  = "specific"
	tagFields    = 7
	pairFields   = 2
	corpusCells  = 3
)

var ErrReleases = errors.New("malformed versions file")

type ReleasedTag struct {
	Bit         int
	Name        string
	Fingerprint [sha256.Size]byte
	Members     int
	AllMembers  bool
	Context     bool
}

type Release struct {
	Version   string
	Source    string
	Lines     int
	Corpus    [sha256.Size]byte
	Positions int
	Set       [sha256.Size]byte
	Tags      []ReleasedTag
}

func CorpusHash(lines []string) [sha256.Size]byte {
	h := sha256.New()
	for _, line := range lines {
		h.Write([]byte(line + "\n"))
	}
	return [sha256.Size]byte(h.Sum(nil))
}

func NewRelease(version, source string, corpus []string, s *Summary, all *[NumTags]bool) Release {
	r := Release{
		Version: version, Source: source, Lines: len(corpus), Corpus: CorpusHash(corpus),
		Positions: s.Positions, Set: s.Set,
	}
	for t := range NumTags {
		r.Tags = append(r.Tags, ReleasedTag{
			int(t), t.String(), s.Tags[t].Fingerprint, s.Tags[t].Members, all[t], contextMask.Has(t),
		})
	}
	return r
}

func (r *Release) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n%s %s\n%s %d %x\n%s %d\n%s %x\n", keyVersion, r.Version, keySource, r.Source,
		keyCorpus, r.Lines, r.Corpus, keyPositions, r.Positions, keySet, r.Set)
	for _, t := range r.Tags {
		draw := [2]string{drawnMembers, allMembers}[indicator(t.AllMembers)]
		kind := [2]string{specificTag, contextTag}[indicator(t.Context)]
		fmt.Fprintf(&b, "%s %d %s %x %d %s %s\n", keyTag, t.Bit, t.Name, t.Fingerprint, t.Members, draw, kind)
	}
	b.WriteString("\n")
	return b.String()
}

func ParseReleases(r io.Reader) ([]Release, error) {
	text, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var releases []Release
	for n, line := range strings.Split(string(text), "\n") {
		if err := parseReleaseLine(&releases, line); err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", ErrReleases, n+1, err)
		}
	}
	if formatReleases(releases) != string(text) {
		return nil, fmt.Errorf("%w: not as Format writes it", ErrReleases)
	}
	return releases, nil
}

func formatReleases(releases []Release) string {
	var b strings.Builder
	for i := range releases {
		b.WriteString(releases[i].Format())
	}
	return b.String()
}

func parseCount(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%q is not a count", s)
	}
	return n, nil
}

func parseReleaseLine(releases *[]Release, line string) error {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}
	if fields[0] == keyVersion {
		*releases = append(*releases, Release{})
	}
	if len(*releases) == 0 {
		return errors.New("the first line must name a version")
	}
	return (&(*releases)[len(*releases)-1]).parseField(fields)
}

func (r *Release) parseField(fields []string) error {
	var err error
	switch {
	case fields[0] == keyTag && len(fields) == tagFields:
		err = r.parseTag(fields)
	case fields[0] == keyCorpus && len(fields) == corpusCells:
		r.Lines, err = parseCount(fields[1])
		err = errors.Join(err, parseHash(fields[2], &r.Corpus))
	case len(fields) != pairFields:
		err = fmt.Errorf("unexpected %q", strings.Join(fields, " "))
	default:
		err = r.parsePair(fields[0], fields[1])
	}
	return err
}

func (r *Release) parsePair(key, value string) error {
	var err error
	switch key {
	case keyVersion:
		_, err = parseSemver(value)
		r.Version = value
	case keySource:
		r.Source = value
	case keyPositions:
		r.Positions, err = parseCount(value)
	case keySet:
		err = parseHash(value, &r.Set)
	default:
		err = fmt.Errorf("unknown key %q", key)
	}
	return err
}

func (r *Release) parseTag(fields []string) error {
	t := ReleasedTag{Name: fields[2], AllMembers: fields[5] == allMembers, Context: fields[6] == contextTag}
	bit, errBit := parseCount(fields[1])
	members, errMembers := parseCount(fields[4])
	t.Bit, t.Members = bit, members
	r.Tags = append(r.Tags, t)
	return errors.Join(errBit, errMembers, parseHash(fields[3], &r.Tags[len(r.Tags)-1].Fingerprint))
}

func parseHash(s string, sum *[sha256.Size]byte) error {
	decoded, err := hex.DecodeString(s)
	if err != nil || len(decoded) != sha256.Size {
		return fmt.Errorf("%q is not a SHA-256", s)
	}
	*sum = [sha256.Size]byte(decoded)
	return nil
}

type semver [3]int

func parseSemver(s string) (semver, error) {
	parts := strings.Split(s, ".")
	var v semver
	if len(parts) != len(v) {
		return v, fmt.Errorf("version %q is not MAJOR.MINOR.PATCH", s)
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || strconv.Itoa(n) != part {
			return v, fmt.Errorf("version %q is not MAJOR.MINOR.PATCH", s)
		}
		v[i] = n
	}
	return v, nil
}
