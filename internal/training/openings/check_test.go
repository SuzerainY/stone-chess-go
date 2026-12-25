package openings

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/notation"
)

func linesStarting(openings ...string) []Line {
	lines := make([]Line, len(openings))
	for i, opening := range openings {
		if !strings.Contains(opening, " ") {
			opening += " e7e5"
		}
		lines[i] = Line{UCI: opening}
	}
	return lines
}

func moveLists(whole []chess.Move, plies []int) [][]chess.Move {
	lists := make([][]chess.Move, len(plies))
	for i, n := range plies {
		lists[i] = whole[:n]
	}
	return lists
}

func TestAMadeBookHasNoFaultsInItsLines(t *testing.T) {
	text, err := Check(Format(makeLines(t, testRecipe, testLines, testWorkers)), testFinalNodes, testWorkers)
	for _, fault := range []error{errOtherPGN, errOtherEPD, errRejected, errLength} {
		if errors.Is(err, fault) {
			t.Errorf("a made book has the fault %v", fault)
		}
	}
	if !strings.HasPrefix(text, fmt.Sprintf("lines: %d\n", testLines)) {
		t.Errorf("the statistics start %q, want %d lines", text, testLines)
	}
	if want := fmt.Sprintf("after %d nodes\n", testFinalNodes); !strings.Contains(text, want) {
		t.Errorf("the statistics do not say the final positions were searched %q", want)
	}
}

func TestCheckFindsAChangedPGNOrEPD(t *testing.T) {
	lines := []Line{lineOf(t, ruyLopez)}
	tests := []struct {
		name   string
		change func(*Files)
		want   error
	}{
		{"PGN", func(f *Files) { f.PGN = strings.Replace(f.PGN, "Nf3", "Nh3", 1) }, errOtherPGN},
		{"EPD", func(f *Files) { f.EPD = strings.Replace(f.EPD, " w ", " b ", 1) }, errOtherEPD},
	}
	if err := textFaults(Format(lines), lines); err != nil {
		t.Fatalf("an unchanged book has the fault %v", err)
	}
	for _, tt := range tests {
		f := Format(lines)
		tt.change(&f)
		if err := textFaults(f, lines); !errors.Is(err, tt.want) {
			t.Errorf("%s: faults %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestCheckReturnsTheReadingError(t *testing.T) {
	if _, err := Check(Files{UCI: "e2e5\n"}, testFinalNodes, 1); !errors.Is(err, notation.ErrNoSuchMove) {
		t.Fatalf("Check = %v, want %v", err, notation.ErrNoSuchMove)
	}
}

func TestLineFaultsAreLengthRepetitionAndVerdict(t *testing.T) {
	line := lineOf(t, ruyLopez)
	whole, err := parseLine(ruyLopez)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		plies    []int
		verdicts []Verdict
		want     error
	}{
		{"a sound line", []int{10}, []Verdict{Accepted}, nil},
		{"one position twice", []int{10, 10}, []Verdict{Accepted, Accepted}, errRejected},
		{"an unbalanced line", []int{10}, []Verdict{Unbalanced}, errRejected},
		{"a line of two plies", []int{2}, []Verdict{Accepted}, errLength},
	}
	for _, tt := range tests {
		moves, lines := moveLists(whole, tt.plies), slices.Repeat([]Line{line}, len(tt.plies))
		if err := lineFaults(moves, lines, tt.verdicts); !errors.Is(err, tt.want) {
			t.Errorf("%s: faults %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestSpreadNeedsMostlyMainFirstMovesNoCommonOneAndMostlyMainReplies(t *testing.T) {
	tests := []struct {
		name   string
		firsts []string
		want   error
	}{
		{"a quarter each", []string{"e2e4", "d2d4", "c2c4", "g1f3"}, nil},
		{"three main of five", []string{"e2e4", "d2d4", "c2c4", "b2b3", "g2g3"}, nil},
		{"two main of four", []string{"e2e4", "d2d4", "b2b3", "g2g3"}, errFewMainFirst},
		{"two of five the same", []string{"e2e4", "d2d4", "c2c4", "g1f3", "e2e4"}, errCommonFirst},
		{"one main reply of two", []string{"e2e4 e7e5", "d2d4 g7g6", "c2c4 c7c5", "g1f3 b7b6"}, nil},
		{"one main reply of three", []string{"e2e4 e7e5", "d2d4 g7g6", "c2c4 b7b6"}, errFewMainReply},
	}
	for _, tt := range tests {
		if err := spreadFaults(linesStarting(tt.firsts...)); !errors.Is(err, tt.want) {
			t.Errorf("%s: spreadFaults = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestCountsComeCommonestFirstThenByName(t *testing.T) {
	got := countPlies(linesStarting("g1f3", "e2e4", "d2d4", "e2e4"), 1)
	if want := []count{{"e2e4", 2}, {"d2d4", 1}, {"g1f3", 1}}; !slices.Equal(got, want) {
		t.Fatalf("counted %v, want %v", got, want)
	}
}

func TestStatisticsGiveLengthsFirstMovesRepliesAndScores(t *testing.T) {
	moves, err := ParseBook(ruyLopez + "\n" + sicilian + "\n")
	if err != nil {
		t.Fatal(err)
	}
	text := statistics(moves, []Line{newLine(moves[0]), newLine(moves[1])}, []int{30, -20}, testFinalNodes)
	for _, want := range []string{
		"lines: 2\n", "10 plies\t1\t50.0%\n", "e2e4\t2\t100.0%\n", "e2e4 c7c5\t1\t50.0%\n",
		"first moves with their replies: 2\n", "  0% of lines at most\t-20\n", "100% of lines at most\t+30\n",
		"lines starting with one of [\"e2e4\" \"d2d4\" \"c2c4\" \"g1f3\"]\t2\t100.0%\n",
		"lines going on with one of [\"e7e5\" \"c7c5\" \"e7e6\" \"c7c6\" \"d7d5\" \"g8f6\"]\t2\t100.0%\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the statistics lack %q:\n%s", want, text)
		}
	}
}
