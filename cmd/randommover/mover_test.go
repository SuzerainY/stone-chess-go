package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const (
	testSeed      = 42
	gamePlies     = 300
	uniformDraws  = 20_000
	startMoves    = 20
	uniformMargin = 0.15
	castleDraws   = 400
)

var errClosed = errors.New("closed")

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errClosed
}

type moverOutput struct {
	*mover

	out *strings.Builder
}

func newTestMover(seed uint64) moverOutput {
	var out strings.Builder
	return moverOutput{newMover(strings.NewReader(""), &out, seed), &out}
}

func (m moverOutput) reply(line string) []string {
	m.out.Reset()
	m.handle(line)
	return strings.Split(strings.TrimSuffix(m.out.String(), "\n"), "\n")
}

func (m moverOutput) bestmove(t *testing.T, position string) string {
	t.Helper()
	if got := m.reply(position); len(got) != 1 || got[0] != "" {
		t.Fatalf("%q answered %q, want no output", position, got)
	}
	got := m.reply("go wtime 1000 btime 1000 winc 10 binc 10")
	move, ok := strings.CutPrefix(got[0], "bestmove ")
	if len(got) != 1 || !ok {
		t.Fatalf("go answered %q, want one bestmove line", got)
	}
	return move
}

func legalMoves(t *testing.T, fen string) []string {
	t.Helper()
	p, err := board.ParseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	var list board.MoveList
	p.GenerateLegal(&list)
	texts := make([]string, 0, list.Len())
	for _, m := range list.Moves() {
		texts = append(texts, m.String())
	}
	return texts
}

func playGame(t *testing.T, seed uint64) []string {
	t.Helper()
	m := newTestMover(seed)
	var played []string
	for range gamePlies {
		move := m.bestmove(t, "position startpos moves "+strings.Join(played, " "))
		if move == nullMove {
			break
		}
		if legal := legalMoves(t, m.pos.FEN()); !slices.Contains(legal, move) {
			t.Fatalf("after %q played %s, want one of %q", played, move, legal)
		}
		played = append(played, move)
	}
	return played
}

func TestEveryMoveIsLegal(t *testing.T) {
	for seed := range uint64(5) {
		if played := playGame(t, seed); len(played) == 0 {
			t.Fatalf("seed %d played no move", seed)
		}
	}
}

func TestSameSeedPlaysTheSameMoves(t *testing.T) {
	first, second := playGame(t, testSeed), playGame(t, testSeed)
	if !slices.Equal(first, second) {
		t.Fatalf("seed %d played %q, then %q", testSeed, first, second)
	}
}

func TestDifferentSeedsPlayDifferentMoves(t *testing.T) {
	if first, second := playGame(t, testSeed), playGame(t, testSeed+1); slices.Equal(first, second) {
		t.Fatalf("seeds %d and %d both played %q", testSeed, testSeed+1, first)
	}
}

func TestMovesCarryOnFromGameToGame(t *testing.T) {
	m := newTestMover(testSeed)
	first := m.bestmove(t, "position startpos")
	var rest []string
	for range startMoves {
		m.reply("ucinewgame")
		rest = append(rest, m.bestmove(t, "position startpos"))
	}
	if slices.IndexFunc(rest, func(move string) bool { return move != first }) < 0 {
		t.Fatalf("every new game opened %s", first)
	}
}

func TestEveryMoveIsEquallyLikely(t *testing.T) {
	m := newTestMover(testSeed)
	counts := map[string]int{}
	for range uniformDraws {
		counts[m.bestmove(t, "position startpos")]++
	}
	want := uniformDraws / startMoves
	low, high := int(float64(want)*(1-uniformMargin)), int(float64(want)*(1+uniformMargin))
	if len(counts) != startMoves {
		t.Fatalf("chose %d distinct moves, want all %d", len(counts), startMoves)
	}
	for move, n := range counts {
		if n < low || n > high {
			t.Errorf("%s chosen %d times in %d, want %d to %d", move, n, uniformDraws, low, high)
		}
	}
}

