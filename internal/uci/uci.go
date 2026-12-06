package uci

import (
	"bufio"
	"errors"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const maxLineBytes = 1 << 20

type Engine struct {
	in       *bufio.Scanner
	out      io.Writer
	position string
	quit     bool
	err      error
}

func New(r io.Reader, w io.Writer) *Engine {
	in := bufio.NewScanner(r)
	in.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxLineBytes)
	return &Engine{in: in, out: w}
}

func (e *Engine) Run() error {
	for !e.quit && e.err == nil && e.in.Scan() {
		e.handle(e.in.Text())
	}
	return errors.Join(e.err, e.in.Err())
}

func (e *Engine) handle(line string) {
	name, args, _ := strings.Cut(strings.TrimSpace(line), " ")
	switch name {
	case "uci":
		e.send("id name "+version.Full(), "id author "+version.Author, "uciok")
	case "isready":
		e.send("readyok")
	case "ucinewgame":
		e.position = ""
	case "position":
		e.position = strings.Join(strings.Fields(args), " ")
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
