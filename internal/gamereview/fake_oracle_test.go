package gamereview

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	fakeModeEnv    = "GAMEREVIEW_FAKE_ORACLE_MODE"
	fakeLogEnv     = "GAMEREVIEW_FAKE_ORACLE_LOG"
	fakeScoresEnv  = "GAMEREVIEW_FAKE_ORACLE_SCORES"
	fakeOracleName = "SecretOracleName"
	fakeNormal     = "normal"
	fakeNoThreads  = "no-threads"
	fakeNoMultiPV  = "no-multipv"
	fakeAnyMove    = "ignores-searchmoves"
	fakeShort      = "stops-short-of-depth"
	fakePVPlies    = 3
	fakeDepth      = 12
	noScore        = "none"
	positionPrefix = "position fen "
	fenFieldCount  = 6
	scoresFile     = "testdata/batch/scores.tsv"
)

var pieceValues = map[rune]int{
	'P': 100, 'N': 300, 'B': 300, 'R': 500, 'Q': 900,
	'p': -100, 'n': -300, 'b': -300, 'r': -500, 'q': -900,
}

const fakeMaxHash = 33554432

var fakeDeclarations = map[string]string{
	"Threads":    "type spin default 1 min 1 max 1024",
	"Hash":       "type spin default 16 min 1 max " + strconv.Itoa(fakeMaxHash),
	"MultiPV":    "type spin default 1 min 1 max 500",
	"SyzygyPath": "type string default <empty>",
}

var fakeOptions = map[string][]string{
	fakeNormal:    {"Threads", "Hash", "SyzygyPath", "MultiPV"},
	fakeNoThreads: {"Hash", "SyzygyPath", "MultiPV"},
	fakeNoMultiPV: {"Threads", "Hash", "SyzygyPath"},
	fakeAnyMove:   {"Threads", "Hash", "SyzygyPath", "MultiPV"},
	fakeShort:     {"Threads", "Hash", "SyzygyPath", "MultiPV"},
}

type fakeAnswer struct {
	score string
	best  string
	deep  string
}

type fakeOracle struct {
	mode     string
	out      io.Writer
	log      io.Writer
	answers  map[string]fakeAnswer
	position board.Position
	multiPV  int
}

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeModeEnv); mode != "" {
		if err := runFakeOracle(mode, os.Getenv(fakeLogEnv), os.Getenv(fakeScoresEnv)); err != nil {
			fmt.Fprintln(os.Stderr, "fake oracle:", err)
		}
		return
	}
	m.Run()
}

func runFakeOracle(mode, logPath, scoresPath string) error {
	answers, err := readAnswers(scoresPath)
	if err != nil {
		return err
	}
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	f := &fakeOracle{mode: mode, out: os.Stdout, log: logFile, answers: answers, multiPV: 1}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		quit, err := f.handle(in.Text())
		if err != nil || quit {
			return errors.Join(err, logFile.Close())
		}
	}
	return errors.Join(in.Err(), logFile.Close())
}

func readAnswers(path string) (map[string]fakeAnswer, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	answers := map[string]fakeAnswer{}
	for line := range strings.Lines(string(text)) {
		cells := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
		cells = append(cells, "", "")
		answers[cells[0]] = fakeAnswer{score: cells[1], best: cells[2], deep: cells[3]}
	}
	return answers, nil
}

func (f *fakeOracle) handle(line string) (bool, error) {
	if _, err := fmt.Fprintln(f.log, line); err != nil {
		return false, err
	}
	switch word, _, _ := strings.Cut(line, " "); word {
	case "uci":
		return false, f.handshake()
	case "isready":
		return false, f.say("readyok")
	case "position":
		return false, f.setPosition(line)
	case "setoption":
		return false, f.setOption(line)
	case "go":
		return false, f.search(line)
	case "quit":
		return true, nil
	default:
		return false, nil
	}
}

func (f *fakeOracle) say(lines ...string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(f.out, line); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeOracle) handshake() error {
	lines := []string{"id name " + fakeOracleName}
	for _, name := range fakeOptions[f.mode] {
		lines = append(lines, "option name "+name+" "+fakeDeclarations[name])
	}
	return f.say(append(lines, "uciok")...)
}

func (f *fakeOracle) setPosition(line string) error {
	fields := strings.Fields(strings.TrimPrefix(line, positionPrefix))
	p, err := board.ParseFEN(strings.Join(fields[:fenFieldCount], " "))
	if err != nil {
		return err
	}
	for _, text := range fields[min(len(fields), fenFieldCount+1):] {
		m, ok := legalMove(&p, text)
		if !ok {
			return fmt.Errorf("%w: %q", errOracleMove, text)
		}
		p.Make(m)
	}
	f.position = p
	return nil
}

func (f *fakeOracle) shallowSearch() error {
	key := positionKey(f.position.FEN())
	answer, ok := f.answers[key]
	if !ok {
		answer.score = "cp " + strconv.Itoa(fakeMaterial(key))
	}
	pv := fakePV(&f.position, answer.best)
	best := cmp.Or(answer.best, pv[0])
	if answer.score == noScore {
		return f.say("bestmove " + best)
	}
	info := fmt.Sprintf("info depth %d multipv 1 score %s nodes 1 pv %s",
		fakeDepth, answer.score, strings.Join(pv, " "))
	return f.say(info, "bestmove "+best)
}

func fakeMaterial(key string) int {
	placement, rest, _ := strings.Cut(key, " ")
	sum := 0
	for _, c := range placement {
		sum += pieceValues[c]
	}
	if strings.HasPrefix(rest, "b") {
		return -sum
	}
	return sum
}

func fakePV(p *board.Position, best string) []string {
	m, ok := legalMove(p, best)
	if !ok {
		return firstMoves(p, fakePVPlies)
	}
	after := *p
	after.Make(m)
	return append([]string{best}, firstMoves(&after, fakePVPlies-1)...)
}

func firstMoves(start *board.Position, plies int) []string {
	p := *start
	var moves []string
	for range plies {
		var list board.MoveList
		p.GenerateLegal(&list)
		if list.Len() == 0 {
			break
		}
		m := list.Moves()[0]
		moves = append(moves, m.String())
		p.Make(m)
	}
	return moves
}

type oracleRun struct {
	oracle Oracle
	log    string
}

func fakeOracleRun(t *testing.T, mode, scoresPath string, jobs int, options ...Option) *oracleRun {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	scores, err := filepath.Abs(scoresPath)
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "oracle.log")
	t.Setenv(fakeModeEnv, mode)
	t.Setenv(fakeLogEnv, log)
	t.Setenv(fakeScoresEnv, scores)
	o := Oracle{Path: exe, Nodes: 1000, RecheckNodes: fakeDeepNodes, Hash: 256, Jobs: jobs, Options: options}
	return &oracleRun{oracle: o, log: log}
}

func batchInto(t *testing.T, sel Selection, o *Oracle) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out")
	_, err := Batch(context.Background(), sel, o, out)
	return out, err
}
