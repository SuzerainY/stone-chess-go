package labelstats

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	ChecksAhead   = 3
	AheadPlies    = 6
	CheckingMoves = 3
)

type Group uint8

const (
	All Group = iota
	PhaseZero
	Phase0To3
	Phase4To9
	Phase10To17
	Phase18To24
	InCheck
	QueenEnding
	CheckingGame
	ManyChecks
	CheckRich
	NumGroups
)

type groupSet uint16

var (
	groupTexts = [NumGroups]string{
		"all", "phase 0", "phase 0-3", "phase 4-9", "phase 10-17", "phase 18-24",
		"in check", "queen ending", "checking game", "checking moves", "check-rich",
	}
	phaseBands     = phaseBandsByPhase()
	checkRichKinds = groupSet(1<<InCheck | 1<<QueenEnding | 1<<CheckingGame | 1<<ManyChecks)
	minorsAndRooks = [...]chess.Piece{
		chess.WhiteKnight, chess.BlackKnight, chess.WhiteBishop, chess.BlackBishop, chess.WhiteRook, chess.BlackRook,
	}
)

func (g Group) String() string {
	return groupTexts[g]
}

func phaseBandsByPhase() [eval.MaxPhase + 1]Group {
	var bands [eval.MaxPhase + 1]Group
	bounds := [...]struct {
		last int
		band Group
	}{{3, Phase0To3}, {9, Phase4To9}, {17, Phase10To17}, {eval.MaxPhase, Phase18To24}}
	phase := 0
	for _, b := range bounds {
		for ; phase <= b.last; phase++ {
			bands[phase] = b.band
		}
	}
	return bands
}

func groupsOf(p *board.Position, checksAhead int) groupSet {
	phase := eval.Phase(p)
	set := groupSet(1<<All | 1<<phaseBands[phase])
	set |= member(PhaseZero, phase == 0)
	set |= member(InCheck, p.InCheck())
	set |= member(QueenEnding, queenEnding(p))
	set |= member(CheckingGame, checksAhead >= ChecksAhead)
	set |= member(ManyChecks, checkingMoves(p) >= CheckingMoves)
	return set | member(CheckRich, set&checkRichKinds != 0)
}

func member(g Group, in bool) groupSet {
	return groupSet(indicator(in)) << g
}

func queenEnding(p *board.Position) bool {
	for _, pc := range minorsAndRooks {
		if p.Pieces(pc) != 0 {
			return false
		}
	}
	return p.Pieces(chess.WhiteQueen)|p.Pieces(chess.BlackQueen) != 0
}

func checkingMoves(p *board.Position) int {
	var legal board.MoveList
	p.GenerateLegal(&legal)
	checks := p.Checks()
	n := 0
	for _, m := range legal.Moves() {
		n += indicator(p.GivesCheck(m, &checks))
	}
	return n
}

func indicator(b bool) int {
	if b {
		return 1
	}
	return 0
}
