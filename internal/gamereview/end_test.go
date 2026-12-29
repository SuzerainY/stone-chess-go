package gamereview

import (
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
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
		{"fifty and insufficient", "k7/8/8/8/8/8/8/6NK w - - 100 80", drawn, "fifty,insufficient"},
		{"mate after fifty", "k7/1Q6/1K6/8/8/8/8/8 b - - 100 80", whiteWon, endMate},
		{"resign", "k7/8/8/8/8/8/1R6/7K b - - 3 80", whiteWon, endResign},
		{"resign at fifty", "k7/8/8/8/8/8/1R6/7K b - - 100 80", whiteWon, endResign},
		{"agreement", "k7/8/8/8/8/8/1R6/7K b - - 3 80", drawn, endAgreement},
		{"unfinished", "k7/8/8/8/8/8/1R6/7K b - - 3 80", unfinished, endUnfinished},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := board.ParseFEN(c.fen)
			if err != nil {
				t.Fatal(err)
			}
			s, err := finalStateOf(&replay{final: p})
			if err != nil {
				t.Fatal(err)
			}
			if got := gameEnd(endRules(&s, c.o), c.o, "Normal"); got != c.want {
				t.Errorf("gameEnd = %q, want %q", got, c.want)
			}
		})
	}
}

func TestEveryDrawRuleThatHoldsIsListed(t *testing.T) {
	s := finalState{legal: 3, halfmove: fiftyMovePlies, repetitions: threefoldCount}
	if got := gameEnd(endRules(&s, drawn), drawn, "Normal"); got != "threefold,fifty" {
		t.Errorf("gameEnd = %q, want threefold,fifty", got)
	}
}

func TestRepetitionsCountTheFinalPositionIgnoringClocks(t *testing.T) {
	start := board.StartPosition()
	moves := []move{
		{fen: start.FEN()},
		{fen: "rnbqkbnr/pppppppp/8/8/8/5N2/PPPPPPPP/RNBQKB1R b KQkq - 1 1"},
		{fen: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 4 3"},
		{fen: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w Kkq - 8 5"},
	}
	s, err := finalStateOf(&replay{moves: moves, final: start})
	if err != nil {
		t.Fatal(err)
	}
	if s.repetitions != threefoldCount {
		t.Errorf("repetitions = %d, want %d", s.repetitions, threefoldCount)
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
	for _, c := range cases {
		if got := gameEnd(0, whiteWon, c.termination); got != c.want {
			t.Errorf("gameEnd(%q) = %q, want %q", c.termination, got, c.want)
		}
	}
}

func TestATimeoutDrawIsATimeoutNotARule(t *testing.T) {
	s := finalState{legal: 5}
	if got := gameEnd(endRules(&s, drawn), drawn, "Time forfeit"); got != endTimeout {
		t.Errorf("gameEnd = %q, want %q", got, endTimeout)
	}
}
