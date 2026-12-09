package gauntlet

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestReadBlockKeepsTheFinishedGamesInOrder(t *testing.T) {
	s := validStream("Halogen 3.0", penta{0, 1, 0, 1, 0})
	b, err := readBlock(strings.NewReader(s.text(t)))
	if err != nil {
		t.Fatalf("readBlock: %v", err)
	}
	games := b.finished()
	if b.version != testVersion || b.total != 4 || b.ending != completedEnding || len(games) != 4 {
		t.Fatalf("block = %q, %d games planned, ending %q, %d finished; want %q, 4, %q, 4",
			b.version, b.total, b.ending, len(games), testVersion, completedEnding)
	}
	want := s.games[2]
	wantText := fmt.Sprint(3, want.round, want.white, want.black, startFEN, want.opening, want.result)
	got := games[2]
	gotText := fmt.Sprint(got.id, got.round, got.white, got.black, got.startFEN, got.opening, got.result)
	if gotText != wantText {
		t.Errorf("game 3 = %s, want %s", gotText, wantText)
	}
}

func TestReadBlockLeavesAbortedGamesOut(t *testing.T) {
	text := validStream("A", penta{0, 0, 1, 0, 0}).text(t) +
		line(t, map[string]any{"event": "game_started", "game": 3, "round": 2, "white": "Stone", "black": "A"}) + "\n" +
		line(t, map[string]any{"event": "game_aborted", "game": 3, "reason": "Game interrupted"}) + "\n"
	b, err := readBlock(strings.NewReader(text))
	if err != nil || len(b.finished()) != 2 {
		t.Errorf("readBlock = %d finished games, %v; want 2", len(b.finished()), err)
	}
}

func TestReadBlockRefusesABadStream(t *testing.T) {
	start := line(t, map[string]any{"event": "game_started", "game": 1, "round": 1}) + "\n"
	finish := func(result string) string {
		return line(t, map[string]any{"event": "game_finished", "game": 1, "result": result}) + "\n"
	}
	cases := []struct {
		name string
		text string
		want error
	}{
		{"another schema", line(t, map[string]any{"event": "tournament_started", "schema": 2}) + "\n", errSchema},
		{"a game started twice", start + start, errGameTwice},
		{"a game finished without starting", finish("1-0"), errUnknownGame},
		{"a game finished twice", start + finish("1-0") + finish("1-0"), errEndedTwice},
		{"an unfinished result", start + finish("*"), errResult},
		{"broken JSON", "{\"event\":\n", errEvents},
	}
	for _, c := range cases {
		if _, err := readBlock(strings.NewReader(c.text)); !errors.Is(err, c.want) || !errors.Is(err, errEvents) {
			t.Errorf("%s: readBlock = %v, want %v", c.name, err, c.want)
		}
	}
}

func FuzzReadBlock(f *testing.F) {
	f.Add(validStream("A", penta{1, 0, 1, 0, 1}).text(f))
	f.Add("{\"event\":\"game_finished\",\"game\":1}\n")
	f.Add("{\"event\":\"tournament_started\",\"schema\":1,\"total_games\":-3}\n")
	f.Fuzz(func(t *testing.T, text string) {
		b, err := readBlock(strings.NewReader(text))
		if err != nil {
			return
		}
		for _, g := range b.finished() {
			if _, ok := whiteHalfPoints[g.result]; !ok {
				t.Fatalf("finished game %d has result %q", g.id, g.result)
			}
		}
		judgeBlock(&b, "Stone", &Anchor{Name: "A"}, nil)
	})
}
