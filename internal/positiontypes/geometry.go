package positiontypes

import "github.com/SuzerainY/stone-chess-go/v2/internal/chess"

const (
	lightSquares chess.Bitboard = 0x55aa_55aa_55aa_55aa
	rankFlip                    = chess.Rank8
)

var (
	forward       = newForward()
	adjacentFiles = newAdjacentFiles()
	ahead         = newAhead()
	forwardSteps  = [chess.NumColors]chess.Direction{chess.White: chess.North, chess.Black: chess.South}
)

func relativeRanks(c chess.Color, from, to chess.Rank) chess.Bitboard {
	var b chess.Bitboard
	for r := from; r <= to; r++ {
		b |= (r ^ rankFlip*chess.Rank(c)).Bitboard()
	}
	return b
}

func rankNumber(r chess.Rank) int {
	return int(r) + 1
}

func ownRankOf(c chess.Color, sq chess.Square) int {
	return rankNumber(sq.Rank() ^ rankFlip*chess.Rank(c))
}

func files(from, to chess.File) chess.Bitboard {
	var b chess.Bitboard
	for f := from; f <= to; f++ {
		b |= f.Bitboard()
	}
	return b
}

func filesOf(b chess.Bitboard) chess.Bitboard {
	b |= b >> 32
	b |= b >> 16
	b |= b >> 8
	return b & chess.Rank1.Bitboard()
}

func newForward() [chess.NumColors][chess.NumSquares]chess.Bitboard {
	var spans [chess.NumColors][chess.NumSquares]chess.Bitboard
	for _, c := range colors {
		for sq := range chess.Square(chess.NumSquares) {
			for b := sq.Bitboard().Shift(forwardSteps[c]); b != 0; b = b.Shift(forwardSteps[c]) {
				spans[c][sq] |= b
			}
		}
	}
	return spans
}

func newAdjacentFiles() [chess.NumFiles]chess.Bitboard {
	var adjacent [chess.NumFiles]chess.Bitboard
	for f := range chess.File(chess.NumFiles) {
		b := f.Bitboard()
		adjacent[f] = b.Shift(chess.East) | b.Shift(chess.West)
	}
	return adjacent
}

func newAhead() [chess.NumColors][chess.NumSquares]chess.Bitboard {
	var spans [chess.NumColors][chess.NumSquares]chess.Bitboard
	for _, c := range colors {
		for sq := range chess.Square(chess.NumSquares) {
			span := forward[c][sq]
			spans[c][sq] = span.Shift(chess.East) | span.Shift(chess.West)
		}
	}
	return spans
}
