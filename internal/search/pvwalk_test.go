package search

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	walkStartFEN      = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	mateInThreeFEN    = "5rk1/5Npp/8/8/2Q5/8/6PP/6K1 w - - 0 1"
	matedInOneFEN     = "k7/8/1K6/8/8/8/8/7R b - - 0 1"
	stalemateNextFEN  = "7k/8/6Q1/8/8/8/8/K7 w - - 0 1"
	fiftyNextFEN      = "7k/8/8/8/8/8/8/K5R1 w - - 99 120"
	bareKnightNextFEN = "k7/8/8/8/8/2r5/8/KN6 w - - 0 1"
	mateInThreeRest   = "g8h8 c4g8 f8g8 h6f7"
	cutShortRest      = "g8h8 c4g8 f8g8"
	cutShortLine      = "f7h6 " + cutShortRest
	mateInThreeLine   = "f7h6 " + mateInThreeRest
	searchedDepth     = 9
	revisitedDepth    = 2
	otherDepth        = 6
	notAMate          = 500
)

type walkCase struct {
	name, fen, line, table string
	depth, score           int
	want                   string
}

var walkCases = []walkCase{
	{
		name: "legal table moves extend the line", fen: walkStartFEN, line: "e2e4", table: "e7e5 g1f3",
		depth: 3, want: "e2e4 e7e5 g1f3",
	},
	{name: "a missing entry ends the walk", fen: walkStartFEN, line: "e2e4", depth: 3, want: "e2e4"},
	{
		name: "a draw score shows a walk that ends in a repetition", fen: walkStartFEN,
		table: "g1f3 g8f6 f3g1 f6g8 g1f3", depth: otherDepth, score: Draw, want: "g1f3 g8f6 f3g1 f6g8",
	},
	{
		name: "another score shows the searched line when the walk repeats", fen: walkStartFEN,
		table: "g1f3 g8f6 f3g1 f6g8 g1f3", depth: otherDepth, score: notAMate, want: "",
	},
	{
		name: "a draw score shows a walk that ends by the fifty-move rule", fen: fiftyNextFEN, table: "a1b1",
		depth: 1, score: Draw, want: "a1b1",
	},
	{
		name: "another score shows the searched line when the walk ends by the fifty-move rule", fen: fiftyNextFEN,
		table: "a1b1", depth: 1, score: notAMate, want: "",
	},
	{
		name: "a draw score shows a walk that ends with too little material to mate", fen: bareKnightNextFEN,
		table: "b1c3", depth: 1, score: Draw, want: "b1c3",
	},
	{
		name: "another score shows the searched line when the walk leaves too little material",
		fen:  bareKnightNextFEN, table: "b1c3", depth: 1, score: notAMate, want: "",
	},
	{
		name: "a walk past the depth is cut at it", fen: walkStartFEN, line: "e2e4", table: "e7e5 g1f3 b8c6",
		depth: 3, want: "e2e4 e7e5 g1f3",
	},
	{
		name: "the searched line is never cut", fen: walkStartFEN, line: "e2e4 e7e5 g1f3", table: "b8c6",
		depth: 2, want: "e2e4 e7e5 g1f3",
	},
	{
		name: "a mate at its distance shows the walk past the depth", fen: mateInThreeFEN, line: "f7h6",
		table: mateInThreeRest, depth: revisitedDepth, score: Mate - 5, want: mateInThreeLine,
	},
	{
		name: "a mate at another distance shows the searched line", fen: mateInThreeFEN, line: "f7h6",
		table: mateInThreeRest, depth: revisitedDepth, score: Mate - 3, want: "f7h6",
	},
	{
		name: "a mate whose walk ends short shows the searched line", fen: mateInThreeFEN, line: "f7h6",
		table: cutShortRest, depth: revisitedDepth, score: Mate - 5, want: "f7h6",
	},
	{
		name: "a mate whose walk has its length but no checkmate shows the searched line", fen: mateInThreeFEN,
		line: "f7h6", table: cutShortRest, depth: revisitedDepth, score: Mate - 4, want: "f7h6",
	},
	{
		name: "being mated at its distance shows the walk", fen: matedInOneFEN, line: "a8b8", table: "h1h8",
		depth: 1, score: -(Mate - 2), want: "a8b8 h1h8",
	},
	{
		name: "no mate shows a walk that ends with moves left", fen: mateInThreeFEN, line: "f7h6",
		table: cutShortRest, depth: 4, score: notAMate, want: cutShortLine,
	},
	{
		name: "no mate shows the searched line when the walk mates", fen: mateInThreeFEN, line: "f7h6",
		table: mateInThreeRest, depth: 5, score: notAMate, want: "f7h6",
	},
	{
		name: "a draw score shows a walk that stalemates", fen: stalemateNextFEN, table: "g6f7",
		depth: 1, score: Draw, want: "g6f7",
	},
	{
		name: "another score shows the searched line when the walk stalemates", fen: stalemateNextFEN,
		table: "g6f7", depth: 1, score: notAMate, want: "",
	},
}

