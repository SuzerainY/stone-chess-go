package openings

import (
	"math"
	"slices"
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

const foolsMate = "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3"

func position(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestJudgeNamesWhyAPositionIsTurnedDown(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want Verdict
	}{
		{"the start", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", Accepted},
		{"checkmate", foolsMate, GameOver},
		{"stalemate", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", GameOver},
		{"too few men to win", "8/8/4k3/8/8/3NK3/8/8 w - - 0 1", GameOver},
		{"check", "rnbqk1nr/pppp1ppp/8/4p3/1b1P4/8/PPP1PPPP/RNBQKBNR w KQkq - 1 3", InCheck},
		{"a queen more", "rnb1kbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", Unbalanced},
		{"a queen less", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNB1KBNR w KQkq - 0 1", Unbalanced},
		{"a recapture", "r1bqkbnr/pppp1ppp/2B5/4p3/4P3/5N2/PPPP1PPP/RNBQK2R b KQkq - 0 4", CaptureNext},
	}
	a := newAnalyst(draftHashMB)
	for _, tt := range tests {
		p := position(t, tt.fen)
		if got, score := a.judge(&p, testFinalNodes); got != tt.want {
			t.Errorf("%s: judged %q at %d, want %q", tt.name, got, score, tt.want)
		}
	}
}

func TestJudgeAndSoundMovesLeaveThePositionAlone(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := board.StartPosition()
	before := p.FEN()
	key := p.Key()
	a.soundMoves(&p, testMargin)
	a.judge(&p, testFinalNodes)
	if p.FEN() != before || p.Key() != key {
		t.Fatalf("%q became %q", before, p.FEN())
	}
}

func TestAWiderMarginOnlyAddsSoundMoves(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := board.StartPosition()
	best, near, every := a.soundMoves(&p, 0), a.soundMoves(&p, testMargin), a.soundMoves(&p, math.MaxInt16)
	var legal board.MoveList
	p.GenerateLegal(&legal)
	if len(best) == 0 || len(best) >= len(near) || !slices.Equal(every, legal.Moves()) {
		t.Fatalf("margins 0, %d and unlimited keep %d, %d and %d of %d legal moves",
			testMargin, len(best), len(near), len(every), legal.Len())
	}
	for _, m := range best {
		if !slices.Contains(near, m) {
			t.Errorf("%v is best but not within %d of it", m, testMargin)
		}
	}
}

func TestSoundMovesAreThoseWithinTheMarginOfTheBest(t *testing.T) {
	a := newAnalyst(draftHashMB)
	p := position(t, "rnbqkbnr/ppp1pppp/8/3p4/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2")
	var legal board.MoveList
	p.GenerateLegal(&legal)
	best := math.MinInt
	for _, m := range legal.Moves() {
		best = max(best, a.scoreAfter(&p, m, moveNodes))
	}
	sound := a.soundMoves(&p, testMargin)
	for _, m := range legal.Moves() {
		within := a.scoreAfter(&p, m, moveNodes) >= best-testMargin
		if within != slices.Contains(sound, m) {
			t.Errorf("%v: within the margin %v, kept %v", m, within, !within)
		}
	}
}

func TestAMatedSideHasNoSoundMoves(t *testing.T) {
	p := position(t, foolsMate)
	if sound := newAnalyst(draftHashMB).soundMoves(&p, testMargin); len(sound) != 0 {
		t.Fatalf("a mated side has the sound moves %v", sound)
	}
}

func TestEveryVerdictHasItsOwnName(t *testing.T) {
	names := make([]string, 0, numVerdicts)
	for v := range numVerdicts {
		names = append(names, v.String())
	}
	slices.Sort(names)
	if slices.Contains(names, "") || len(slices.Compact(names)) != int(numVerdicts) {
		t.Fatalf("verdict names %q are not all different", names)
	}
}

func TestEveryJobIsDoneOnce(t *testing.T) {
	const jobs = 100
	done := make([]int, jobs)
	shareOut(3, jobs, draftHashMB, func(_ *analyst, job int) { done[job]++ })
	if slices.Min(done) != 1 || slices.Max(done) != 1 {
		t.Fatalf("jobs were done %v times, want once each", done)
	}
}