func TestNoLegalMoveAnswersTheNullMove(t *testing.T) {
	for _, fen := range []string{"7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1"} {
		if got := newTestMover(testSeed).bestmove(t, "position fen "+fen); got != nullMove {
			t.Errorf("%s: bestmove %s, want %s", fen, got, nullMove)
		}
	}
}

func TestOnlyMoveIsPlayed(t *testing.T) {
	const fen = "k7/8/1K6/8/8/8/8/7R b - - 0 1"
	if got := newTestMover(testSeed).bestmove(t, "position fen "+fen); got != "a8b8" {
		t.Fatalf("bestmove %s, want a8b8", got)
	}
}

func TestHandshakeReportsTheSeed(t *testing.T) {
	got := newTestMover(testSeed).reply("uci")
	want := []string{"id name " + name, "id author " + version.Author, "info string seed 42", "uciok"}
	if !slices.Equal(got, want) {
		t.Fatalf("uci answered %q, want %q", got, want)
	}
}

func TestIsReadyAnswersReadyOK(t *testing.T) {
	if got := newTestMover(testSeed).reply("isready"); !slices.Equal(got, []string{"readyok"}) {
		t.Fatalf("isready answered %q, want readyok", got)
	}
}

func TestPositionPlaysTheMoves(t *testing.T) {
	m := newTestMover(testSeed)
	m.reply("position startpos moves e2e4 e7e5")
	if got, want := m.pos.FEN(), "rnbqkbnr/pppp1ppp/8/4p3/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2"; got != want {
		t.Fatalf("FEN %q, want %q", got, want)
	}
}

func TestRejectedPositionKeepsThePreviousOne(t *testing.T) {
	m := newTestMover(testSeed)
	m.reply("position startpos moves e2e4")
	before := m.pos.FEN()
	got := m.reply("position startpos moves e2e5")
	if len(got) != 1 || !strings.HasPrefix(got[0], "info string position rejected: ") || m.pos.FEN() != before {
		t.Fatalf("answered %q with FEN %q, want one rejection and %q", got, m.pos.FEN(), before)
	}
}

func TestNewGameResetsToTheStartPosition(t *testing.T) {
	m := newTestMover(testSeed)
	m.reply("position startpos moves e2e4")
	m.reply("ucinewgame")
	if start := board.StartPosition(); m.pos.FEN() != start.FEN() {
		t.Fatalf("FEN %q after ucinewgame, want the start position", m.pos.FEN())
	}
}

func TestRunStopsReadingAtQuit(t *testing.T) {
	var out strings.Builder
	input := "uci\n\n  isready \r\nxyzzy\nquit\nisready\n"
	if err := newMover(strings.NewReader(input), &out, testSeed).run(); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.HasSuffix(got, "uciok\nreadyok\n") {
		t.Fatalf("output %q, want the handshake then one readyok", got)
	}
}

func TestRunReturnsTheWriteError(t *testing.T) {
	err := newMover(strings.NewReader("isready\nisready\n"), closedWriter{}, testSeed).run()
	if !errors.Is(err, errClosed) {
		t.Fatalf("run = %v, want %v", err, errClosed)
	}
}

func TestCastlesAreSentAsTheKingsMoveAndReadBack(t *testing.T) {
	const fen = "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	after := map[string]string{
		"e1g1": "r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1",
		"e1c1": "r3k2r/8/8/8/8/8/8/2KR3R b kq - 1 1",
	}
	m := newTestMover(testSeed)
	seen := map[string]bool{}
	for range castleDraws {
		seen[m.bestmove(t, "position fen "+fen)] = true
	}
	for move, want := range after {
		if !seen[move] {
			t.Errorf("never played %s in %d draws from %q", move, castleDraws, fen)
		}
		m.reply("position fen " + fen + " moves " + move)
		if got := m.pos.FEN(); got != want {
			t.Errorf("position after %s is %q, want %q", move, got, want)
		}
	}
}