func TestTheShownLineWalksOnThroughTheTable(t *testing.T) {
	for _, tt := range walkCases {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		root, lineEnd := positionAfter(t, tt.fen, ""), positionAfter(t, tt.fen, tt.line)
		line := movesOf(t, &root, tt.line)
		storeLine(t, s, &lineEnd, tt.table)
		if got := shownText(t, s, tt.fen, line, tt.depth, tt.score); got != tt.want {
			t.Errorf("%s: shown %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestAnIllegalTableMoveEndsTheWalk(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	start := positionAfter(t, walkStartFEN, "")
	afterE4 := positionAfter(t, walkStartFEN, "e2e4")
	s.tt.store(afterE4.Key(), newRecord(legalMove(t, &start, "g1f3"), 0, 1, exactBound))
	if got := shownText(t, s, walkStartFEN, movesOf(t, &start, "e2e4"), 3, 0); got != "e2e4" {
		t.Fatalf("shown %q after a white move stored for Black, want e2e4", got)
	}
}

func TestTheWalkEndsAtThePlyLimit(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	game := longGame(t, MaxPly+otherDepth)
	start := positionAfter(t, walkStartFEN, "")
	storeLine(t, s, &start, game)
	if got := strings.Fields(shownText(t, s, walkStartFEN, nil, MaxPly, 0)); len(got) != MaxPly {
		t.Fatalf("the walk along a stored game of %d plies shows %d, want %d",
			len(strings.Fields(game)), len(got), MaxPly)
	}
}

func TestTheWalkedLineIsOnlyReported(t *testing.T) {
	var shown []int
	s := NewSearcher(func(info Info) { shown = append(shown, len(info.PV)) }, time.Now, testHashMB)
	revisitMateInThree(t, s)
	shown = shown[:0]
	p := positionAfter(t, mateInThreeFEN, "")
	got := s.Search(&p, &Limits{Depth: revisitedDepth, Nodes: NoNodeLimit})
	searched := s.pv.line()
	if shown[revisitedDepth-1] <= len(searched) {
		t.Fatalf("depth %d shows %d plies of a %d-ply searched line: the test needs a line the walk extends",
			revisitedDepth, shown[revisitedDepth-1], len(searched))
	}
	if kept := s.previous.moves[:s.previous.length]; !slices.Equal(kept, searched) || got.Best != searched[0] {
		t.Fatalf("kept %v and played %v, want the searched line %v and its first move", kept, got.Best, searched)
	}
}

func TestAProvenMateWithACutShortLineDoesNotEndATimedSearchEarly(t *testing.T) {
	s := NewSearcher(ignoreInfo, func() time.Time { return clockBase }, testHashMB)
	revisitMateInThree(t, s)
	p := positionAfter(t, mateInThreeFEN, "")
	got := s.Search(&p, moveTimeLimits(time.Hour, clockBase))
	if got.Depth <= revisitedDepth || len(s.pv.line()) != len(strings.Fields(mateInThreeLine)) {
		t.Fatalf("the timed search ends at depth %d with the searched line %v, want it to go on until the line mates",
			got.Depth, s.pv.line())
	}
}

func TestAWalkThroughAReusedTableAllocatesNothing(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	revisitMateInThree(t, s)
	p := positionAfter(t, mateInThreeFEN, "")
	limits := Limits{Depth: revisitedDepth, Nodes: NoNodeLimit}
	if allocs := testing.AllocsPerRun(5, func() { s.Search(&p, &limits) }); allocs != 0 {
		t.Fatalf("a search whose lines are walked through a reused table allocates %v times", allocs)
	}
}

func revisitMateInThree(t *testing.T, s *Searcher) {
	t.Helper()
	p := positionAfter(t, mateInThreeFEN, "")
	s.Search(&p, &Limits{Depth: searchedDepth, Nodes: NoNodeLimit})
	other := positionAfter(t, walkStartFEN, "e2e4")
	s.Search(&other, &Limits{Depth: otherDepth, Nodes: NoNodeLimit})
}

func movesOf(t *testing.T, from *board.Position, moves string) []chess.Move {
	t.Helper()
	p := *from
	var line []chess.Move
	for uci := range strings.FieldsSeq(moves) {
		m := legalMove(t, &p, uci)
		line = append(line, m)
		p.Make(m)
	}
	return line
}

func storeLine(t *testing.T, s *Searcher, from *board.Position, moves string) {
	t.Helper()
	p := *from
	for _, m := range movesOf(t, from, moves) {
		s.tt.store(p.Key(), newRecord(m, 0, 1, exactBound))
		p.Make(m)
	}
}

func shownText(t *testing.T, s *Searcher, fen string, line []chess.Move, depth, score int) string {
	t.Helper()
	p := positionAfter(t, fen, "")
	before := p
	shown := s.shownLine(&p, line, depth, score)
	if p != before {
		t.Fatalf("%s: the walk left the position as %s", fen, p.FEN())
	}
	texts := make([]string, len(shown))
	for i, m := range shown {
		texts[i] = m.String()
	}
	return strings.Join(texts, " ")
}

func longGame(t *testing.T, plies int) string {
	t.Helper()
	p := positionAfter(t, walkStartFEN, "")
	var list board.MoveList
	texts := make([]string, 0, plies)
	for ply := range plies {
		p.GenerateLegal(&list)
		if list.Len() == 0 {
			t.Fatalf("the long game ends at ply %d", ply)
		}
		m := list.Moves()[(ply*7+3)%list.Len()]
		texts = append(texts, m.String())
		p.Make(m)
	}
	return strings.Join(texts, " ")
}
