package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	knightReach       = 8
	bishopReach       = 13
	rookReach         = 14
	queenReach        = 27
	mobilePieceTypes  = 4
	numMobilityCounts = knightReach + bishopReach + rookReach + queenReach + mobilePieceTypes
	mobilityRow       = 64
	mobilityMask      = mobilityRow - 1
	halfBits          = 32
)

var (
	mobilityCounts = [chess.NumPieceTypes]int{
		chess.Knight: knightReach + 1, chess.Bishop: bishopReach + 1,
		chess.Rook: rookReach + 1, chess.Queen: queenReach + 1,
	}
	mobilityOffsets   = newMobilityOffsets()
	mobileTypes       = [...]chess.PieceType{chess.Knight, chess.Bishop, chess.Rook, chess.Queen}
	mobilityReference = [chess.NumPieceTypes]int{chess.Knight: 4, chess.Bishop: 6, chess.Rook: 6, chess.Queen: 12}
	pawnCaptures      = [chess.NumColors][2]chess.Direction{
		chess.White: {chess.NorthEast, chess.NorthWest},
		chess.Black: {chess.SouthEast, chess.SouthWest},
	}
	towardOwnSide = [chess.NumColors]chess.Direction{chess.White: chess.South, chess.Black: chess.North}
	homePawnRanks = [chess.NumColors]chess.Bitboard{
		chess.White: chess.Rank2.Bitboard() | chess.Rank3.Bitboard(),
		chess.Black: chess.Rank7.Bitboard() | chess.Rank6.Bitboard(),
	}
	mobilityValues = newMobilityValues(&weights)
)

type packedScore int64

type MobilityTally [chess.NumPieceTypes][queenReach + 1]int

type mobilityTable [chess.NumPieceTypes][mobilityRow]packedScore

type mobilityView struct {
	area, occupied, bishopBlockers, fileXRays chess.Bitboard
	knights, bishops, rooks, queens           chess.Bitboard
}

func newMobilityOffsets() [chess.NumPieceTypes]int {
	var offsets [chess.NumPieceTypes]int
	next := 0
	for pt, n := range mobilityCounts {
		offsets[pt] = next
		next += n
	}
	return offsets
}

func mobilityWeight(h half, pt chess.PieceType, count int) weight {
	return firstMobility + weight(int(h)*numMobilityCounts+mobilityOffsets[pt]+count)
}

func newMobilityValues(w *Weights) mobilityTable {
	var v mobilityTable
	for pt, n := range mobilityCounts {
		for count := range n {
			v[pt][count] = pack(
				w[mobilityWeight(middlegame, chess.PieceType(pt), count)],
				w[mobilityWeight(endgame, chess.PieceType(pt), count)],
			)
		}
	}
	return v
}

func pawnAttacks(pawns chess.Bitboard, c chess.Color) chess.Bitboard {
	return pawns.Shift(pawnCaptures[c][0]) | pawns.Shift(pawnCaptures[c][1])
}

func mobilityArea(p *board.Position, c chess.Color, occupied chess.Bitboard) chess.Bitboard {
	own := p.Pieces(chess.NewPiece(c, chess.Pawn))
	enemy := p.Pieces(chess.NewPiece(c.Other(), chess.Pawn))
	held := own & (occupied.Shift(towardOwnSide[c]) | homePawnRanks[c])
	king := p.Pieces(chess.NewPiece(c, chess.King))
	return ^(pawnAttacks(enemy, c.Other()) | held | king)
}

func viewMobility(p *board.Position, c chess.Color) mobilityView {
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	rooks := p.Pieces(chess.NewPiece(c, chess.Rook))
	queens := p.Pieces(chess.NewPiece(c, chess.Queen))
	return mobilityView{
		area:           mobilityArea(p, c, occupied),
		occupied:       occupied,
		bishopBlockers: occupied &^ queens,
		fileXRays:      rooks | queens,
		knights:        p.Pieces(chess.NewPiece(c, chess.Knight)),
		bishops:        p.Pieces(chess.NewPiece(c, chess.Bishop)),
		rooks:          rooks,
		queens:         queens,
	}
}

func (v *mobilityView) reach(attacks chess.Bitboard) int {
	return (attacks & v.area).Count()
}

func (v *mobilityView) rookBlockers(sq chess.Square) chess.Bitboard {
	return v.occupied &^ (v.fileXRays & sq.File().Bitboard())
}

func queenAttacks(sq chess.Square, occupied chess.Bitboard) chess.Bitboard {
	return chess.BishopAttacks(sq, occupied) | chess.RookAttacks(sq, occupied)
}

func pack(mg, eg int) packedScore {
	return packedScore(eg)<<halfBits + packedScore(mg)
}

func (s packedScore) unpack() (int, int) {
	mg := packedScore(int32(s))
	return int(mg), int((s - mg) >> halfBits)
}

func (s *packedScore) addMobility(row *[mobilityRow]packedScore, count int) {
	*s += row[count&mobilityMask]
}

func (m *mobilityTable) sum(p *board.Position, c chess.Color, k *kingAttack) packedScore {
	v := viewMobility(p, c)
	*k = aimAtKing(p, c, v.occupied, v.area)
	k.queens = v.queens
	var s packedScore
	for b := v.knights; b != 0; {
		a := chess.KnightAttacks(b.PopLSB())
		s.addMobility(&m[chess.Knight], v.reach(a))
		k.tally(chess.Knight, a, knightZoneUnits)
	}
	for b := v.bishops; b != 0; {
		a := chess.BishopAttacks(b.PopLSB(), v.bishopBlockers)
		s.addMobility(&m[chess.Bishop], v.reach(a))
		k.tally(chess.Bishop, a, bishopZoneUnits)
	}
	for b := v.rooks; b != 0; {
		sq := b.PopLSB()
		a := chess.RookAttacks(sq, v.rookBlockers(sq))
		s.addMobility(&m[chess.Rook], v.reach(a))
		k.tally(chess.Rook, a, rookZoneUnits)
	}
	for b := v.queens; b != 0; {
		a := queenAttacks(b.PopLSB(), v.occupied)
		s.addMobility(&m[chess.Queen], v.reach(a))
		k.tally(chess.Queen, a, queenZoneUnits)
	}
	return s
}

func activity(p *board.Position) (int, int) {
	var white, black kingAttack
	s := mobilityValues.sum(p, chess.White, &white) - mobilityValues.sum(p, chess.Black, &black)
	return (s + white.danger() - black.danger()).unpack()
}

func MobilityCounts(pt chess.PieceType) int {
	return mobilityCounts[pt]
}

func MobilityReference(pt chess.PieceType) int {
	return mobilityReference[pt]
}

func MobilityWeights(pt chess.PieceType, count int) (int, int) {
	return int(mobilityWeight(middlegame, pt, count)), int(mobilityWeight(endgame, pt, count))
}
