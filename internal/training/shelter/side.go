package shelter

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

type Pattern uint8

const (
	AdvancedOne Pattern = iota
	AdvancedTwo
	MissingShield
	OpenFile
	Storm
	UncastledCentre
	NumPatterns
)

const NumRulePatterns = int(UncastledCentre)

const MinPhase = 12

var patternNames = [NumPatterns]string{"a1", "a2", "b", "c", "d", "e"}

func (p Pattern) String() string {
	return patternNames[p]
}

type Patterns uint8

func (s Patterns) Has(p Pattern) bool {
	return s&p.set() != 0
}

func (p Pattern) set() Patterns {
	return 1 << p
}

func when(holds bool, p Pattern) Patterns {
	if holds {
		return p.set()
	}
	return 0
}

type Side struct {
	InPopulation bool
	Shows        Patterns
}

const noShield = chess.Rank1

var (
	firstTwoRanks     = chess.Rank1.Bitboard() | chess.Rank2.Bitboard()
	populationSquares = firstTwoRanks &^ (chess.FileD.Bitboard() | chess.FileE.Bitboard())
	centreSquares     = firstTwoRanks & (chess.FileC.Bitboard() | chess.FileD.Bitboard() |
		chess.FileE.Bitboard() | chess.FileF.Bitboard())
	shieldFiles  = [...]chess.File{chess.FileF, chess.FileG, chess.FileH}
	onOrAhead    = newRanksFrom(0)
	ahead        = newRanksFrom(1)
	ranksThrough = newRanksThrough()
	toRelative   = [chess.NumColors]func(chess.Bitboard) chess.Bitboard{chess.White: same, chess.Black: flipRanks}
	toWing       = [chess.NumFiles]func(chess.Bitboard) chess.Bitboard{
		chess.FileA: mirrorFiles, chess.FileB: mirrorFiles, chess.FileC: mirrorFiles, chess.FileD: same,
		chess.FileE: same, chess.FileF: same, chess.FileG: same, chess.FileH: same,
	}
	castlingRightsOf = [chess.NumColors]board.CastlingRights{
		chess.White: board.WhiteKingside | board.WhiteQueenside,
		chess.Black: board.BlackKingside | board.BlackQueenside,
	}
)

func newRanksFrom(offset chess.Rank) [chess.NumRanks]chess.Bitboard {
	var t [chess.NumRanks]chess.Bitboard
	for r := range chess.Rank(chess.NumRanks) {
		for above := r + offset; above < chess.NumRanks; above++ {
			t[r] |= above.Bitboard()
		}
	}
	return t
}

func newRanksThrough() [chess.NumRanks + 1]chess.Bitboard {
	var t [chess.NumRanks + 1]chess.Bitboard
	for r := range chess.Rank(chess.NumRanks + 1) {
		for below := range min(r, chess.Rank8) + 1 {
			t[r] |= below.Bitboard()
		}
	}
	return t
}

func same(b chess.Bitboard) chess.Bitboard {
	return b
}

func flipRanks(b chess.Bitboard) chess.Bitboard {
	return chess.Bitboard(bits.ReverseBytes64(uint64(b)))
}

func mirrorFiles(b chess.Bitboard) chess.Bitboard {
	return chess.Bitboard(bits.ReverseBytes64(bits.Reverse64(uint64(b))))
}

type view struct {
	own, enemy chess.Bitboard
	king       chess.Square
}

func viewOf(p *board.Position, d chess.Color, relativeKing chess.Square) view {
	wing := toWing[relativeKing.File()]
	relative := toRelative[d]
	return view{
		own:   wing(relative(p.Pieces(chess.NewPiece(d, chess.Pawn)))),
		enemy: wing(relative(p.Pieces(chess.NewPiece(d.Other(), chess.Pawn)))),
		king:  wing(relativeKing.Bitboard()).LSB(),
	}
}

func Judge(p *board.Position, d chess.Color, phase int) Side {
	if phase < MinPhase {
		return Side{}
	}
	king := toRelative[d](p.Pieces(chess.NewPiece(d, chess.King))).LSB()
	uncastled := centreSquares.Has(king) && p.Castling()&castlingRightsOf[d] == board.NoCastling
	side := Side{InPopulation: populationSquares.Has(king), Shows: when(uncastled, UncastledCentre)}
	if side.InPopulation {
		v := viewOf(p, d, king)
		side.Shows |= v.shelterPatterns()
	}
	return side
}

func (v *view) shelterPatterns() Patterns {
	shows := when(v.openNearKing(), OpenFile)
	for _, f := range shieldFiles {
		shows |= v.fileShelter(f.Bitboard())
	}
	return shows
}

func (v *view) fileShelter(file chess.Bitboard) Patterns {
	own := v.own & file
	kingRank := v.king.Rank()
	s := shieldRank(own, kingRank)
	stormReach := max(s, chess.Rank2) + 2
	return when(s == chess.Rank3 && own&chess.Rank2.Bitboard() == 0, AdvancedOne) |
		when(s >= chess.Rank4 && own&(chess.Rank2.Bitboard()|chess.Rank3.Bitboard()) == 0, AdvancedTwo) |
		when(s == noShield, MissingShield) |
		when(v.enemy&file&ahead[kingRank]&ranksThrough[stormReach] != 0, Storm)
}

func shieldRank(own chess.Bitboard, kingRank chess.Rank) chess.Rank {
	pawns := own & onOrAhead[kingRank]
	if pawns == 0 {
		return noShield
	}
	return pawns.LSB().Rank()
}

func (v *view) openNearKing() bool {
	kingFile := v.king.File()
	for f := max(kingFile, chess.FileB) - 1; f <= min(kingFile+1, chess.FileH); f++ {
		if v.own&f.Bitboard() == 0 {
			return true
		}
	}
	return false
}
