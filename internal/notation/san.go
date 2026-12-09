package notation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	sanPieceLetters = "PNBRQK"
	kingsideCastle  = "O-O"
	queensideCastle = "O-O-O"
	captureMark     = "x"
	promotionMark   = "="
	checkMark       = "+"
	mateMark        = "#"
	sanSuffixes     = "+#!?"
)

var ErrNoSuchMove = errors.New("no legal move has this SAN")

func SAN(p *board.Position, m chess.Move) string {
	var list board.MoveList
	p.GenerateLegal(&list)
	return sanBody(p, m, list.Moves()) + checkSuffix(p, m)
}

func ParseSAN(p *board.Position, text string) (chess.Move, error) {
	want := strings.TrimRight(text, sanSuffixes)
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if sanBody(p, m, list.Moves()) == want {
			return m, nil
		}
	}
	return 0, fmt.Errorf("san %q: %w", text, ErrNoSuchMove)
}

func sanBody(p *board.Position, m chess.Move, legal []chess.Move) string {
	if m.Kind() == chess.Castling {
		return castleText(m)
	}
	piece := p.PieceOn(m.From()).Type()
	if piece == chess.Pawn {
		return pawnText(p, m)
	}
	return sanPieceLetters[piece:piece+1] + disambiguation(p, m, legal) + captureText(p, m) + m.To().String()
}

func castleText(m chess.Move) string {
	if m.To().File() > m.From().File() {
		return kingsideCastle
	}
	return queensideCastle
}

func pawnText(p *board.Position, m chess.Move) string {
	text := m.To().String()
	if isCapture(p, m) {
		text = fileText(m.From()) + captureMark + text
	}
	if m.Kind() == chess.Promotion {
		promoted := m.Promotion()
		text += promotionMark + sanPieceLetters[promoted:promoted+1]
	}
	return text
}

func captureText(p *board.Position, m chess.Move) string {
	if isCapture(p, m) {
		return captureMark
	}
	return ""
}

func isCapture(p *board.Position, m chess.Move) bool {
	return m.Kind() == chess.EnPassant || p.PieceOn(m.To()) != chess.NoPiece
}

func disambiguation(p *board.Position, m chess.Move, legal []chess.Move) string {
	piece := p.PieceOn(m.From())
	rivals, sameFile, sameRank := 0, false, false
	for _, other := range legal {
		if other.To() != m.To() || other.From() == m.From() || p.PieceOn(other.From()) != piece {
			continue
		}
		rivals++
		sameFile = sameFile || other.From().File() == m.From().File()
		sameRank = sameRank || other.From().Rank() == m.From().Rank()
	}
	switch {
	case rivals == 0:
		return ""
	case !sameFile:
		return fileText(m.From())
	case !sameRank:
		return rankText(m.From())
	default:
		return m.From().String()
	}
}

func fileText(sq chess.Square) string {
	return sq.String()[:1]
}

func rankText(sq chess.Square) string {
	return sq.String()[1:]
}

func checkSuffix(p *board.Position, m chess.Move) string {
	undo := p.Make(m)
	defer p.Unmake(m, undo)
	if !p.InCheck() {
		return ""
	}
	var replies board.MoveList
	p.GenerateLegal(&replies)
	if replies.Len() == 0 {
		return mateMark
	}
	return checkMark
}
