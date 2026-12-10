package gauntlet

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testVersion = "fastchess 1.8.3"
	startFEN    = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	idleWatch   = "start 2026-12-09T20:00:00Z\nat start: idle\nsample 2026-12-09T20:00:00Z: idle\n" +
		"end 2026-12-09T23:00:00Z\nat end: idle\nfastchess exit 0\n"
)

type playedGame struct {
	round       int
	white       string
	black       string
	opening     []string
	result      string
	termination string
	reason      string
}

type stream struct {
	version string
	ending  string
	extra   int
	games   []playedGame
}

func line(t testing.TB, fields map[string]any) string {
	t.Helper()
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (s stream) text(t testing.TB) string {
	t.Helper()
	lines := []string{line(t, map[string]any{
		"event": "tournament_started", "schema": eventSchema, "version": s.version,
		"total_games": len(s.games) + s.extra,
	})}
	for i, g := range s.games {
		lines = append(lines,
			line(t, map[string]any{
				"event": "game_started", "game": i + 1, "round": g.round, "white": g.white, "black": g.black,
				"start_fen": startFEN, "opening": g.opening,
			}),
			line(t, map[string]any{"event": "move", "game": i + 1, "move": "e2e4"}),
			line(t, map[string]any{
				"event": "game_finished", "game": i + 1, "result": g.result, "termination": g.termination,
				"reason": g.reason,
			}))
	}
	lines = append(lines, line(t, map[string]any{"event": "tournament_finished", "reason": s.ending}))
	return strings.Join(lines, "\n") + "\n"
}

func opening(round int) []string {
	firsts := []string{"e2e4", "d2d4", "c2c4", "g1f3", "b2b3"}
	return []string{firsts[round%len(firsts)], "g8f6"}
}

func normalGame(round int, white, black, result string) playedGame {
	return playedGame{round, white, black, opening(round), result, normalTermination, "by rule"}
}

var pentaResults = [pentaSize][2]string{
	{"0-1", "1-0"},
	{"1/2-1/2", "1-0"},
	{"1-0", "1-0"},
	{"1-0", "1/2-1/2"},
	{"1-0", "0-1"},
}

func pairsFor(anchor string, counts penta) []playedGame {
	var games []playedGame
	round := 0
	for k, n := range counts {
		for range n {
			round++
			games = append(games,
				normalGame(round, "Stone", anchor, pentaResults[k][0]),
				normalGame(round, anchor, "Stone", pentaResults[k][1]))
		}
	}
	return games
}

func validStream(anchor string, counts penta) stream {
	return stream{version: testVersion, ending: completedEnding, games: pairsFor(anchor, counts)}
}

type fakeBlock struct {
	slug     string
	identity string
	events   stream
	log      string
	faults   string
	watch    string
}

func writeRun(t *testing.T, blocks ...fakeBlock) string {
	t.Helper()
	dir := t.TempDir()
	for i := range blocks {
		b := &blocks[i]
		blockDir := filepath.Join(dir, b.slug)
		files := map[string]string{
			IdentityFile: b.identity, EventsFile: b.events.text(t), LogFile: b.log,
			BlockFile: cmp.Or(b.watch, idleWatch),
		}
		if b.faults != "" {
			files[FaultsFile] = b.faults
		}
		if err := os.MkdirAll(blockDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(blockDir, name), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}
