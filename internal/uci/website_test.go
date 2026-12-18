package uci

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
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
	mateInThreeFEN  = "5rk1/5Npp/8/8/2Q5/8/6PP/6K1 w - - 0 1"
	afterE4         = "position startpos moves e2e4"
	analysedDepth   = 9
	otherDepth      = 6
)

var depthAndNodes = regexp.MustCompile(`^info depth (\d+) .* nodes (\d+) `)

var analysisInfo = regexp.MustCompile(`^info depth (\d+) score ((?:cp|mate) -?\d+) nodes \d+ nps \d+ time \d+ pv (.+)$`)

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

type depthLine struct {
	depth int
	score string
	pv    []string
}

type analysis struct {
	depths   []depthLine
	bestmove string
}

func TestTheWebsitesAnalysisStreamsEachDepthOnceUntilStopThenPlaysTheLastPV(t *testing.T) {
	e := newEngine()
	got := analyse(t, e, afterE4, analysedDepth)
	if strings.Count(got, "bestmove ") != 1 {
		t.Fatalf("output %q, want one bestmove, after stop", got)
	}
	a := analysesOf(t, got, afterE4FEN)[0]
	if last := a.depths[len(a.depths)-1]; len(a.depths) < analysedDepth || a.bestmove != last.pv[0] {
		t.Fatalf("output %q, want at least %d depths and the last pv's first move as the bestmove", got, analysedDepth)
	}
}

func TestTheWebsitesAnalysisOfAProvenMateWaitsForStop(t *testing.T) {
	e := newEngine()
	e.handle("position fen " + mateInOneFEN)
	e.handle("go infinite")
	awaitOutput(t, e, "info depth "+strconv.Itoa(analysedDepth)+" ")
	select {
	case <-e.running.done:
		t.Fatalf("before stop the output is %q, want no bestmove", e.out.String())
	case <-time.After(earlyBestmoveWatch):
	}
	e.handle("stop")
	a := analysesOf(t, strings.Join(e.await(), "\n"), mateInOneFEN)[0]
	for _, d := range a.depths {
		if d.score != "mate 1" || !slices.Equal(d.pv, []string{"a1a8"}) {
			t.Fatalf("depth %d: score %s pv %v, want mate 1 by a1a8", d.depth, d.score, d.pv)
		}
	}
	if len(a.depths) < analysedDepth || a.bestmove != "a1a8" {
		t.Fatalf("%d depths and bestmove %s, want at least %d depths and a1a8",
			len(a.depths), a.bestmove, analysedDepth)
	}
}

func TestTheWebsitesAnalysisGivesTheSameMateAfterVisitingAnotherPosition(t *testing.T) {
	e := newEngine()
	first := analysesOf(t, analyse(t, e, "position fen "+mateInThreeFEN, analysedDepth), mateInThreeFEN)[0]
	analysesOf(t, analyse(t, e, afterE4, otherDepth), afterE4FEN)
	again := analysesOf(t, analyse(t, e, "position fen "+mateInThreeFEN, analysedDepth), mateInThreeFEN)[0]
	for _, a := range []analysis{first, again} {
		if last := a.depths[len(a.depths)-1]; last.score != "mate 3" || a.bestmove != "f7h6" {
			t.Fatalf("last depth %d scores %s and the bestmove is %s, want mate 3 by f7h6",
				last.depth, last.score, a.bestmove)
		}
		for _, d := range a.depths {
			if strings.HasPrefix(d.score, "mate ") && d.score != "mate 3" {
				t.Fatalf("depth %d scores %s, want only mate 3 once a mate is found", d.depth, d.score)
			}
		}
	}
}

func TestTheWebsitesAnalysisKeepsTheHashAcrossStopAndPositionUntilUcinewgame(t *testing.T) {
	fresh := newEngine()
	unseen := nodesToDepth(t, fresh, afterE4)
	e := newEngine()
	analyse(t, e, afterE4, analysedDepth)
	analyse(t, e, "position fen "+mateInThreeFEN, otherDepth)
	if again := nodesToDepth(t, e, afterE4); again >= unseen {
		t.Errorf("after stop and position the search needs %d nodes, want fewer than the %d of an empty hash",
			again, unseen)
	}
	e.handle("ucinewgame")
	if cleared := nodesToDepth(t, e, afterE4); cleared != unseen {
		t.Errorf("after ucinewgame the search needs %d nodes, want the %d of a new engine", cleared, unseen)
	}
}

