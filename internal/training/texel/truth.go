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
		{
			"a free bishop on a7 beats one caged by b6",
			"r5k1/Bpp2pp1/7p/8/8/8/1PP2PPP/3R2K1 w - - 0 25",
			"r5k1/B1p2pp1/1p5p/8/8/8/1PP2PPP/3R2K1 w - - 0 25",
		},
		{
			"a free bishop on h7 beats one caged by g6",
			"1k5r/1pp2ppB/p7/8/8/8/PPP2PP1/1K2R3 w - - 0 25",
			"1k5r/1pp2p1B/p5p1/8/8/8/PPP2PP1/1K2R3 w - - 0 25",
		},
		{
			"a rook on the open d-file beats one behind its d-pawn",
			"r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/3R2K1 w - - 0 25",
			"r5k1/pp3ppp/2p5/8/8/3P4/PP3PPP/3R2K1 w - - 0 25",
		},
		{
			"a rook on the open e-file beats one behind its e-pawn",
			"1k5r/ppp3pp/5p2/8/8/3P4/PPP3PP/1K2R3 w - - 0 25",
			"1k5r/ppp3pp/5p2/8/8/4P3/PPP3PP/1K2R3 w - - 0 25",
		},
		{
			"rooks doubled on the open d-file beat a rook buried on h1",
			"r4rk1/pp3ppp/2p5/8/8/4P3/PP1R1PPP/3R2K1 w - - 0 25",
			"r4rk1/pp3ppp/2p5/8/8/4P3/PP3PPP/3R2KR w - - 0 25",
		},
		{
			"rooks doubled on the open e-file beat a rook buried on a1",
			"1kr4r/ppp3pp/5p2/8/8/3P4/PPP1R1PP/1K2R3 w - - 0 25",
			"1kr4r/ppp3pp/5p2/8/8/3P4/PPP3PP/RK2R3 w - - 0 25",
		},
		{
			"a knight on the e5 outpost beats one on h3",
			"r5k1/pp4bp/4p1p1/3pN3/3P4/8/PP3PPP/2R3K1 w - - 0 25",
			"r5k1/pp4bp/4p1p1/3p4/3P4/7N/PP3PPP/2R3K1 w - - 0 25",
		},
		{
			"a knight on the d5 outpost beats one on a3",
			"1k5r/pb4pp/1p1p4/3Np3/4P3/8/PPP3PP/1K3R2 w - - 0 25",
			"1k5r/pb4pp/1p1p4/4p3/4P3/N7/PPP3PP/1K3R2 w - - 0 25",
		},
	}
)

func passesTruthPairs(in *checkInput) (bool, error) {
	for _, pair := range &truthPairs {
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
