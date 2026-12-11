package eval

import (
	"math/bits"

	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	passerMG        = 4
	passerEGBase    = 10
	passerEG        = 6
	freePasserMG    = 1
	freePasserEG    = 3
	passerKingSlope = 4
	passerKingRank  = 2
	kingDistanceCap = 5
	enemyKingWeight = 2
	rankShift       = chess.NumFiles
)

var (
	viewFlip = [chess.NumColors]chess.Bitboard{chess.White: 0, chess.Black: ^chess.Bitboard(0)}
	passers  = newPasserTable()
)

type passerEntry struct {
	stop                              chess.Bitboard
	mg, eg, freeMG, freeEG, kingSlope int
	stopSquare                        chess.Square
}

func newPasserTable() [chess.NumSquares]passerEntry {
	var t [chess.NumSquares]passerEntry
	for sq := range chess.NoSquare {
		stop := sq.Bitboard() << rankShift
		_, r := fileRank(sq)
		a := r - firstPawnRank
		steps := a * (a + 1) / 2
		t[sq] = passerEntry{
			stop:       stop,
			mg:         passerMG * steps,
			eg:         passerEGBase + passerEG*steps,
			freeMG:     freePasserMG * steps,
			freeEG:     freePasserEG * steps,
			kingSlope:  passerKingSlope * max(0, r-passerKingRank),
			stopSquare: stop.LSB(),
		}
	}
	return t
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
		eg += e.eg + free*e.freeEG + e.kingSlope*kingRace(ownKing, enemyKing, e.stopSquare)
	}
	return mg, eg
}

func kingRace(own, enemy, stop chess.Square) int {
	return enemyKingWeight*min(chebyshev(enemy, stop), kingDistanceCap) - min(chebyshev(own, stop), kingDistanceCap)
}

func chebyshev(a, b chess.Square) int {
	af, ar := fileRank(a)
	bf, br := fileRank(b)
	return max(af-bf, bf-af, ar-br, br-ar)
}
