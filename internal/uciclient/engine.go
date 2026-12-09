package uciclient

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

const (
	maxLineBytes     = 1 << 20
	initialLineBytes = 64 << 10
	stderrTailBytes  = 4 << 10
	exitWait         = 5 * time.Second
)

var (
	ErrNoAnswer  = errors.New("no answer before the context ended")
	ErrExited    = errors.New("engine exited")
	ErrProtocol  = errors.New("engine broke the UCI protocol")
	ErrClosed    = errors.New("engine closed")
	errCloseCall = errors.New("closed by its owner")
	errExitZero  = errors.New("exit status 0")
	errSurvived  = errors.New("engine still running after kill")
)

type Engine struct {
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	lines    chan string
	done     chan struct{}
	exited   chan struct{}
	stderr   tail
	readErr  error
	waitErr  error
	name     string
	options  map[string]valueRule
	closedBy error
}

func Start(ctx context.Context, path string, args ...string) (*Engine, error) {
	e, err := launch(path, args)
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", path, err)
	}
	if err := e.handshake(ctx); err != nil {
		return nil, fmt.Errorf("start %s: %w", path, err)
	}
	return e, nil
}

func launch(path string, args []string) (*Engine, error) {
	cmd := exec.Command(path, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	e := &Engine{
		cmd:     cmd,
		stdin:   stdin,
		lines:   make(chan string),
		done:    make(chan struct{}),
		exited:  make(chan struct{}),
		options: map[string]valueRule{},
	}
	cmd.Stderr = &e.stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go e.read(stdout)
	return e, nil
}

func (e *Engine) read(stdout io.Reader) {
	s := bufio.NewScanner(stdout)
	s.Buffer(make([]byte, 0, initialLineBytes), maxLineBytes)
	for s.Scan() {
		select {
		case e.lines <- s.Text():
		case <-e.done:
		}
	}
	e.readErr = s.Err()
	close(e.lines)
	_, drainErr := io.Copy(io.Discard, stdout)
	e.waitErr = errors.Join(drainErr, e.cmd.Wait())
	close(e.exited)
}

func (e *Engine) Name() string {
	return e.name
}

func (e *Engine) Close(ctx context.Context) error {
	if e.closed() {
		return nil
	}
	e.closedBy = errCloseCall
	close(e.done)
	sendErr := errors.Join(e.write("quit"), e.stdin.Close())
	if err := e.awaitExit(ctx); err != nil {
		return fmt.Errorf("close %s: %w", e.name, errors.Join(err, sendErr))
	}
	if err := errors.Join(sendErr, e.waitErr); err != nil {
		return fmt.Errorf("close %s: %w", e.name, err)
	}
	return nil
}

func (e *Engine) closed() bool {
	return e.closedBy != nil
}

func (e *Engine) usable() error {
	if e.closed() {
		return fmt.Errorf("%w: %w", ErrClosed, e.closedBy)
	}
	return nil
}

func (e *Engine) write(command string) error {
	_, err := io.WriteString(e.stdin, command+"\n")
	return err
}

func (e *Engine) send(command string) error {
	if err := e.write(command); err != nil {
		return e.fail(fmt.Errorf("%w: send %q: %w", ErrExited, command, err))
	}
	return nil
}

func (e *Engine) next(ctx context.Context) (string, error) {
	select {
	case line, ok := <-e.lines:
		if !ok {
			return "", e.lost()
		}
		return line, nil
	case <-ctx.Done():
		return "", e.fail(fmt.Errorf("%w: %w", ErrNoAnswer, ctx.Err()))
	}
}

func (e *Engine) fail(cause error) error {
	e.closedBy = cause
	close(e.done)
	return errors.Join(cause, e.kill())
}

func (e *Engine) lost() error {
	if e.readErr != nil {
		return e.fail(fmt.Errorf("%w: read: %w", ErrProtocol, e.readErr))
	}
	close(e.done)
	ctx, cancel := context.WithTimeout(context.Background(), exitWait)
	defer cancel()
	if err := e.awaitExit(ctx); err != nil {
		e.closedBy = fmt.Errorf("%w: output closed, process still running", ErrExited)
		return errors.Join(e.closedBy, err)
	}
	e.closedBy = fmt.Errorf("%w: %w%s", ErrExited, exitStatus(e.waitErr), e.stderr.suffix())
	return e.closedBy
}

func (e *Engine) awaitExit(ctx context.Context) error {
	select {
	case <-e.exited:
		return nil
	case <-ctx.Done():
	}
	return errors.Join(fmt.Errorf("%w: %w", ErrNoAnswer, ctx.Err()), e.kill())
}

func (e *Engine) kill() error {
	killErr := e.cmd.Process.Kill()
	timer := time.NewTimer(exitWait)
	defer timer.Stop()
	select {
	case <-e.exited:
		return nil
	case <-timer.C:
		return errors.Join(errSurvived, killErr)
	}
}

func exitStatus(waitErr error) error {
	if waitErr == nil {
		return errExitZero
	}
	return waitErr
}

type tail struct {
	data []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if over := len(t.data) - stderrTailBytes; over > 0 {
		t.data = t.data[over:]
	}
	return len(p), nil
}

func (t *tail) suffix() string {
	if len(t.data) == 0 {
		return ""
	}
	return fmt.Sprintf("; stderr: %q", t.data)
}
