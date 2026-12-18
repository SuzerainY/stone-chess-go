package eval

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	passerKingRank  = 2
	kingDistanceCap = 5
	rankShift       = chess.NumFiles
)

var (
	viewFlip = [chess.NumColors]chess.Bitboard{chess.White: 0, chess.Black: ^chess.Bitboard(0)}
	passers  = newPasserTable()
)

type passerView struct {
	passed, guarded    chess.Bitboard
	ownKing, enemyKing chess.Square
}

type passerEntry struct {
	stop                                       chess.Bitboard
	mg, eg, freeMG, freeEG, enemyKing, ownKing int
	stopSquare                                 chess.Square
}

func newPasserTable() [chess.NumSquares]passerEntry {
	var t [chess.NumSquares]passerEntry
	for sq := range chess.NoSquare {
		stop := sq.Bitboard() << rankShift
		_, r := fileRank(sq)
		steps, kingRank := passerSteps(r), raceRanks(r)
		t[sq] = passerEntry{
			stop:       stop,
			mg:         weights[passerMG] * steps,
			eg:         weights[passerEGBase] + weights[passerEG]*steps,
			freeMG:     weights[freePasserMG] * steps,
			freeEG:     weights[freePasserEG] * steps,
			enemyKing:  weights[passerEnemyKingEG] * kingRank,
			ownKing:    weights[passerOwnKingEG] * kingRank,
			stopSquare: stop.LSB(),
		}
	}
	return t
}

func passerSteps(rank int) int {
	a := rank - firstPawnRank
	return a * (a + 1) / 2
}

func raceRanks(rank int) int {
	return max(0, rank-passerKingRank)
}

func whiteViewOf(b chess.Bitboard, c chess.Color) chess.Bitboard {
	flipped := chess.Bitboard(bits.ReverseBytes64(uint64(b)))
	return b ^ (b^flipped)&viewFlip[c]
}

func southSpan(b chess.Bitboard) chess.Bitboard {
	b >>= rankShift
	b |= b >> rankShift
	b |= b >> (2 * rankShift)
	return b | b>>(4*rankShift)
}

func passedPawnSet(own, enemy chess.Bitboard) chess.Bitboard {
	enemyFront := southSpan(enemy)
	blocked := enemyFront | enemyFront.Shift(chess.East) | enemyFront.Shift(chess.West)
	return own &^ (blocked | southSpan(own))
}

func passedPawns(p *board.Position) (int, int) {
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	whiteMG, whiteEG := passedPawnsOf(p, chess.White, occupied)
	blackMG, blackEG := passedPawnsOf(p, chess.Black, occupied)
	return whiteMG - blackMG, whiteEG - blackEG
}

func viewPassers(p *board.Position, c chess.Color, occupied chess.Bitboard) passerView {
	own := whiteViewOf(p.Pieces(chess.NewPiece(c, chess.Pawn)), c)
	enemy := whiteViewOf(p.Pieces(chess.NewPiece(c.Other(), chess.Pawn)), c)
	enemyKing := kingSquare(p, c.Other()) ^ whiteView[c]
	return passerView{
		passed:    passedPawnSet(own, enemy),
		guarded:   whiteViewOf(occupied, c) | chess.KingAttacks(enemyKing),
		ownKing:   kingSquare(p, c) ^ whiteView[c],
		enemyKing: enemyKing,
	}
}

func (v *passerView) free(e *passerEntry) int {
	return indicator(v.guarded&e.stop == 0)
}

func passedPawnsOf(p *board.Position, c chess.Color, occupied chess.Bitboard) (int, int) {
	own := whiteViewOf(p.Pieces(chess.NewPiece(c, chess.Pawn)), c)
	enemy := whiteViewOf(p.Pieces(chess.NewPiece(c.Other(), chess.Pawn)), c)
	ownKing := kingSquare(p, c) ^ whiteView[c]
	enemyKing := kingSquare(p, c.Other()) ^ whiteView[c]
	guarded := whiteViewOf(occupied, c) | chess.KingAttacks(enemyKing)
	mg, eg := 0, 0
	for b := passedPawnSet(own, enemy); b != 0; {
		e := &passers[b.PopLSB()]
		free := indicator(guarded&e.stop == 0)
		mg += e.mg + free*e.freeMG
		eg += e.eg + free*e.freeEG + kingRace(e, ownKing, enemyKing)
	}
	return mg, eg
}

func kingRace(e *passerEntry, own, enemy chess.Square) int {
	return e.enemyKing*kingDistance(enemy, e.stopSquare) - e.ownKing*kingDistance(own, e.stopSquare)
}

func kingDistance(king, stop chess.Square) int {
	return min(chebyshev(king, stop), kingDistanceCap)
}

func chebyshev(a, b chess.Square) int {
	af, ar := fileRank(a)
	bf, br := fileRank(b)
	return max(af-bf, bf-af, ar-br, br-ar)
}
