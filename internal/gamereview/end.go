package gamereview

import (
	"fmt"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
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
	endSeparator    = ","
	fiftyMovePlies  = 100
	threefoldCount  = 3
	positionFields  = 4
	clocksReset     = " 0 1"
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
	repetitions  int
	insufficient bool
}

type ruleSet uint8

const (
	ruleMate ruleSet = 1 << iota
	ruleStalemate
	ruleThreefold
	ruleFifty
	ruleInsufficient
)

const drawRules = ruleStalemate | ruleThreefold | ruleFifty | ruleInsufficient

type ruleEnd struct {
	rule  ruleSet
	name  string
	holds func(*finalState) bool
}

var ruleEnds = []ruleEnd{
	{ruleMate, endMate, func(s *finalState) bool { return s.legal == 0 && s.inCheck }},
	{ruleStalemate, endStalemate, func(s *finalState) bool { return s.legal == 0 && !s.inCheck }},
	{ruleThreefold, endThreefold, func(s *finalState) bool { return s.repetitions >= threefoldCount }},
	{ruleFifty, endFifty, func(s *finalState) bool { return s.halfmove >= fiftyMovePlies }},
	{ruleInsufficient, endInsufficient, func(s *finalState) bool { return s.insufficient }},
}

var outcomeRules = [numOutcomes]ruleSet{whiteWon: ruleMate, blackWon: ruleMate, drawn: drawRules}

func parseOutcome(result string) (outcome, error) {
	o, ok := outcomes[result]
	if !ok {
		return 0, fmt.Errorf("%w %q", errResult, result)
	}
	return o, nil
}

func finalStateOf(r *replay) (finalState, error) {
	fen := r.final.FEN()
	halfmove, err := fenNumber(fen, halfmoveField)
	if err != nil {
		return finalState{}, err
	}
	key := positionKey(fen)
	reset, err := board.ParseFEN(key + clocksReset)
	if err != nil {
		return finalState{}, fmt.Errorf("final position: %w", err)
	}
	return finalState{
		legal:        legalMoves(&r.final),
		inCheck:      r.final.InCheck(),
		halfmove:     halfmove,
		repetitions:  occurrences(r.moves, key),
		insufficient: reset.IsDraw(0),
	}, nil
}

func positionKey(fen string) string {
	return strings.Join(strings.Fields(fen)[:positionFields], " ")
}

func occurrences(moves []move, key string) int {
	n := 1
	for i := range moves {
		if positionKey(moves[i].fen) == key {
			n++
		}
	}
	return n
}

func endRules(s *finalState, o outcome) ruleSet {
	var held ruleSet
	for _, e := range ruleEnds {
		if e.holds(s) {
			held |= e.rule
		}
	}
	return held & outcomeRules[o]
}

func gameEnd(rules ruleSet, o outcome, termination string) string {
	if rules != 0 {
		return ruleNames(rules)
	}
	if ends, ok := terminationEnds[termination]; ok {
		return ends[o]
	}
	return endOther
}

func ruleNames(rules ruleSet) string {
	names := make([]string, 0, len(ruleEnds))
	for _, e := range ruleEnds {
		if rules&e.rule != 0 {
			names = append(names, e.name)
		}
	}
	return strings.Join(names, endSeparator)
}
