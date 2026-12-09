package gauntlet

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	header         = "name\tccrl\terror\tsha256\tpath\toptions"
	firstDataLine  = 2
	fieldSeparator = "\t"
	optionAssign   = "="
)

const (
	nameField = iota
	ratingField
	marginField
	shaField
	pathField
	firstOptionField
)

var (
	errRoster       = errors.New("bad engine list")
	errHeader       = errors.New("want the header line " + strconv.Quote(header))
	errNoAnchor     = errors.New("want a Stone row and at least one anchor row")
	errFieldCount   = errors.New("want at least name, ccrl, error, sha256 and path, separated by tabs")
	errStoneRow     = errors.New("the first row is Stone: its ccrl, error, sha256 and path must be empty")
	errName         = errors.New("want a name without leading or trailing spaces")
	errRating       = errors.New("want the CCRL rating as a positive integer")
	errMargin       = errors.New("want the CCRL error as a positive integer")
	errSHA256       = errors.New("want the SHA-256 as 64 hex digits")
	errPath         = errors.New("want an absolute path without spaces")
	errOption       = errors.New("want an option as Name=value, both non-empty")
	errSameOption   = errors.New("option set twice")
	errSameName     = errors.New("name used twice")
	errSlug         = errors.New("name has no letter or digit")
	errSameSlug     = errors.New("name gives the same file name as another anchor")
	errRosterReader = errors.New("read")
)

type Option struct {
	Name  string
	Value string
}

type Stone struct {
	Name    string
	Options []Option
}

type Anchor struct {
	Name    string
	Rating  int
	Margin  int
	SHA256  [sha256.Size]byte
	Path    string
	Options []Option
}

type Roster struct {
	Stone   Stone
	Anchors []Anchor
}

func ParseRoster(r io.Reader) (Roster, error) {
	rows, err := readRows(r)
	if err != nil {
		return Roster{}, fmt.Errorf("%w: %w", errRoster, err)
	}
	roster, err := parseRows(rows)
	if err != nil {
		return Roster{}, fmt.Errorf("%w: %w", errRoster, err)
	}
	return roster, nil
}

func readRows(r io.Reader) ([][]string, error) {
	s := bufio.NewScanner(r)
	if !s.Scan() || strings.TrimSuffix(s.Text(), "\r") != header {
		return nil, errors.Join(errHeader, s.Err())
	}
	var rows [][]string
	for s.Scan() {
		rows = append(rows, strings.Split(strings.TrimSuffix(s.Text(), "\r"), fieldSeparator))
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", errRosterReader, err)
	}
	if len(rows) < 2 {
		return nil, errNoAnchor
	}
	return rows, nil
}

func parseRows(rows [][]string) (Roster, error) {
	stone, err := parseStone(rows[0])
	if err != nil {
		return Roster{}, atLine(0, err)
	}
	roster := Roster{Stone: stone, Anchors: make([]Anchor, 0, len(rows)-1)}
	for i, row := range rows[1:] {
		anchor, err := parseAnchor(row)
		if err != nil {
			return Roster{}, atLine(i+1, err)
		}
		roster.Anchors = append(roster.Anchors, anchor)
	}
	if err := checkDistinct(roster); err != nil {
		return Roster{}, err
	}
	return roster, nil
}

func atLine(row int, err error) error {
	return fmt.Errorf("line %d: %w", row+firstDataLine, err)
}

func parseStone(row []string) (Stone, error) {
	if len(row) < firstOptionField {
		return Stone{}, errFieldCount
	}
	if strings.Join(row[ratingField:firstOptionField], "") != "" {
		return Stone{}, errStoneRow
	}
	name, err := parseName(row[nameField])
	if err != nil {
		return Stone{}, err
	}
	options, err := parseOptions(row[firstOptionField:])
	if err != nil {
		return Stone{}, err
	}
	return Stone{Name: name, Options: options}, nil
}

func parseAnchor(row []string) (Anchor, error) {
	if len(row) < firstOptionField {
		return Anchor{}, errFieldCount
	}
	name, nameErr := parseName(row[nameField])
	rating, ratingErr := parsePositive(row[ratingField], errRating)
	margin, marginErr := parsePositive(row[marginField], errMargin)
	sum, sumErr := parseSHA256(row[shaField])
	pathErr := checkPath(row[pathField])
	options, optionsErr := parseOptions(row[firstOptionField:])
	if err := errors.Join(nameErr, ratingErr, marginErr, sumErr, pathErr, optionsErr); err != nil {
		return Anchor{}, err
	}
	return Anchor{Name: name, Rating: rating, Margin: margin, SHA256: sum, Path: row[pathField], Options: options}, nil
}

func parseName(name string) (string, error) {
	if name == "" || strings.TrimSpace(name) != name {
		return "", fmt.Errorf("%q: %w", name, errName)
	}
	return name, nil
}

func parsePositive(text string, bad error) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%q: %w", text, bad)
	}
	return n, nil
}

func parseSHA256(text string) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	if hex.DecodedLen(len(text)) != sha256.Size {
		return sum, fmt.Errorf("%q: %w", text, errSHA256)
	}
	if _, err := hex.Decode(sum[:], []byte(text)); err != nil {
		return sum, fmt.Errorf("%q: %w", text, errSHA256)
	}
	return sum, nil
}

func checkPath(path string) error {
	if !filepath.IsAbs(path) || strings.ContainsRune(path, ' ') {
		return fmt.Errorf("%q: %w", path, errPath)
	}
	return nil
}

func parseOptions(fields []string) ([]Option, error) {
	options := make([]Option, 0, len(fields))
	seen := map[string]bool{}
	for _, field := range fields {
		name, value, _ := strings.Cut(field, optionAssign)
		if name == "" || value == "" {
			return nil, fmt.Errorf("%q: %w", field, errOption)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("%q: %w", name, errSameOption)
		}
		seen[key] = true
		options = append(options, Option{Name: name, Value: value})
	}
	return options, nil
}

func checkDistinct(r Roster) error {
	names := map[string]bool{strings.ToLower(r.Stone.Name): true}
	slugs := map[string]bool{}
	for i, a := range r.Anchors {
		slug := Slug(a.Name)
		switch {
		case names[strings.ToLower(a.Name)]:
			return atLine(i+1, fmt.Errorf("%q: %w", a.Name, errSameName))
		case slug == "":
			return atLine(i+1, fmt.Errorf("%q: %w", a.Name, errSlug))
		case slugs[slug]:
			return atLine(i+1, fmt.Errorf("%q: %w", a.Name, errSameSlug))
		}
		names[strings.ToLower(a.Name)] = true
		slugs[slug] = true
	}
	return nil
}

func Slug(name string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(name) {
		if !isSlugRune(r) {
			gap = true
			continue
		}
		if gap && b.Len() > 0 {
			b.WriteByte('-')
		}
		gap = false
		b.WriteRune(r)
	}
	return b.String()
}

func isSlugRune(r rune) bool {
	return ('a' <= r && r <= 'z') || ('0' <= r && r <= '9')
}
