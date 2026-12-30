package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	italian    = "r1bqk2r/pppp1ppp/2n2n2/2b1p3/2B1P3/2NP1N2/PPP2PPP/R1BQK2R w KQkq - 0 5"
	listedTags = 41
)

func runWith(t *testing.T, args []string, input string) (string, error) {
	t.Helper()
	var out, errOut strings.Builder
	err := run(args, strings.NewReader(input), &out, &errOut)
	return out.String(), err
}

func TestTheProgramAnswersEachLineAndNamesTheList(t *testing.T) {
	out, err := runWith(t, nil, italian+"\n")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	if !strings.HasPrefix(lines[0], "position types ") || lines[1] != italian || lines[2] != "  phase-middlegame" {
		t.Errorf("got\n%s", out)
	}
}

func TestTheProgramAnswersEveryLineThenFailsForTheUnreadableOnes(t *testing.T) {
	out, err := runWith(t, []string{"-json"}, "not a fen\n"+italian+"\n")
	if !errors.Is(err, errUnreadable) {
		t.Errorf("err %v, want %v", err, errUnreadable)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"error"`) || !strings.Contains(lines[1], `"types"`) {
		t.Errorf("got\n%s", out)
	}
}

func TestTheListIsJSONWithEveryType(t *testing.T) {
	out, err := runWith(t, []string{"-list"}, "")
	if err != nil {
		t.Fatal(err)
	}
	var list struct {
		List  string            `json:"list"`
		Types []json.RawMessage `json:"types"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list.Types) != listedTags || list.List == "" {
		t.Errorf("%d types, list %q, %v", len(list.Types), list.List, err)
	}
}

func TestTheAnswersAreATableOfTheCorpusUnderTheList(t *testing.T) {
	out, err := runWith(t, []string{"-answers"}, "")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	if !strings.HasPrefix(lines[0], "# position types ") || !strings.Contains(out, "\nfen\ttypes\n") ||
		!strings.Contains(out, "CC0") {
		t.Errorf("got\n%s", strings.Join(lines[:5], "\n"))
	}
}

func TestTheProgramRefusesArgumentsItDoesNotTake(t *testing.T) {
	refused := [][]string{
		{"-list", "-proof"}, {"-list", "-json"}, {"-answers", "-list"}, {"-answers", "-proof"}, {"extra"}, {"-unknown"},
	}
	for _, args := range refused {
		if _, err := runWith(t, args, ""); !errors.Is(err, errUsage) {
			t.Errorf("%v: %v, want %v", args, err, errUsage)
		}
	}
}
