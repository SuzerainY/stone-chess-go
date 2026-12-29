package startkinds

import (
	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/eval"
)

const (
	maxShieldPawns   = 1
	attackersOnShell = 2
	noWing           = -1
	centreFiles      = 0b0011_1100
	maxOpenFiles     = 1
)

type Kind uint8

const (
	Ordinary Kind = iota
	Attacking
	Locked
	NumKinds
)

var (
	kindTexts = [NumKinds]string{"ordinary", "attacking", "locked"}
	ownRanks  = [chess.NumColors]chess.Bitboard{
		chess.White: chess.Rank1.Bitboard() | chess.Rank2.Bitboard(),
		chess.Black: chess.Rank8.Bitboard() | chess.Rank7.Bitboard(),
	}
	shieldRanks = [chess.NumColors]chess.Bitboard{
		chess.White: chess.Rank2.Bitboard() | chess.Rank3.Bitboard(),
		chess.Black: chess.Rank7.Bitboard() | chess.Rank6.Bitboard(),
	}
	wings = [2]chess.Bitboard{
		chess.FileA.Bitboard() | chess.FileB.Bitboard() | chess.FileC.Bitboard(),
		chess.FileF.Bitboard() | chess.FileG.Bitboard() | chess.FileH.Bitboard(),
	}
)

func (k Kind) String() string {
	return kindTexts[k]
}

func KindOf(p *board.Position) Kind {
	switch {
	case BothQueens(p) && (OppositeWings(p) || ThinShield(p)):
		return Attacking
	case LockedCentre(p):
		return Locked
	default:
		return Ordinary
	}
}

func wingOf(p *board.Position, c chess.Color) int {
	king := p.Pieces(chess.NewPiece(c, chess.King))
	for w, files := range wings {
		if king&files&ownRanks[c] != 0 {
			return w
		}
	}
	return noWing
}

func OppositeWings(p *board.Position) bool {
	white, black := wingOf(p, chess.White), wingOf(p, chess.Black)
	return white != noWing && black != noWing && white != black
}

func shieldFiles(king chess.Square) chess.Bitboard {
	var files chess.Bitboard
	for zone := eval.KingZone(king); zone != 0; {
		files |= zone.PopLSB().File().Bitboard()
	}
	return files
}

func thinShieldUnderAttack(p *board.Position, c chess.Color) bool {
	king := p.Pieces(chess.NewPiece(c, chess.King)).LSB()
	shield := p.Pieces(chess.NewPiece(c, chess.Pawn)) & shieldFiles(king) & shieldRanks[c]
	return wingOf(p, c) != noWing && shield.Count() <= maxShieldPawns &&
		eval.ZoneAttackers(p, c.Other()) >= attackersOnShell
}

func ThinShield(p *board.Position) bool {
	return thinShieldUnderAttack(p, chess.White) || thinShieldUnderAttack(p, chess.Black)
}

func BothQueens(p *board.Position) bool {
	return p.Pieces(chess.WhiteQueen) != 0 && p.Pieces(chess.BlackQueen) != 0
}

func LockedCentre(p *board.Position) bool {
	white, black := p.Pieces(chess.WhitePawn), p.Pieces(chess.BlackPawn)
	rams := filesOf(white&black.Shift(chess.South)) & centreFiles
	open := ^filesOf(white | black)
	return rams&(rams>>1) != 0 && bitsSet(open) <= maxOpenFiles
}

func filesOf(b chess.Bitboard) uint8 {
	b |= b >> 32
	b |= b >> 16
	b |= b >> 8
	return uint8(b)
}

func bitsSet(files uint8) int {
	return chess.Bitboard(files).Count()
}
