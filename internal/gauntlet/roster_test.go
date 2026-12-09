package gauntlet

import (
	"crypto/sha256"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

const (
	sumA = "5607eb6f5487abb752e252859750c2b7934c2dc47f727968a1ffa2c48e056985"
	sumB = "16d911307619168d75a74d28297a35ef4660610be05689121ac2aec2561d6a00"
)

func absolute(t testing.TB, slashPath string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.FromSlash(slashPath))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func rosterText(rows ...string) string {
	return header + "\n" + strings.Join(rows, "\n") + "\n"
}

func row(fields ...string) string {
	return strings.Join(fields, "\t")
}

func digest(t *testing.T, text string) [sha256.Size]byte {
	t.Helper()
	sum, err := parseSHA256(text)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func TestParseRosterReadsStoneAndTheAnchorsInOrder(t *testing.T) {
	rustic := absolute(t, "/gauntlet/rustic-alpha-2.exe")
	halogen := absolute(t, "/gauntlet/Halogen3.0_x64.exe")
	text := rosterText(
		row("Stone", "", "", "", "", "Move Overhead=100"),
		row("Rustic Alpha 2", "1720", "20", sumA, rustic, "Hash=128"),
		row("Halogen3.0", "1991", "19", strings.ToUpper(sumB), halogen, "Hash=128", "Clear Hash=true"),
	)
	got, err := ParseRoster(strings.NewReader(strings.ReplaceAll(text, "\n", "\r\n")))
	if err != nil {
		t.Fatalf("ParseRoster: %v", err)
	}
	want := Roster{
		Stone: Stone{Name: "Stone", Options: []Option{{"Move Overhead", "100"}}},
		Anchors: []Anchor{
			{"Rustic Alpha 2", 1720, 20, digest(t, sumA), rustic, []Option{{"Hash", "128"}}},
			{"Halogen3.0", 1991, 19, digest(t, sumB), halogen, []Option{{"Hash", "128"}, {"Clear Hash", "true"}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseRoster =\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseRosterAcceptsStoneWithoutOptions(t *testing.T) {
	text := rosterText(row("Stone", "", "", "", ""), row("Halogen 6", "2410", "17", sumA, absolute(t, "/h6.exe")))
	got, err := ParseRoster(strings.NewReader(text))
	if err != nil || len(got.Stone.Options) != 0 || len(got.Anchors) != 1 {
		t.Errorf("ParseRoster = %+v, %v; want Stone without options and one anchor", got, err)
	}
}

type badRoster struct {
	name string
	text string
	want error
}

func badRosters(t *testing.T) []badRoster {
	t.Helper()
	stone := row("Stone", "", "", "", "")
	path := absolute(t, "/gauntlet/engine.exe")
	noHex := strings.Repeat("g", len(sumA))
	anchor := func(fields ...string) string {
		base := []string{"Anchor", "1720", "20", sumA, path}
		copy(base, fields)
		return row(base...)
	}
	return []badRoster{
		{"an empty file", "", errHeader},
		{"another header", "name\tccrl\terror\tpath\n" + stone + "\n", errHeader},
		{"no anchor", rosterText(stone), errNoAnchor},
		{"a short row", rosterText(stone, row("Anchor", "1720", "20", sumA)), errFieldCount},
		{"a blank row", rosterText(stone, "", anchor()), errFieldCount},
		{"a Stone row with a rating", rosterText(row("Stone", "1800", "", "", ""), anchor()), errStoneRow},
		{"a Stone row with a path", rosterText(row("Stone", "", "", "", path), anchor()), errStoneRow},
		{"an empty name", rosterText(stone, anchor("")), errName},
		{"a padded name", rosterText(stone, anchor("Anchor ")), errName},
		{"a word for a rating", rosterText(stone, anchor("Anchor", "high")), errRating},
		{"a zero rating", rosterText(stone, anchor("Anchor", "0")), errRating},
		{"a negative error", rosterText(stone, anchor("Anchor", "1720", "-20")), errMargin},
		{"a short SHA-256", rosterText(stone, anchor("Anchor", "1720", "20", sumA[1:])), errSHA256},
		{"a long SHA-256", rosterText(stone, anchor("Anchor", "1720", "20", sumA+"0")), errSHA256},
		{"a SHA-256 with no hex", rosterText(stone, anchor("Anchor", "1720", "20", noHex)), errSHA256},
		{"a relative path", rosterText(stone, anchor("Anchor", "1720", "20", sumA, "engine.exe")), errPath},
		{
			"a path with a space",
			rosterText(stone, anchor("Anchor", "1720", "20", sumA, absolute(t, "/Leorik 2.1/leorik.exe"))),
			errPath,
		},
		{"an option without a value", rosterText(stone, anchor()+"\tHash="), errOption},
		{"an option without a name", rosterText(stone, anchor()+"\t=128"), errOption},
		{"an option without =", rosterText(stone, anchor()+"\tHash"), errOption},
		{"an option set twice", rosterText(stone, anchor()+"\tHash=1\thash=2"), errSameOption},
		{"a bad Stone option", rosterText(row("Stone", "", "", "", "", "Hash"), anchor()), errOption},
		{"two anchors with one name", rosterText(stone, anchor(), anchor("anchor")), errSameName},
		{"an anchor named Stone", rosterText(stone, anchor("STONE")), errSameName},
		{"a name without letters or digits", rosterText(stone, anchor("+++")), errSlug},
		{"two names with one slug", rosterText(stone, anchor("Halogen 3.0"), anchor("Halogen-3_0")), errSameSlug},
	}
}

func TestParseRosterRefusesABadList(t *testing.T) {
	for _, c := range badRosters(t) {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseRoster(strings.NewReader(c.text))
			if !errors.Is(err, c.want) || !errors.Is(err, errRoster) {
				t.Errorf("ParseRoster = %v, want %v", err, c.want)
			}
		})
	}
}

func TestParseRosterNamesTheLineOfABadRow(t *testing.T) {
	text := rosterText(row("Stone", "", "", "", ""), row("A", "1", "1", sumA, absolute(t, "/a.exe")), row("B", "x"))
	if _, err := ParseRoster(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), "line 4:") {
		t.Errorf("ParseRoster = %v, want an error naming line 4", err)
	}
}

func TestParseRosterReportsEveryBadFieldOfAnAnchor(t *testing.T) {
	text := rosterText(row("Stone", "", "", "", ""), row("A", "x", "y", "z", "rel"))
	_, err := ParseRoster(strings.NewReader(text))
	for _, want := range []error{errRating, errMargin, errSHA256, errPath} {
		if !errors.Is(err, want) {
			t.Errorf("ParseRoster = %v, want it to include %v", err, want)
		}
	}
}

func TestParseRosterPassesOnAReadError(t *testing.T) {
	r := iotest.TimeoutReader(strings.NewReader(rosterText(row("Stone", "", "", "", ""))))
	if _, err := ParseRoster(r); !errors.Is(err, errRoster) {
		t.Errorf("ParseRoster = %v, want a refusal", err)
	}
}

func TestSlugKeepsLettersAndDigitsAndJoinsTheRestWithOneHyphen(t *testing.T) {
	cases := map[string]string{
		"Rustic Alpha 3.0.0": "rustic-alpha-3-0-0",
		"Halogen3.0":         "halogen3-0",
		"Halogen 6":          "halogen-6",
		"MinimalChess 0.5":   "minimalchess-0-5",
		"  Leorik--2.1!":     "leorik-2-1",
		"Élan":               "lan",
		"+++":                "",
	}
	for name, want := range cases {
		if got := Slug(name); got != want {
			t.Errorf("Slug of %q = %q, want %q", name, got, want)
		}
	}
}

func FuzzParseRoster(f *testing.F) {
	path := absolute(f, "/gauntlet/engine.exe")
	f.Add(rosterText(row("Stone", "", "", "", ""), row("A b", "1720", "20", sumA, path, "Hash=128")))
	stone := row("Stone", "", "", "", "", "x=y")
	f.Add(rosterText(stone, row("A", "1", "1", sumB, path), row("a", "2", "2", sumA, path)))
	f.Add(header + "\r\n" + row("S", "", "", "", "") + "\r\n" + row("--", "1", "1", sumA, path) + "\r\n")
	f.Fuzz(func(t *testing.T, text string) {
		r, err := ParseRoster(strings.NewReader(text))
		if err != nil {
			return
		}
		if len(r.Anchors) == 0 {
			t.Fatal("a parsed roster has no anchor")
		}
		slugs := map[string]bool{}
		for _, a := range r.Anchors {
			if a.Rating <= 0 || a.Margin <= 0 || checkPath(a.Path) != nil || Slug(a.Name) == "" || slugs[Slug(a.Name)] {
				t.Fatalf("parsed an invalid anchor %+v", a)
			}
			slugs[Slug(a.Name)] = true
		}
	})
}
