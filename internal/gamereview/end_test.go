package gamereview

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/internal/board"
)

func TestFinalPositionsEndByTheirRule(t *testing.T) {
	cases := []struct {
		name, fen string
		o         outcome
		want      string
	}{
		{"mate", "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3", blackWon, endMate},
		{"stalemate", "k7/8/1Q6/8/8/8/8/7K b - - 0 1", drawn, endStalemate},
		{"insufficient", "k7/8/8/8/8/8/8/6NK w - - 0 1", drawn, endInsufficient},
		{"fifty", "k7/8/8/8/8/8/1R6/7K b - - 100 80", drawn, endFifty},
		{"fifty before insufficient", "k7/8/8/8/8/8/8/6NK w - - 100 80", drawn, endFifty},
		{"resign", "k7/8/8/8/8/8/1R6/7K b - - 3 80", whiteWon, endResign},
		{"agreement", "k7/8/8/8/8/8/1R6/7K b - - 3 80", drawn, endAgreement},
		{"unfinished", "k7/8/8/8/8/8/1R6/7K b - - 3 80", unfinished, endUnfinished},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := board.ParseFEN(c.fen)
			if err != nil {
				t.Fatal(err)
			}
			s, err := finalStateOf(&p)
			if err != nil {
				t.Fatal(err)
			}
			if got := gameEnd(&s, c.o, "Normal"); got != c.want {
				t.Errorf("gameEnd = %q, want %q", got, c.want)
			}
		})
	}
}

func TestTerminationTagsNameTheOtherEnds(t *testing.T) {
	cases := []struct{ termination, want string }{
		{"Time forfeit", endTimeout},
		{"Abandoned", endAbandoned},
		{"Rules infraction", endInfraction},
		{"Unterminated", endUnterminated},
		{"Something new", endOther},
	}
	s := finalState{legal: 20}
	for _, c := range cases {
		if got := gameEnd(&s, whiteWon, c.termination); got != c.want {
			t.Errorf("gameEnd(%q) = %q, want %q", c.termination, got, c.want)
		}
	}
}

func TestATimeoutDrawIsATimeoutNotARule(t *testing.T) {
	s := finalState{legal: 5}
	if got := gameEnd(&s, drawn, "Time forfeit"); got != endTimeout {
		t.Errorf("gameEnd = %q, want %q", got, endTimeout)
	}
}
