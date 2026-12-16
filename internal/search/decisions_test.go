package search

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	rewriteRecordsVariable = "STONE_REWRITE_SEARCH_RECORDS"
	searchTracePath        = "testdata/search-trace.txt"
	timedDecisionsPath     = "testdata/timed-decisions.txt"
	tracedDepth            = 9
)

var recordedPositions = []struct{ name, fen string }{
	{"start position", suiteFENs[0]},
	{"kiwipete", suiteFENs[1]},
	{"opposite castling", "3q1rk1/pp1bppb1/3p1np1/7p/2rNP1PP/2N1BP2/PPPQ4/1K1R3R b - - 0 15"},
	{"queenless middlegame", "r1b1kb1r/ppp2pp1/2p5/4Pn1p/8/2N2N1P/PPP2PP1/R1B2RK1 w - - 0 11"},
	{"rook ending", "8/1p3pk1/p5p1/8/P1r5/5P2/5KPP/1R6 w - - 0 30"},
	{"pawn ending", "8/1p4p1/1k3p1p/8/PP1K3P/6P1/8/8 w - - 0 38"},
	{"attack on the king", "r4rk1/1pp3p1/1p1q3p/1P1pN3/3PnPb1/P2QB3/2P1P3/2KR1B1R w - - 2 21"},
	{"tactics with heavy pieces", "1r1r2k1/5pb1/p2p1p1R/1p1PnP2/1qp1N3/8/PPB2PPP/R1Q4K b - - 0 26"},
	{"passed pawn", "6k1/pp4pp/4P3/2pK4/5P2/Pn6/7P/2B5 w - - 1 38"},
	{"rook ending near the fifty-move limit", "8/8/8/4kp2/5p1r/5K1p/8/7R b - - 93 116"},
	{"one legal move", "7k/8/8/8/8/6N1/5PPP/r5K1 w - - 0 1"},
	{"mate in two", "3k4/8/4K3/8/8/8/8/7R w - - 0 1"},
}

var recordedLimits = []struct {
	name    string
	perNode time.Duration
	limits  Limits
}{
	{"depth 5", nodeTime, Limits{Depth: 5, Nodes: NoNodeLimit}},
	{"nodes 30000", nodeTime, Limits{Depth: MaxPly, Nodes: 30_000}},
	{"movetime 150 ms", 2 * time.Microsecond, startingNow(TimeControl{
		Mode: MoveTime, MoveTime: 150 * time.Millisecond, Overhead: overhead,
	})},
	{"8+0.08", 2 * time.Microsecond, startingNow(clock(8*time.Second, 80*time.Millisecond, 0))},
	{"8+0.08 with 1 s left", nodeTime, startingNow(clock(time.Second, 80*time.Millisecond, 0))},
	{"40+0.4", 90 * time.Microsecond, startingNow(clock(40*time.Second, 400*time.Millisecond, 0))},
	{"3+2 on Lichess", 100 * time.Microsecond, startingNow(lichessClock(3*time.Minute, 2*time.Second))},
	{"10+0 with 5 s left", 2 * time.Microsecond, startingNow(clock(5*time.Second, 0, 0))},
	{"3+0 on Lichess with 10 s left", 2 * time.Microsecond, startingNow(lichessClock(10*time.Second, 0))},
	{"40 moves in 15 minutes", time.Millisecond, startingNow(clock(15*time.Minute, 0, 40))},
}

func startingNow(tc TimeControl) Limits {
	tc.Start = clockBase
	return Limits{Depth: MaxPly, Nodes: runawayNodes, Time: tc}
}

func whereItEnded(s *Searcher, r Result) string {
	if s.aborted {
		return fmt.Sprintf("inside depth %d", r.Depth+1)
	}
	return fmt.Sprintf("after depth %d", r.Depth)
}

func differingLines(got, want string) []string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	if len(gotLines) != len(wantLines) {
		return []string{fmt.Sprintf("%d lines, want %d", len(gotLines), len(wantLines))}
	}
	var differing []string
	for i, line := range gotLines {
		if line != wantLines[i] {
			differing = append(differing, fmt.Sprintf("line %d: %q, want %q", i+1, line, wantLines[i]))
		}
	}
	return differing
}

func checkRecord(t *testing.T, path, got string) {
	t.Helper()
	if os.Getenv(rewriteRecordsVariable) == "1" {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if differing := differingLines(got, string(want)); len(differing) > 0 {
		t.Fatalf("%s differs; if the change is intended, rewrite it with %s=1:\n%s",
			path, rewriteRecordsVariable, strings.Join(differing, "\n"))
	}
}

func TestEveryDepthReachesItsRecordedMoveScoreAndNodes(t *testing.T) {
	var trace strings.Builder
	for _, position := range recordedPositions {
		s := NewSearcher(func(info Info) {
			fmt.Fprintf(&trace, "%s, depth %d: %v scoring %d after %d nodes\n",
				position.name, info.Depth, info.PV[0], info.Score, info.Nodes)
		}, time.Now, testHashMB)
		p := positionAfter(t, position.fen, "")
		s.Search(&p, &Limits{Depth: tracedDepth, Nodes: NoNodeLimit})
	}
	checkRecord(t, searchTracePath, trace.String())
}

func TestEveryLimitEndsTheSearchWhereRecorded(t *testing.T) {
	var decisions strings.Builder
	for _, position := range recordedPositions {
		for i := range recordedLimits {
			limit := &recordedLimits[i]
			s := searcherOnClock(limit.perNode)
			p := positionAfter(t, position.fen, "")
			got := s.Search(&p, &limit.limits)
			fmt.Fprintf(&decisions, "%s, %s: %v scoring %d, ended %s at %d nodes\n",
				position.name, limit.name, got.Best, got.Score, whereItEnded(s, got), got.Nodes)
		}
	}
	checkRecord(t, timedDecisionsPath, decisions.String())
}

func TestARecordNamesEveryLineThatDiffers(t *testing.T) {
	tests := []struct {
		name, got string
		want      []string
	}{
		{"equal", "a\nb\nc", nil},
		{"two lines differ", "x\nb\ny", []string{`line 1: "x", want "a"`, `line 3: "y", want "c"`}},
		{"a line is missing", "a\nb", []string{"2 lines, want 3"}},
	}
	for _, tt := range tests {
		if got := differingLines(tt.got, "a\nb\nc"); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