func TestAPageThatSkipsStopGetsOneBestmoveForTheOldSearchFirst(t *testing.T) {
	const hash = 8
	e := newEngine()
	e.handle("go infinite")
	awaitOutput(t, e, "info depth 4 ")
	e.handle(afterE4)
	e.handle("setoption name Hash value " + strconv.Itoa(hash))
	e.handle("go infinite")
	e.handle("stop")
	got := strings.Join(e.await(), "\n")
	searches := analysesOf(t, got, startFEN, afterE4FEN)
	if len(searches) != 2 || e.hashMB != hash {
		t.Fatalf("output %q and %d MB, want the old search's bestmove, then the new one's, and %d MB",
			got, e.hashMB, hash)
	}
}

func TestEveryCommandAPageSendsWithoutStopEndsTheOldSearchBeforeItActs(t *testing.T) {
	for _, command := range []string{
		afterE4, "setoption name Hash value 8", "setoption name Move Overhead value 250", "ucinewgame", "go depth 1",
	} {
		e := newEngine()
		e.handle("go infinite")
		old := e.running
		awaitOutput(t, e, "info depth 4 ")
		e.handle(command)
		select {
		case <-old.done:
		default:
			t.Errorf("%s: the old search is still running when the command has acted", command)
		}
		e.finishSearch()
	}
}

func analyse(t *testing.T, e engineOutput, position string, depth int) string {
	t.Helper()
	start := e.out.Len()
	e.handle(position)
	e.handle("go infinite")
	awaitOutputFrom(t, e, start, "info depth "+strconv.Itoa(depth)+" ")
	e.handle("stop")
	e.await()
	return strings.TrimSuffix(e.out.String()[start:], "\n")
}

func nodesToDepth(t *testing.T, e engineOutput, position string) uint64 {
	t.Helper()
	start := e.out.Len()
	e.handle(position)
	e.handle("go depth " + strconv.Itoa(analysedDepth))
	e.await()
	_, nodes := lastDepthAndNodes(t, strings.Split(strings.TrimSuffix(e.out.String()[start:], "\n"), "\n"))
	return nodes
}

func analysesOf(t *testing.T, output string, fens ...string) []analysis {
	t.Helper()
	var analyses []analysis
	lines := strings.Split(output, "\n")
	for len(lines) > 0 && len(analyses) < len(fens) {
		end := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "bestmove ") })
		if end < 0 {
			t.Fatalf("output %q, want a bestmove after each search", output)
		}
		analyses = append(analyses, analysisOf(t, fens[len(analyses)], lines[:end+1]))
		lines = lines[end+1:]
	}
	if len(lines) > 0 || len(analyses) != len(fens) {
		t.Fatalf("output %q, want exactly %d searches", output, len(fens))
	}
	return analyses
}

func analysisOf(t *testing.T, fen string, lines []string) analysis {
	t.Helper()
	a := analysis{bestmove: bestmoveOf(t, lines)}
	for i, line := range lines[:len(lines)-1] {
		d := depthLineOf(t, line)
		if d.depth != i+1 {
			t.Fatalf("line %q is depth %d, want %d: each depth once, in order", line, d.depth, i+1)
		}
		end, err := ParsePosition(append(strings.Fields("fen "+fen+" moves"), d.pv...))
		if err != nil {
			t.Fatalf("depth %d: pv %v is not legal from %s: %v", d.depth, d.pv, fen, err)
		}
		if plies, mate := matePlies(t, d.score); mate && !startsTheMate(&end, len(d.pv), plies) {
			t.Fatalf("depth %d: %s with pv %v, want at most %d plies, all of them ending in checkmate",
				d.depth, d.score, d.pv, plies)
		}
		a.depths = append(a.depths, d)
	}
	if !slices.Contains(legalTexts(t, fen), a.bestmove) {
		t.Fatalf("bestmove %s is not legal in %s", a.bestmove, fen)
	}
	return a
}

func depthLineOf(t *testing.T, line string) depthLine {
	t.Helper()
	match := analysisInfo.FindStringSubmatch(line)
	if match == nil {
		t.Fatalf("%q is not an info line with a score and a pv", line)
	}
	depth, err := strconv.Atoi(match[1])
	if err != nil {
		t.Fatal(err)
	}
	return depthLine{depth: depth, score: match[2], pv: strings.Fields(match[3])}
}

func matePlies(t *testing.T, score string) (int, bool) {
	t.Helper()
	text, mate := strings.CutPrefix(score, "mate ")
	if !mate {
		return 0, false
	}
	moves, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	if moves > 0 {
		return 2*moves - 1, true
	}
	return -2 * moves, true
}

func startsTheMate(end *board.Position, pvPlies, matePlies int) bool {
	var list board.MoveList
	end.GenerateLegal(&list)
	return pvPlies < matePlies || pvPlies == matePlies && list.Len() == 0 && end.InCheck()
}
