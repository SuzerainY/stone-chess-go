package netdata

import (
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
)

func TestTheCountsTextNamesEveryCountOnItsOwnLine(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix((&Counts{}).Text(), "\n"), "\n")
	names := map[string]bool{}
	for _, line := range lines {
		names[line[:strings.LastIndexByte(line, ' ')]] = true
	}
	want := 2*int(selfplay.NumEndings) + int(NumVerdicts) + 3 + eval.MaxPhase + 1 + int(NumImbalances)
	if len(lines) != want || len(names) != want {
		t.Fatalf("%d lines with %d names, want %d", len(lines), len(names), want)
	}
}

func TestTheCountsTextGivesEachCountItsValue(t *testing.T) {
	c := Counts{InTraining: 3, Duplicates: 5, Repetition: 11}
	c.Games[selfplay.FiftyMoves] = 13
	c.Verdicts[DeadRookPawn] = 17
	c.Verdicts[Cut] = 7
	c.Kept[selfplay.Stalemate] = 19
	c.Phases[eval.MaxPhase] = 23
	text := c.Text()
	for _, line := range []string{
		"games fifty-moves 13\n", "dead-rook-pawn 17\n", "in-training 3\n", "duplicates 5\n",
		"kept stalemate 19\n", "cut 7\n", "repetition 11\n", "phase 24 23\n",
	} {
		if !strings.Contains(text, line) {
			t.Errorf("text has no line %q", line)
		}
	}
}
