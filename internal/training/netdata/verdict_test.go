package netdata

import (
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
)

const (
	quietScore = 20
	startFEN   = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	deadFEN    = "k7/8/8/P7/8/8/8/4K3 w - - 0 1"
)

func positionOf(t *testing.T, fen string) board.Position {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func verdictAfter(t *testing.T, fen, moves, move string, score int) Verdict {
	t.Helper()
	x := playedAfter(t, fen, moves, move, score)
	return verdictOf(&x)
}

func playedAfter(t *testing.T, fen, moves, move string, score int) played {
	t.Helper()
	p := positionOf(t, fen)
	for text := range strings.FieldsSeq(moves) {
		m, err := notation.ParseUCI(&p, text)
		if err != nil {
			t.Fatal(err)
		}
		p.Make(m)
	}
	m, err := notation.ParseUCI(&p, move)
	if err != nil {
		t.Fatal(err)
	}
	return played{position: &p, move: m, score: score}
}

func TestEachRuleGivesItsVerdict(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		moves string
		move  string
		score int
		want  Verdict
	}{
		{"a quiet move in a quiet position", startFEN, "", "e2e4", quietScore, Passed},
		{"in check", "4k3/8/8/8/8/8/4r3/4K2R w K - 0 1", "", "e1f1", quietScore, InCheck},
		{"a capture", "4k3/8/8/3p4/4P3/8/8/4K2R w K - 0 1", "", "e4d5", quietScore, Noisy},
		{"an en passant capture", "4k3/8/8/3pP3/8/8/8/4K2R w K d6 0 1", "", "e5d6", quietScore, Noisy},
		{"a quiet promotion", "4k3/P7/8/8/8/8/8/4K2R w K - 0 1", "", "a7a8q", quietScore, Noisy},
		{"the last clock below the limit", "4k3/p7/8/8/8/8/P7/4K2R w K - 69 80", "", "a2a3", quietScore, Passed},
		{"a clock at the limit", "4k3/p7/8/8/8/8/P7/4K2R w K - 70 80", "", "a2a3", quietScore, StaleClock},
		{"a position met before in the game", startFEN, "g1f3 g8f6 f3g1 f6g8", "e2e4", quietScore, Repeated},
		{
			"the move before a repetition", startFEN, "g1f3 g8f6 f3g1", "f6g8", quietScore,
			Passed,
		},
		{"the largest score short of mate", startFEN, "", "e2e4", search.MateBound - 1, BeyondScoreLimit},
		{"a winning mate score", startFEN, "", "e2e4", search.MateBound, MateScore},
		{"a losing mate score", startFEN, "", "e2e4", -search.MateBound, MateScore},
		{"the score limit", startFEN, "", "e2e4", ScoreLimit, Passed},
		{"the score limit for the other side", startFEN, "", "e2e4", -ScoreLimit, Passed},
		{"just beyond the score limit", startFEN, "", "e2e4", ScoreLimit + 1, BeyondScoreLimit},
		{"just beyond the other side's limit", startFEN, "", "e2e4", -ScoreLimit - 1, BeyondScoreLimit},
		{"a dead rook-pawn draw", deadFEN, "", "e1d2", quietScore, DeadRookPawn},
		{
			"a rook pawn the defending king cannot reach", "8/8/k7/8/P7/8/8/4K3 w - - 0 1", "", "e1d2", quietScore,
			Passed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := verdictAfter(t, tt.fen, tt.moves, tt.move, tt.score); got != tt.want {
				t.Errorf("verdict = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEveryKnownWinIsBeyondTheScoreLimit(t *testing.T) {
	if eval.MinKnownWin <= ScoreLimit {
		t.Fatalf("a known win can score %d, within the score limit %d", eval.MinKnownWin, ScoreLimit)
	}
}

func TestTheFirstRuleThatRefusesAPositionNamesIt(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		move  string
		score int
		want  Verdict
	}{
		{"in check and capturing", "4k3/8/8/8/8/8/4r3/4K2R w K - 0 1", "e1e2", quietScore, InCheck},
		{"capturing on a stale clock", "4k3/8/8/3p4/4P3/8/8/4K2R w K - 80 90", "e4d5", quietScore, Noisy},
		{
			"a stale clock and a mate score", "4k3/p7/8/8/8/8/P7/4K2R w K - 70 80", "a2a3", search.MateBound,
			StaleClock,
		},
		{"a mate score in a dead draw", deadFEN, "e1d2", search.MateBound, MateScore},
		{"beyond the limit in a dead draw", deadFEN, "e1d2", ScoreLimit + 1, BeyondScoreLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := verdictAfter(t, tt.fen, "", tt.move, tt.score); got != tt.want {
				t.Errorf("verdict = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTheRulesRunInTheOrderOfTheirVerdicts(t *testing.T) {
	for i, r := range rules {
		if r.verdict != InCheck+Verdict(i) {
			t.Errorf("rule %d gives %v, want %v", i, r.verdict, InCheck+Verdict(i))
		}
	}
	if len(rules) != int(Passed-InCheck) {
		t.Errorf("%d rules, want one for each verdict from %v to %v", len(rules), InCheck, Passed-1)
	}
}

func TestEveryVerdictHasItsOwnName(t *testing.T) {
	names := map[string]bool{}
	for v := range NumVerdicts {
		names[v.String()] = true
	}
	if len(names) != int(NumVerdicts) {
		t.Fatalf("%d names for %d verdicts", len(names), NumVerdicts)
	}
}

func TestALabelTheCapCutIsRefusedOnlyWhenEveryOtherRulePasses(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		move  string
		score int
		want  Verdict
	}{
		{"a quiet move in a quiet position", startFEN, "e2e4", quietScore, Cut},
		{"in check", "4k3/8/8/8/8/8/4r3/4K2R w K - 0 1", "e1f1", quietScore, InCheck},
		{"a mate score", startFEN, "e2e4", search.MateBound, MateScore},
		{"a dead rook-pawn draw", deadFEN, "e1d2", quietScore, DeadRookPawn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := playedAfter(t, tt.fen, "", tt.move, tt.score)
			x.cut = true
			if got := verdictOf(&x); got != tt.want {
				t.Errorf("verdict = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOnlyACutLabelGetsTheCutVerdictAndOnlyWhereItWouldPass(t *testing.T) {
	for _, g := range walkGames() {
		p := board.StartPosition()
		prefix := g.Prefix()
		for ply, m := range g.Moves {
			if ply >= prefix {
				x := played{position: &p, move: m, score: g.Labels[ply-prefix].Score}
				uncut := verdictOf(&x)
				x.cut = true
				cut := verdictOf(&x)
				if uncut == Cut || (cut == Cut) != (uncut == Passed) || (cut != Cut && cut != uncut) {
					t.Fatalf("game %d ply %d: %v uncut, %v cut", g.Number, ply, uncut, cut)
				}
			}
			p.Make(m)
		}
	}
}

func TestASearchIsJudgedByEveryRuleWithItsBestMoveAsTheMovePlayed(t *testing.T) {
	quiet := positionOf(t, "4k3/8/8/8/8/8/4P3/R3K3 w - - 0 1")
	rookToA2, err := notation.ParseUCI(&quiet, "a1a2")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		score int
		cut   bool
		want  Verdict
	}{
		{quietScore, false, Passed},
		{-ScoreLimit, false, Passed},
		{ScoreLimit + 1, false, BeyondScoreLimit},
		{-ScoreLimit - 1, false, BeyondScoreLimit},
		{search.MateBound, false, MateScore},
		{-search.MateBound, true, MateScore},
		{ScoreLimit + 1, true, BeyondScoreLimit},
		{quietScore, true, Cut},
	} {
		r := search.Result{Best: rookToA2, Score: c.score, Interrupted: c.cut}
		if got := SearchVerdict(&quiet, &r); got != c.want {
			t.Errorf("score %d, cut %v: got %v, want %v", c.score, c.cut, got, c.want)
		}
	}
	capturing := positionOf(t, "4k3/8/8/8/8/8/r7/R3K3 w - - 0 1")
	r := search.Result{Best: rookToA2, Score: search.MateBound, Interrupted: true}
	if got := SearchVerdict(&capturing, &r); got != Noisy {
		t.Errorf("a best move that captures: got %v, want %v before the score and the cut", got, Noisy)
	}
}

func TestThePositionRulesAreTheRulesThatReadNoScore(t *testing.T) {
	var want []Verdict
	for _, r := range rules {
		if r.verdict != MateScore && r.verdict != BeyondScoreLimit && r.verdict != Cut {
			want = append(want, r.verdict)
		}
	}
	var got []Verdict
	for _, r := range positionRules {
		got = append(got, r.verdict)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the position rules are %v, want %v", got, want)
	}
}

func TestAPositionIsJudgedByTheRulesThatReadOnlyThePosition(t *testing.T) {
	for _, c := range []struct {
		fen, move string
		want      Verdict
	}{
		{"4k3/8/8/8/8/8/4P3/R3K3 w - - 0 1", "a1a2", Passed},
		{"4k3/8/8/8/8/8/4r3/R3K3 w - - 0 1", "e1f1", InCheck},
		{"4k3/8/8/8/8/8/r7/R3K3 w - - 0 1", "a1a2", Noisy},
		{"4k3/8/8/8/8/8/4P3/R3K3 w - - 70 80", "a1a2", StaleClock},
	} {
		p, err := board.ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		m, err := notation.ParseUCI(&p, c.move)
		if err != nil {
			t.Fatal(err)
		}
		if got := PositionVerdict(&p, m); got != c.want {
			t.Errorf("%s %s: got %v, want %v", c.fen, c.move, got, c.want)
		}
	}
}
