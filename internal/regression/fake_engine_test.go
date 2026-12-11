package regression

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeScriptEnv = "REGRESSION_FAKE_ENGINE_SCRIPT"

const fakeHandshake = `expect uci
send id name Fake Stone
send uciok
`

var errFakeExpect = errors.New("fake engine read an unexpected line")

func TestMain(m *testing.M) {
	if script := os.Getenv(fakeScriptEnv); script != "" {
		if err := runFake(script, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "fake engine:", err)
		}
		return
	}
	m.Run()
}

func runFake(scriptPath string, stdin io.Reader, stdout io.Writer) error {
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		return err
	}
	in := bufio.NewScanner(stdin)
	for step := range strings.Lines(string(script)) {
		verb, arg, _ := strings.Cut(strings.TrimRight(step, "\r\n"), " ")
		if verb == "send" {
			if _, err := fmt.Fprintln(stdout, arg); err != nil {
				return err
			}
			continue
		}
		if !in.Scan() || in.Text() != arg {
			return fmt.Errorf("%w: %q, want %q", errFakeExpect, in.Text(), arg)
		}
	}
	return nil
}

func useFakeEngine(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script.txt")
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeScriptEnv, path)
	return os.Args[0]
}

func fakeSearch(fen, bestmove string) string {
	return fakeSearchSending(fen, bestmove, "send info depth 1 score cp 10 nodes 20 pv "+bestmove+"\n")
}

func fakeSearchSending(fen, bestmove, info string) string {
	return "expect ucinewgame\nexpect isready\nsend readyok\n" +
		"expect position fen " + fen + "\nexpect go nodes 5000000\n" +
		info + "send bestmove " + bestmove + "\n"
}
