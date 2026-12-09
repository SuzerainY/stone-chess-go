package gamereview

import (
	"fmt"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

type outcome uint8

const (
	whiteWon outcome = iota
	blackWon
	drawn
	unfinished
	numOutcomes
)

const (
	endMate         = "mate"
	endStalemate    = "stalemate"
	endInsufficient = "insufficient"
	endThreefold    = "threefold"
	endFifty        = "fifty"
	endResign       = "resign"
	endAgreement    = "agreement"
	endTimeout      = "timeout"
	endAbandoned    = "abandoned"
	endInfraction   = "infraction"
	endUnterminated = "unterminated"
	endUnfinished   = "unfinished"
	endOther        = "other"
	fiftyMovePlies  = 100
	resultWin       = "win"
	resultDraw      = "draw"
	resultLoss      = "loss"
)

var outcomes = map[string]outcome{"1-0": whiteWon, "0-1": blackWon, "1/2-1/2": drawn, "*": unfinished}

var stoneResults = [numOutcomes][chess.NumColors + 1]string{
	whiteWon:   {chess.White: resultWin, chess.Black: resultLoss},
	blackWon:   {chess.White: resultLoss, chess.Black: resultWin},
	drawn:      {chess.White: resultDraw, chess.Black: resultDraw},
	unfinished: {chess.White: endUnfinished, chess.Black: endUnfinished},
}

var terminationEnds = map[string][numOutcomes]string{
	"Normal":       {whiteWon: endResign, blackWon: endResign, drawn: endAgreement, unfinished: endUnfinished},
	"Time forfeit": {whiteWon: endTimeout, blackWon: endTimeout, drawn: endTimeout, unfinished: endTimeout},
	"Abandoned":    {whiteWon: endAbandoned, blackWon: endAbandoned, drawn: endAbandoned, unfinished: endAbandoned},
	"Rules infraction": {
		whiteWon: endInfraction, blackWon: endInfraction, drawn: endInfraction, unfinished: endInfraction,
	},
	"Unterminated": {
		whiteWon: endUnterminated, blackWon: endUnterminated, drawn: endUnterminated, unfinished: endUnterminated,
	},
}

type finalState struct {
	legal        int
	inCheck      bool
	halfmove     int
	drawByRule   bool
	insufficient bool
}

type ruleEnd struct {
	name string
	test func(*finalState) bool
}

var decisiveRules = []ruleEnd{{endMate, func(s *finalState) bool { return s.legal == 0 && s.inCheck }}}

var drawRules = []ruleEnd{
	{endStalemate, func(s *finalState) bool { return s.legal == 0 && !s.inCheck }},
	{endInsufficient, func(s *finalState) bool { return s.insufficient && s.halfmove < fiftyMovePlies }},
	{endFifty, func(s *finalState) bool { return s.halfmove >= fiftyMovePlies }},
	{endThreefold, func(s *finalState) bool { return s.drawByRule }},
}

var rulesByOutcome = [numOutcomes][]ruleEnd{whiteWon: decisiveRules, blackWon: decisiveRules, drawn: drawRules}

func parseOutcome(result string) (outcome, error) {
	o, ok := outcomes[result]
	if !ok {
		return 0, fmt.Errorf("%w %q", errResult, result)
	}
	return o, nil
}

func finalStateOf(p *board.Position) (finalState, error) {
	fen := p.FEN()
	halfmove, err := fenNumber(fen, halfmoveField)
	if err != nil {
		return finalState{}, err
	}
	fresh, err := board.ParseFEN(fen)
	if err != nil {
		return finalState{}, fmt.Errorf("final position: %w", err)
	}
	return finalState{
		legal:        legalMoves(p),
		inCheck:      p.InCheck(),
		halfmove:     halfmove,
		drawByRule:   p.IsDraw(0),
		insufficient: fresh.IsDraw(0),
	}, nil
}

func gameEnd(s *finalState, o outcome, termination string) string {
	for _, rule := range rulesByOutcome[o] {
		if rule.test(s) {
			return rule.name
		}
	}
	if ends, ok := terminationEnds[termination]; ok {
		return ends[o]
	}
	return endOther
}
