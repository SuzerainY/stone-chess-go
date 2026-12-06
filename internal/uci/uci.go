// Package uci implements the Universal Chess Interface protocol loop.
//
// This is the Roadmap Phase 0 skeleton: it handles the handshake and the
// command set, but has no board or search yet, so "go" answers with the
// UCI null move "0000".
package uci

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

// Engine reads UCI commands and writes responses.
type Engine struct {
	in  *bufio.Scanner
	out *bufio.Writer

	// position holds the arguments of the last "position" command until
	// the engine can parse them (Roadmap Phase 1).
	position string
}

// New returns an Engine that reads commands from r and writes to w.
func New(r io.Reader, w io.Writer) *Engine {
	in := bufio.NewScanner(r)
	// "position startpos moves ..." grows with the game; allow long lines.
	in.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	return &Engine{in: in, out: bufio.NewWriter(w)}
}

// Run processes commands until "quit" or end of input.
func (e *Engine) Run() error {
	for e.in.Scan() {
		if !e.handle(e.in.Text()) {
			break
		}
	}
	return e.in.Err()
}

// handle processes one command line and reports whether to keep running.
// Unknown commands are ignored, as the UCI specification requires.
func (e *Engine) handle(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return true
	}
	cmd, args := fields[0], fields[1:]

	switch cmd {
	case "uci":
		e.send("id name " + version.Full())
		e.send("id author " + version.Author)
		e.send("uciok")
	case "isready":
		e.send("readyok")
	case "ucinewgame":
		e.position = ""
	case "position":
		e.position = strings.Join(args, " ")
	case "go":
		e.send("bestmove 0000")
	case "stop", "setoption", "ponderhit":
		// Nothing to stop or configure yet.
	case "bench":
		bench.Write(e.out, bench.Run())
		e.flush()
	case "quit":
		return false
	}
	return true
}

func (e *Engine) send(s string) {
	fmt.Fprintln(e.out, s)
	e.flush()
}

func (e *Engine) flush() {
	// A failed write means the GUI has gone; the read loop will end too.
	_ = e.out.Flush()
}
