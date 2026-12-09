package uciclient

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	fakeEngineArg = "-uciclient.fake-engine"
	fakeExit      = "exit"
	fakeHang      = 10 * time.Minute
	testTimeout   = 30 * time.Second
	shortTimeout  = 200 * time.Millisecond
)

const handshake = `expect uci
send id name Fake Engine 1.0
send option name Hash type spin default 16 min 1 max 1024
send option name Move Overhead type spin default 10 min 0 max 5000
send uciok
`

const quit = "expect quit\n"

var (
	errFakeStep   = errors.New("unknown fake engine step")
	errEndOfInput = errors.New("end of input")
)

type fake struct {
	in     *bufio.Scanner
	out    io.Writer
	errOut io.Writer
}

type fakeStep func(f *fake, arg string) error

var fakeSteps = map[string]fakeStep{
	"expect": (*fake).expect,
	"send":   (*fake).send,
	"stderr": (*fake).stderr,
	"hang":   (*fake).hang,
}

func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == fakeEngineArg {
		if err := runFake(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "fake engine:", err)
		}
		return
	}
	m.Run()
}

func runFake(scriptPath string) error {
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		return err
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, initialLineBytes), maxLineBytes)
	f := &fake{in: in, out: os.Stdout, errOut: os.Stderr}
	for step := range strings.Lines(string(script)) {
		verb, arg, _ := strings.Cut(strings.TrimRight(step, "\r\n"), " ")
		if verb == fakeExit {
			return nil
		}
		run, ok := fakeSteps[verb]
		if !ok {
			return fmt.Errorf("%w: %q", errFakeStep, verb)
		}
		if err := run(f, arg); err != nil {
			return err
		}
	}
	return nil
}

func (f *fake) expect(want string) error {
	if !f.in.Scan() {
		return fmt.Errorf("expected %q: %w", want, errors.Join(errEndOfInput, f.in.Err()))
	}
	if got := f.in.Text(); got != want {
		return fmt.Errorf("expected %q, got %q", want, got)
	}
	return nil
}

func (f *fake) send(line string) error {
	_, err := fmt.Fprintln(f.out, line)
	return err
}

func (f *fake) stderr(line string) error {
	_, err := fmt.Fprintln(f.errOut, line)
	return err
}

func (*fake) hang(string) error {
	time.Sleep(fakeHang)
	return nil
}

func scriptFile(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testBinary(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

func startFake(ctx context.Context, t *testing.T, script string) (*Engine, error) {
	t.Helper()
	return Start(ctx, testBinary(t), fakeEngineArg, scriptFile(t, script))
}

func newFake(t *testing.T, script string) *Engine {
	t.Helper()
	e, err := startFake(testContext(t), t, script)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
		defer cancel()
		if err := e.Close(ctx); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return e
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	t.Cleanup(cancel)
	return ctx
}

func shortContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), shortTimeout)
	t.Cleanup(cancel)
	return ctx
}
