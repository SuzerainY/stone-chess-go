package search

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	walkStartFEN    = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	mateInThreeFEN  = "5rk1/5Npp/8/8/2Q5/8/6PP/6K1 w - - 0 1"
	matedInOneFEN   = "k7/8/1K6/8/8/8/8/7R b - - 0 1"
	mateInThreeRest = "g8h8 c4g8 f8g8 h6f7"
	cutShortRest    = "g8h8 c4g8 f8g8"
	cutShortLine    = "f7h6 " + cutShortRest
	mateInThreeLine = "f7h6 " + mateInThreeRest
	searchedDepth   = 9
	revisitedDepth  = 2
	otherDepth      = 6
	notAMate        = 500
)

func TestTheShownLineWalksOnThroughTheTable(t *testing.T) {
	tests := []struct {
		name, fen, line, table string
		score                  int
		want                   string
	}{
		{"legal table moves extend the line", walkStartFEN, "e2e4", "e7e5 g1f3", 0, "e2e4 e7e5 g1f3"},
		{"a missing entry ends the walk", walkStartFEN, "e2e4", "", 0, "e2e4"},
		{"a repetition ends the walk", walkStartFEN, "", "g1f3 g8f6 f3g1 f6g8 g1f3", 0, "g1f3 g8f6 f3g1 f6g8"},
		{"a mate at its distance shows the walk", mateInThreeFEN, "f7h6", mateInThreeRest, Mate - 5, mateInThreeLine},
		{"a mate at another distance shows the searched", mateInThreeFEN, "f7h6", mateInThreeRest, Mate - 3, "f7h6"},
		{"a mate whose walk ends short shows the searched", mateInThreeFEN, "f7h6", cutShortRest, Mate - 5, "f7h6"},
		{"no mate shows the walk however it ends", mateInThreeFEN, "f7h6", cutShortRest, notAMate, cutShortLine},
		{"being mated at its distance shows the walk", matedInOneFEN, "a8b8", "h1h8", -(Mate - 2), "a8b8 h1h8"},
	}
	for _, tt := range tests {
		s := NewSearcher(ignoreInfo, time.Now, testHashMB)
		root, lineEnd := positionAfter(t, tt.fen, ""), positionAfter(t, tt.fen, tt.line)
		line := movesOf(t, &root, tt.line)
		storeLine(t, s, &lineEnd, tt.table)
		if got := shownText(t, s, tt.fen, line, tt.score); got != tt.want {
			t.Errorf("%s: shown %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestAnIllegalTableMoveEndsTheWalk(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	start := positionAfter(t, walkStartFEN, "")
	afterE4 := positionAfter(t, walkStartFEN, "e2e4")
	s.tt.store(afterE4.Key(), newRecord(legalMove(t, &start, "g1f3"), 0, 1, exactBound))
	if got := shownText(t, s, walkStartFEN, movesOf(t, &start, "e2e4"), 0); got != "e2e4" {
		t.Fatalf("shown %q after a white move stored for Black, want e2e4", got)
	}
}

func TestTheWalkEndsAtThePlyLimit(t *testing.T) {
	s := NewSearcher(ignoreInfo, time.Now, testHashMB)
	game := longGame(t, MaxPly+otherDepth)
	start := positionAfter(t, walkStartFEN, "")
	storeLine(t, s, &start, game)
	if got := strings.Fields(shownText(t, s, walkStartFEN, nil, 0)); len(got) != MaxPly {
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

func shownText(t *testing.T, s *Searcher, fen string, line []chess.Move, score int) string {
	t.Helper()
	p := positionAfter(t, fen, "")
	before := p
	shown := s.shownLine(&p, line, score)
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
