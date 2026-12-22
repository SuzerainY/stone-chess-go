package texel

import (
	"errors"
	"fmt"
	"strings"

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
		{
			"a knight on e1 that ...e6 leaves free beats one that ...e4 cages",
			"r4rk1/pp1bq1pp/2n1p3/3p1p2/3P4/4P3/PPPQB1PP/R3NRK1 w - - 0 14",
			"r4rk1/pp1bq1pp/2n5/3p1p2/3Pp3/4P3/PPPQB1PP/R3NRK1 w - - 0 14",
		},
		{
			"a knight on d1 that ...d6 leaves free beats one that ...d4 cages",
			"1kr4r/pp1qb1pp/3p1n2/2p1p3/4P3/3P4/PP1BQPPP/1KRN3R w - - 0 14",
			"1kr4r/pp1qb1pp/5n2/2p1p3/3pP3/3P4/PP1BQPPP/1KRN3R w - - 0 14",
		},
	}
	kingSafetyPairs = [...]truthPair{
		{
			"an attack on the castled king beats the same pieces placed quietly",
			"5rk1/pp1bqppp/n1p1p3/3p2N1/3P4/2PQP2R/PPB2PPP/6K1 b - - 0 20",
			"5rk1/pp1bqppp/n1p1p3/3p4/3P4/1QP1P3/PP1NBPPP/2R3K1 b - - 0 20",
		},
		{
			"an attack on the long-castled king beats the same pieces placed quietly",
			"1kr5/pppqb1pp/3p1p1n/1N2p3/4P3/R2PQP2/PPP2BPP/1K6 b - - 0 20",
			"1kr5/pppqb1pp/3p1p1n/4p3/4P3/3P1PQ1/PPPBN1PP/1K3R2 b - - 0 20",
		},
		{
			"an intact g-pawn beats one on g4 in front of the castled king",
			"1kbr3r/ppqn1ppp/2pbp3/3p4/3P4/2PBPN2/PP1NQPPP/R4RK1 w - - 0 14",
			"1kbr3r/ppqn1ppp/2pbp3/3p4/3P2P1/2PBPN2/PP1NQP1P/R4RK1 w - - 0 14",
		},
		{
			"exf3 beats gxf3 in front of the castled king",
			"1k1r2r1/ppqn1ppp/2pbp3/3p4/3P4/2PB1P2/PPQN1PPP/R3R1K1 w - - 0 15",
			"1k1r2r1/ppqn1ppp/2pbp3/3p4/3P4/2PB1P2/PPQNPP1P/R3R1K1 w - - 0 15",
		},
		{
			"an intact b-pawn beats one on b4 in front of the long-castled king",
			"r3rbk1/ppp1nqpp/3pbp2/4p3/4P3/2NPBP2/PPPQN1PP/1KR4R w - - 0 14",
			"r3rbk1/ppp1nqpp/3pbp2/4p3/1P2P3/2NPBP2/P1PQN1PP/1KR4R w - - 0 14",
		},
		{
			"dxc3 beats bxc3 in front of the long-castled king",
			"1r2r1k1/ppp1nqpp/3pbp2/4p3/4P3/2P1BP2/PPP1NQPP/1K1R3R w - - 0 15",
			"1r2r1k1/ppp1nqpp/3pbp2/4p3/4P3/2P1BP2/P1PPNQPP/1K1R3R w - - 0 15",
		},
	}
	pawnStructurePairs = [...]truthPair{
		{
			"...e5 leaving d6 backward beats d6 beside e6",
			"3r2k1/pp3ppp/2np4/4p3/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
			"3r2k1/pp3ppp/2npp3/8/2P1P3/2N5/PP3PPP/3R2K1 w - - 0 25",
		},
		{
			"...d5 leaving e6 backward beats e6 beside d6",
			"1k2r3/ppp3pp/4pn2/3p4/3P1P2/5N2/PPP3PP/1K2R3 w - - 0 25",
			"1k2r3/ppp3pp/3ppn2/8/3P1P2/5N2/PPP3PP/1K2R3 w - - 0 25",
		},
		{
			"connected a- and b-pawns beat isolated a- and c-pawns",
			"3rk3/pp3ppp/8/8/8/8/PP3PPP/3RK3 w - - 0 30",
			"3rk3/pp3ppp/8/8/8/8/P1P2PPP/3RK3 w - - 0 30",
		},
		{
			"connected g- and h-pawns beat isolated f- and h-pawns",
			"3kr3/ppp3pp/8/8/8/8/PPP3PP/3KR3 w - - 0 30",
			"3kr3/ppp3pp/8/8/8/8/PPP2P1P/3KR3 w - - 0 30",
		},
	}
	informationPairs = [...]truthPair{
		{
			"a rook lift that ...f5 refutes, kingside",
			"5rk1/pp1bqppp/n1p1p3/3p4/3P4/2PQPN2/PPB2PPP/2R3K1 b - - 0 20",
			"5rk1/pp1bqppp/n1p1p3/3p4/3P4/2PQPN1R/PPB2PPP/6K1 b - - 0 20",
		},
		{
			"the same, queenside",
			"1kr5/pppqb1pp/3p1p1n/4p3/4P3/2NPQP2/PPP2BPP/1K3R2 b - - 0 20",
			"1kr5/pppqb1pp/3p1p1n/4p3/4P3/R1NPQP2/PPP2BPP/1K6 b - - 0 20",
		},
		{
			"a c-pawn on c3 beats doubled b-pawns, queenside pawn ending",
			"8/pp3kpp/2p5/8/8/2P5/PP3KPP/8 w - - 0 30",
			"8/pp3kpp/2p5/8/8/1P6/PP3KPP/8 w - - 0 30",
		},
		{
			"an f-pawn on f3 beats doubled g-pawns, kingside pawn ending",
			"8/ppk3pp/5p2/8/8/5P2/PPK3PP/8 w - - 0 30",
			"8/ppk3pp/5p2/8/8/6P1/PPK3PP/8 w - - 0 30",
		},
		{
			"a rook on the half-open c-file beats one on h1",
			"r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/2R3K1 w - - 0 25",
			"r5k1/pp3ppp/2p5/8/8/4P3/PP3PPP/6KR w - - 0 25",
		},
		{
			"a rook on the half-open f-file beats one on a1",
			"1k5r/ppp3pp/5p2/8/8/3P4/PPP3PP/1K3R2 w - - 0 25",
			"1k5r/ppp3pp/5p2/8/8/3P4/PPP3PP/RK6 w - - 0 25",
		},
	}
)

func passesTruthPairs(in *checkInput) (bool, error) {
	return passesPairs(truthPairs[:], in.fitted)
}

func passesPawnStructurePairs(in *checkInput) (bool, error) {
	return passesPairs(pawnStructurePairs[:], in.fitted)
}

func passesKingSafetyPairs(in *checkInput) (bool, error) {
	return passesPairs(kingSafetyPairs[:], in.fitted)
}

func passesPairs(pairs []truthPair, w *eval.Weights) (bool, error) {
	for i := range pairs {
		m, err := pairs[i].margin(w)
		if err != nil || m <= 0 {
			return false, err
		}
	}
	return true, nil
}

func (pair *truthPair) margin(w *eval.Weights) (int, error) {
	better, err := whiteScore(pair.better, w)
	if err != nil {
		return 0, err
	}
	worse, err := whiteScore(pair.worse, w)
	return better - worse, err
}

func InformationMargins(w *eval.Weights) (string, error) {
	var b strings.Builder
	for i := range informationPairs {
		m, err := informationPairs[i].margin(w)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "information: %s, margin %d\n", informationPairs[i].name, m)
	}
	return b.String(), nil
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
