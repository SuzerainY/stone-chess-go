package eval

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

type pawnDefect uint8

const (
	isolatedOpposed pawnDefect = iota
	isolatedUnopposed
	backwardOpposed
	backwardUnopposed
	doubled
	numPawnDefects
)

var (
	pawnDefectWeights = [numHalves][numPawnDefects]weight{
		middlegame: {
			isolatedOpposed: isolatedOpposedMG, isolatedUnopposed: isolatedUnopposedMG,
			backwardOpposed: backwardOpposedMG, backwardUnopposed: backwardUnopposedMG, doubled: doubledMG,
		},
		endgame: {
			isolatedOpposed: isolatedOpposedEG, isolatedUnopposed: isolatedUnopposedEG,
			backwardOpposed: backwardOpposedEG, backwardUnopposed: backwardUnopposedEG, doubled: doubledEG,
		},
	}
	pawnDefectValues = newPawnDefectValues(&weights)
)

func northFill(b chess.Bitboard) chess.Bitboard {
	b |= b << rankShift
	b |= b << (2 * rankShift)
	return b | b<<(4*rankShift)
}

func southFill(b chess.Bitboard) chess.Bitboard {
	b |= b >> rankShift
	b |= b >> (2 * rankShift)
	return b | b>>(4*rankShift)
}

func sideways(b chess.Bitboard) chess.Bitboard {
	return b.Shift(chess.East) | b.Shift(chess.West)
}

type weakPawns struct {
	isolated, backward, opposed, doubled chess.Bitboard
}

func weakPawnsOf(own, enemy chess.Bitboard) weakPawns {
	north := northFill(own)
	besideOrBehind := sideways(north)
	isolated := own &^ (besideOrBehind | sideways(southFill(own)))
	return weakPawns{
		isolated: isolated,
		backward: own &^ isolated &^ besideOrBehind & sideways(enemy>>(2*rankShift)),
		opposed:  southSpan(enemy),
		doubled:  own & (north << rankShift),
	}
}

func countDifference(own, other chess.Bitboard) packedScore {
	return packedScore(own.Count() - other.Count())
}

func (w weakPawns) scoreAgainst(o weakPawns) packedScore {
	v := &pawnDefectValues
	isolated := countDifference(w.isolated&w.opposed, o.isolated&o.opposed)*v[isolatedOpposed] +
		countDifference(w.isolated&^w.opposed, o.isolated&^o.opposed)*v[isolatedUnopposed]
	backward := countDifference(w.backward&w.opposed, o.backward&o.opposed)*v[backwardOpposed] +
		countDifference(w.backward&^w.opposed, o.backward&^o.opposed)*v[backwardUnopposed]
	return isolated + backward + countDifference(w.doubled, o.doubled)*v[doubled]
}

func newPawnDefectValues(w *weightTable) [numPawnDefects]packedScore {
	var v [numPawnDefects]packedScore
	for d := range numPawnDefects {
		v[d] = pack(w[pawnDefectWeights[middlegame][d]], w[pawnDefectWeights[endgame][d]])
	}
	return v
}

func pawnStructure(white, black chess.Bitboard) packedScore {
	blackWeak := weakPawnsOf(whiteViewOf(black, chess.Black), whiteViewOf(white, chess.Black))
	return weakPawnsOf(white, black).scoreAgainst(blackWeak)
}
