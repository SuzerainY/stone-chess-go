package positiontags

import (
	"bufio"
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
	tagFields    = 6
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
		r.Tags = append(r.Tags, ReleasedTag{int(t), t.String(), s.Tags[t].Fingerprint, s.Tags[t].Members, all[t]})
	}
	return r
}

func (r *Release) Format() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n%s %s\n%s %d %x\n%s %d\n%s %x\n", keyVersion, r.Version, keySource, r.Source,
		keyCorpus, r.Lines, r.Corpus, keyPositions, r.Positions, keySet, r.Set)
	for _, t := range r.Tags {
		draw := [2]string{drawnMembers, allMembers}[indicator(t.AllMembers)]
		fmt.Fprintf(&b, "%s %d %s %x %d %s\n", keyTag, t.Bit, t.Name, t.Fingerprint, t.Members, draw)
	}
	b.WriteString("\n")
	return b.String()
}

func ParseReleases(r io.Reader) ([]Release, error) {
	var releases []Release
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		if err := parseReleaseLine(&releases, lines.Text()); err != nil {
			return nil, fmt.Errorf("%w: line %d: %w", ErrReleases, n, err)
		}
	}
	return releases, lines.Err()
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
		r.Lines, err = strconv.Atoi(fields[1])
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
		r.Positions, err = strconv.Atoi(value)
	case keySet:
		err = parseHash(value, &r.Set)
	default:
		err = fmt.Errorf("unknown key %q", key)
	}
	return err
}

func (r *Release) parseTag(fields []string) error {
	t := ReleasedTag{Name: fields[2], AllMembers: fields[5] == allMembers}
	bit, errBit := strconv.Atoi(fields[1])
	members, errMembers := strconv.Atoi(fields[4])
	t.Bit, t.Members = bit, members
	if fields[5] != allMembers && fields[5] != drawnMembers {
		return fmt.Errorf("a tag's draw is %q or %q", allMembers, drawnMembers)
	}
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
