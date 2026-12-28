package regression

import (
	"slices"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type kind uint8

const (
	bestMove kind = iota
	avoidMove
	kinds
)

var (
	kindOpcodes      = [kinds]string{bestMove: "bm", avoidMove: "am"}
	solvedWhenListed = [kinds]bool{bestMove: true, avoidMove: false}
)

func (k kind) String() string {
	return kindOpcodes[k]
}

type tag uint8

const (
	opening tag = iota
	tactic
	kingSafety
	positional
	passedPawn
	endgame
	fiftyMove
	tags
)

var tagNames = [tags]string{
	opening:    "open",
	tactic:     "tac",
	kingSafety: "ks",
	positional: "pos",
	passedPawn: "pass",
	endgame:    "end",
	fiftyMove:  "fifty",
}

func (t tag) String() string {
	return tagNames[t]
}

type Entry struct {
	id       string
	tag      tag
	kind     kind
	moves    []chess.Move
	position board.Position
}

func (e *Entry) solvedBy(played chess.Move) bool {
	return slices.Contains(e.moves, played) == solvedWhenListed[e.kind]
}
