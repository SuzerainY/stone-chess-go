package selfplay

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/startkinds"
)

type Result uint8

const (
	WhiteWins Result = iota
	BlackWins
	Drawn
	NoResult
	numResults
)

var resultTexts = [numResults]string{"1-0", "0-1", "1/2-1/2", "*"}

func (r Result) String() string {
	return resultTexts[r]
}

type Ending uint8

const (
	Checkmate Ending = iota
	Stalemate
	Repetition
	FiftyMoves
	Material
	PlyCap
	NumEndings
)

var endingTexts = [NumEndings]string{"checkmate", "stalemate", "repetition", "fifty-moves", "material", "ply-cap"}

func (e Ending) String() string {
	return endingTexts[e]
}

var (
	noMoveEndings = [2]Ending{Stalemate, Checkmate}
	endingResults = [NumEndings][chess.NumColors]Result{
		Checkmate:  {chess.White: BlackWins, chess.Black: WhiteWins},
		Stalemate:  {Drawn, Drawn},
		Repetition: {Drawn, Drawn},
		FiftyMoves: {Drawn, Drawn},
		Material:   {Drawn, Drawn},
		PlyCap:     {NoResult, NoResult},
	}
)

type Game struct {
	Number uint64
	Kind   startkinds.Kind
	Fork   int
	Starts int
	Moves  []chess.Move
	Labels []Label
	Ending Ending
}

type Label struct {
	Score      int
	Depth      int
	Cut        bool
	Repetition bool
}

func (g *Game) Prefix() int {
	return len(g.Moves) - len(g.Labels)
}

func (g *Game) Result() Result {
	return endingResults[g.Ending][sideToMoveAfter(len(g.Moves))]
}

func sideToMoveAfter(plies int) chess.Color {
	return chess.Color(plies % chess.NumColors)
}

func endingOf(p *board.Position) (Ending, bool) {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	switch {
	case legal.Len() == 0:
		return noMoveEndings[indicator(p.InCheck())], true
	case !p.IsDraw(0):
		return PlyCap, false
	case p.Halfmove() >= board.FiftyMovePlies:
		return FiftyMoves, true
	case p.Repeated():
		return Repetition, true
	default:
		return Material, true
	}
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
