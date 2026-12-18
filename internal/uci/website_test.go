package uci

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/search"
)

const (
	defaultOverhead = 100 * ms
	siteOverhead    = 250 * ms
	siteMoveTime    = 3 * time.Second
	siteWhiteClock  = 3 * time.Minute
	siteIncrement   = 2 * time.Second
	siteClock       = "wtime 180000 btime 175000"
	afterE4FEN      = "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"
)

var depthAndNodes = regexp.MustCompile(`^info depth (\d+) .* nodes (\d+) `)

var (
	siteMoveTimeControl  = search.TimeControl{Mode: search.MoveTime, MoveTime: siteMoveTime}
	siteIncrementControl = search.TimeControl{Mode: search.Increment, Left: siteWhiteClock, Increment: siteIncrement}
)

func nodesAndTime(nodes uint64, tc search.TimeControl) search.Limits {
	return search.Limits{Depth: search.MaxPly, Nodes: nodes, Time: tc}
}

func TestTheWebsitesOptionsAreAcceptedAndSet(t *testing.T) {
	tests := []struct {
		command  string
		hashMB   int
		overhead time.Duration
	}{
		{"setoption name Hash value 64", 64, defaultOverhead},
		{"setoption name Hash value 16", 16, defaultOverhead},
		{"setoption name Move Overhead value 250", search.DefaultHashMB, siteOverhead},
	}
	for _, tt := range tests {
		e := newEngine()
		e.handle(tt.command)
		if e.out.Len() != 0 || e.hashMB != tt.hashMB || e.overhead != tt.overhead {
			t.Errorf("%s: output %q, hash %d MB, overhead %v; want no output, %d MB, %v",
				tt.command, e.out.String(), e.hashMB, e.overhead, tt.hashMB, tt.overhead)
		}
	}
}

func TestTheWebsitesGoFormsGiveTheLimitsItExpects(t *testing.T) {
	tests := []struct {
		args string
		want search.Limits
	}{
		{"nodes 400", untimed(search.MaxPly, 400)},
		{"nodes 10000", untimed(search.MaxPly, 10000)},
		{"nodes 50000", untimed(search.MaxPly, 50000)},
		{"depth 1", untimed(1, noNodes)},
		{"depth 2", untimed(2, noNodes)},
		{"depth 3", untimed(3, noNodes)},
		{"depth 8 nodes 50000", untimed(8, 50000)},
		{"movetime 3000", nodesAndTime(noNodes, siteMoveTimeControl)},
		{"movetime 3000 nodes 2000", nodesAndTime(2000, siteMoveTimeControl)},
		{siteClock + " winc 2000 binc 2000", nodesAndTime(noNodes, siteIncrementControl)},
		{siteClock + " winc 0 binc 0", suddenDeath(siteWhiteClock)},
		{siteClock + " winc 2000 binc 2000 nodes 400", nodesAndTime(400, siteIncrementControl)},
	}
	for _, tt := range tests {
		got, err := parseGo(strings.Fields(tt.args), chess.White)
		if err != nil || got.limits != tt.want || got.infinite {
			t.Errorf("go %s = %+v, %v, want %+v", tt.args, got, err, tt.want)
		}
	}
}

func TestTheWebsitesBoundedSearchesEndWithinTheirBounds(t *testing.T) {
	tests := []struct {
		command string
		depth   int
		nodes   uint64
	}{
		{"go nodes 400", search.MaxPly, 400},
		{"go depth 8 nodes 50000", 8, 50000},
		{"go depth 2", 2, noNodes},
	}
	for _, tt := range tests {
		e := newEngine()
		e.handle("position startpos moves e2e4")
		e.handle(tt.command)
		lines := e.await()
		move := bestmoveOf(t, lines)
		depth, nodes := lastDepthAndNodes(t, lines)
		if !slices.Contains(legalTexts(t, afterE4FEN), move) || depth > tt.depth || nodes > tt.nodes {
			t.Errorf("%s: bestmove %s after depth %d and %d nodes, want a legal move within depth %d and %d nodes",
				tt.command, move, depth, nodes, tt.depth, tt.nodes)
		}
	}
	if got := searchWithClock(t, 10*time.Second, "go movetime 3000"); len(got) != 2 {
		t.Errorf("go movetime 3000 with 10 s gone after depth 1: output %q, want one depth and a bestmove", got)
	}
}

func lastDepthAndNodes(t *testing.T, lines []string) (int, uint64) {
	t.Helper()
	match := depthAndNodes.FindStringSubmatch(lines[len(lines)-2])
	if match == nil {
		t.Fatalf("output %q ends without an info line before its bestmove", lines)
	}
	depth, err := strconv.Atoi(match[1])
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := strconv.ParseUint(match[2], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return depth, nodes
}
