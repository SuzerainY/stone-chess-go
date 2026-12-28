package main

import (
	"bufio"
	"errors"
	"io"
	"math/bits"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uci"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const (
	maxLineBytes = 1 << 20
	name         = "Stone random mover"
	nullMove     = "0000"
)

type mover struct {
	in    *bufio.Scanner
	out   io.Writer
	pos   board.Position
	moves board.MoveList
	seed  uint64
	rng   chess.SplitMix
	quit  bool
	err   error
}

func newMover(r io.Reader, w io.Writer, seed uint64) *mover {
	in := bufio.NewScanner(r)
	in.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxLineBytes)
	return &mover{in: in, out: w, pos: board.StartPosition(), seed: seed, rng: chess.SplitMix(seed)}
}

func (m *mover) run() error {
	for !m.quit && m.err == nil && m.in.Scan() {
		m.handle(m.in.Text())
	}
	return errors.Join(m.err, m.in.Err())
}

func (m *mover) handle(line string) {
	tokens := strings.Fields(line)
	if len(tokens) == 0 {
		return
	}
	m.dispatch(tokens[0], tokens[1:])
}

func (m *mover) dispatch(command string, args []string) {
	switch command {
	case "uci":
		m.send("id name "+name, "id author "+version.Author,
			"info string seed "+strconv.FormatUint(m.seed, 10), "uciok")
	case "isready":
		m.send("readyok")
	case "ucinewgame":
		m.pos = board.StartPosition()
	case "position":
		m.setPosition(args)
	case "go":
		m.send("bestmove " + m.choose())
	case "quit":
		m.quit = true
	}
}

func (m *mover) setPosition(args []string) {
	p, err := uci.ParsePosition(args)
	if err != nil {
		m.send("info string position rejected: " + err.Error())
		return
	}
	m.pos = p
}

func (m *mover) choose() string {
	m.pos.GenerateLegal(&m.moves)
	moves := m.moves.Moves()
	if len(moves) == 0 {
		return nullMove
	}
	pick, _ := bits.Mul64(m.rng.Next(), uint64(len(moves)))
	return moves[pick].String()
}

func (m *mover) send(lines ...string) {
	_, m.err = io.WriteString(m.out, strings.Join(lines, "\n")+"\n")
}
