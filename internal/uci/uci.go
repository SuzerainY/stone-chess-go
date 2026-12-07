package uci

import (
	"bufio"
	"errors"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const maxLineBytes = 1 << 20

type Engine struct {
	in   *bufio.Scanner
	out  io.Writer
	pos  board.Position
	quit bool
	err  error
}

func New(r io.Reader, w io.Writer) *Engine {
	in := bufio.NewScanner(r)
	in.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxLineBytes)
	return &Engine{in: in, out: w, pos: board.StartPosition()}
}

func (e *Engine) Run() error {
	for !e.quit && e.err == nil && e.in.Scan() {
		e.handle(e.in.Text())
	}
	return errors.Join(e.err, e.in.Err())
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
		e.send("id name "+version.Full(), "id author "+version.Author, "uciok")
	case "isready":
		e.send("readyok")
	case "ucinewgame":
		e.pos = board.StartPosition()
	case "position":
		e.setPosition(args)
	case "go":
		e.send("bestmove 0000")
	case "bench":
		e.send(bench.Run().String())
	case "quit":
		e.quit = true
	}
}

func (e *Engine) send(lines ...string) {
	_, e.err = io.WriteString(e.out, strings.Join(lines, "\n")+"\n")
}
