package positiontypes

import (
	"errors"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
)

const (
	castlingField = 2
	noCastling    = "-"
	NotCovered    = "not covered: the side to move is in check"
)

type Answer struct {
	FEN        string
	Err        error
	NotCovered bool
	Types      Set
	Proofs     []Proof
}

func withoutCastling(fen string) string {
	fields := strings.Fields(fen)
	if len(fields) > castlingField {
		fields[castlingField] = noCastling
	}
	return strings.Join(fields, " ")
}

func parseReason(err error) error {
	return errors.Unwrap(err)
}

func (tg *Tagger) Answer(fen string, prove bool) Answer {
	a := Answer{FEN: fen}
	p, err := board.ParseFEN(withoutCastling(fen))
	switch {
	case err != nil:
		a.Err = parseReason(err)
	case p.InCheck():
		a.NotCovered = true
	case prove:
		a.Types, a.Proofs = tg.Prove(&p)
	default:
		a.Types = tg.Of(&p)
	}
	return a
}
