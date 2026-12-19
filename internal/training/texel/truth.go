package texel

import (
	"errors"
	"fmt"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
	"github.com/SuzerainY/stone-chess-go/internal/eval"
)

const (
	castledKingside  = "r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NP1N2/PPP2PPP/R1BQ1RK1 w - - 0 7"
	castledQueenside = "r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NPBN2/PPPQ1PPP/2KR3R w - - 0 9"
	kingOnD1         = "r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NPBN2/PPPQ1PPP/R2K3R w - - 0 9"
)

type truthPair struct {
	name, better, worse string
}

var (
	errUntraced = errors.New("the mop-up scores it, so the weights cannot")
	whiteSign   = [chess.NumColors]int{chess.White: 1, chess.Black: -1}
	truthPairs  = [...]truthPair{
		{
			"castled beats a king stuck on f1", castledKingside,
			"r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NP1N2/PPP2PPP/R1BQ1K1R w - - 0 7",
		},
		{"castled long beats a king stuck on d1", castledQueenside, kingOnD1},
		{
			"castled beats a king on e1 with no rights", castledKingside,
			"r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NP1N2/PPP2PPP/R1BQK2R w - - 0 7",
		},
		{
			"castled long beats a king on e1 with no rights", castledQueenside,
			"r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NPBN2/PPPQ1PPP/R3K2R w - - 0 9",
		},
		{
			"a king on b1 beats a king on d1",
			"r1bq1rk1/ppppbppp/2n2n2/4p3/2B1P3/2NPBN2/PPPQ1PPP/1K1R3R w - - 0 9", kingOnD1,
		},
		{
			"a central king beats a corner king, kingside",
			"8/pp3ppp/4k3/8/8/4K3/PP3PPP/8 w - - 0 40", "8/pp3ppp/4k3/8/8/8/PP3PPP/7K w - - 0 40",
		},
		{
			"a central king beats a corner king, queenside",
			"8/ppp3pp/3k4/8/8/3K4/PPP3PP/8 w - - 0 40", "8/ppp3pp/3k4/8/8/8/PPP3PP/K7 w - - 0 40",
		},
		{
			"a knight on f3 beats one on h3",
			"rnbqkbnr/pppp1ppp/8/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R b KQkq - 1 2",
			"rnbqkbnr/pppp1ppp/8/4p3/4P3/7N/PPPP1PPP/RNBQKB1R b KQkq - 1 2",
		},
		{
			"a knight on c3 beats one on a3",
			"rnbqkbnr/pppp1ppp/8/4p3/4P3/2N5/PPPP1PPP/R1BQKBNR b KQkq - 1 2",
			"rnbqkbnr/pppp1ppp/8/4p3/4P3/N7/PPPP1PPP/R1BQKBNR b KQkq - 1 2",
		},
	}
)

func passesTruthPairs(in *checkInput) (bool, error) {
	for _, pair := range truthPairs {
		better, err := whiteScore(pair.better, in.fitted)
		if err != nil {
			return false, err
		}
		worse, err := whiteScore(pair.worse, in.fitted)
		if err != nil {
			return false, err
		}
		if better <= worse {
			return false, nil
		}
	}
	return true, nil
}

func whiteScore(fen string, w *eval.Weights) (int, error) {
	p, err := board.ParseFEN(fen)
	if err != nil {
		return 0, err
	}
	t, ok := eval.TraceOf(&p)
	if !ok {
		return 0, fmt.Errorf("%q: %w", fen, errUntraced)
	}
	return t.Evaluate(w) * whiteSign[p.Side()], nil
}
