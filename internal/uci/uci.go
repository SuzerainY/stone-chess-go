package uci

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const maxLineBytes = 1 << 20

type Engine struct {
	in       *bufio.Scanner
	now      func() time.Time
	pos      board.Position
	overhead time.Duration
	searcher *search.Searcher
	running  *searchRun
	quit     bool

	outMu sync.Mutex
	out   io.Writer
	err   error
}

func New(r io.Reader, w io.Writer) *Engine {
	return newEngineWithClock(r, w, time.Now)
}

func newEngineWithClock(r io.Reader, w io.Writer, now func() time.Time) *Engine {
	in := bufio.NewScanner(r)
	in.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxLineBytes)
	e := &Engine{in: in, out: w, now: now, pos: board.StartPosition(), overhead: defaultOverhead}
	e.searcher = search.NewSearcher(e.report, now)
	return e
}

func (e *Engine) Run() error {
	for !e.quit && e.healthy() && e.in.Scan() {
		e.handle(e.in.Text())
	}
	e.finishSearch()
	return errors.Join(e.writeErr(), e.in.Err())
}

func (e *Engine) handle(line string) {
	tokens := strings.Fields(line)
	if len(tokens) == 0 {
		return
	}
	e.dispatch(tokens[0], tokens[1:])
}

func (e *Engine) dispatch(name string, args []string) {
	switch name {
	case "uci":
		e.send("id name "+version.Full(), "id author "+version.Author, overheadOption, "uciok")
	case "isready":
		e.send("readyok")
	case "ucinewgame":
		e.finishSearch()
		e.pos = board.StartPosition()
	case "setoption":
		e.finishSearch()
		e.setOption(args)
	case "position":
		e.finishSearch()
		e.setPosition(args)
	case "go":
		e.goCommand(args)
	case "stop":
		e.stopSearch()
	case "bench":
		e.finishSearch()
		e.bench()
	case "quit":
		e.finishSearch()
		e.quit = true
	}
}

func (e *Engine) bench() {
	r, err := bench.Run()
	if err != nil {
		e.send("info string bench failed: " + err.Error())
		return
	}
	e.send(r.String())
}

func (e *Engine) send(lines ...string) {
	e.outMu.Lock()
	defer e.outMu.Unlock()
	if e.err == nil {
		_, e.err = io.WriteString(e.out, strings.Join(lines, "\n")+"\n")
	}
}

func (e *Engine) writeErr() error {
	e.outMu.Lock()
	defer e.outMu.Unlock()
	return e.err
}

func (e *Engine) healthy() bool {
	return e.writeErr() == nil
}
