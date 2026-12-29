package gamereview

import (
	"errors"
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const oraclePVPlies = 8

var errOracleMove = errors.New("oracle move is not legal")

type oracleEval struct {
	score score
	depth int
	best  string
	pv    string
}

func readResult(fen string, result *uciclient.Result) (oracleEval, error) {
	if len(result.Lines) == 0 {
		return oracleEval{}, errNoScore
	}
	p, err := board.ParseFEN(fen)
	if err != nil {
		return oracleEval{}, fmt.Errorf("position: %w", err)
	}
	if _, ok := legalMove(&p, result.BestMove); !ok {
		return oracleEval{}, fmt.Errorf("%w: bestmove %q", errOracleMove, result.BestMove)
	}
	line := &result.Lines[0]
	pv, err := sanLine(&p, line.PV[:min(len(line.PV), oraclePVPlies)])
	if err != nil {
		return oracleEval{}, err
	}
	return oracleEval{
		score: engineScore(line.Score), depth: line.Depth, best: result.BestMove, pv: pv,
	}, nil
}

func engineScore(s uciclient.Score) score {
	if n, ok := s.Mate(); ok {
		return mateScore(n)
	}
	cp, _ := s.CP()
	return centipawnScore(cp)
}

func sanLine(start *board.Position, moves []string) (string, error) {
	p := *start
	sans := make([]string, 0, len(moves))
	for _, text := range moves {
		m, ok := legalMove(&p, text)
		if !ok {
			return "", fmt.Errorf("%w: pv move %q", errOracleMove, text)
		}
		sans = append(sans, notation.SAN(&p, m))
		p.Make(m)
	}
	return strings.Join(sans, " "), nil
}

func legalMove(p *board.Position, text string) (chess.Move, bool) {
	var list board.MoveList
	p.GenerateLegal(&list)
	for _, m := range list.Moves() {
		if m.String() == text {
			return m, true
		}
	}
	return 0, false
}

func terminal(s *finalState) bool {
	return s.legal == 0 || s.repetitions >= threefoldCount || s.halfmove >= fiftyMovePlies || s.insufficient
}

func ruleScore(s *finalState) score {
	if s.legal == 0 && s.inCheck {
		return score{cp: -scoreClamp, isMate: true}
	}
	return score{}
}
