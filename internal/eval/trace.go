package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

var drawishDivisors = [2]int{1, drawishDivisor}

type Trace struct {
	Counts   [numWeights]int
	Mobility MobilityTally
	Danger   DangerTally
	Weak     PawnDefects
	Rooks    RookFiles
	Phase    int
	Side     chess.Color
	Drawish  bool
}

func CurrentWeights() Weights {
	return weights
}

func TraceOf(p *board.Position) (Trace, bool) {
	if _, ok := mopUpAttacker(p); ok {
		return Trace{}, false
	}
	t := Trace{Phase: Phase(p), Side: p.Side()}
	t.addPieces(p)
	t.add(1, bishopPairMG, bishopPairBalance(p))
	t.add(1, bishopPairEG, bishopPairBalance(p))
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	for c := range chess.Color(chess.NumColors) {
		t.addPassers(p, c, occupied)
		t.addMobility(p, c)
		t.addPawnDefects(p, c)
		t.addRookFiles(p, c)
	}
	t.Counts[tempoMG] = 1
	t.Drawish = drawish(p, t.white(&weights))
	return t, true
}

func (t *Trace) addPieces(p *board.Position) {
	for pc := range chess.NoPiece {
		c, pt := pc.Color(), pc.Type()
		for b := p.Pieces(pc); b != 0; {
			sq := b.PopLSB() ^ whiteView[c]
			for h := range numPlacedHalves {
				t.add(whiteSign[c], materials[h][pt], 1)
				t.add(whiteSign[c], placementWeight(half(h), pt, sq), 1)
			}
		}
	}
}

func (t *Trace) add(sign int, w weight, count int) {
	t.Counts[w] += sign * count
}

func (t *Trace) addPassers(p *board.Position, c chess.Color, occupied chess.Bitboard) {
	s := whiteSign[c]
	v := viewPassers(p, c, occupied)
	for b := v.passed; b != 0; {
		sq := b.PopLSB()
		e := &passers[sq]
		_, r := fileRank(sq)
		steps, race, free := passerSteps(r), raceRanks(r), v.free(e)
		t.add(s, passerMG, steps)
		t.add(s, passerEGBase, 1)
		t.add(s, passerEG, steps)
		t.add(s, freePasserMG, free*steps)
		t.add(s, freePasserEG, free*steps)
		t.add(s, passerEnemyKingEG, race*kingDistance(v.enemyKing, e.stopSquare))
		t.add(-s, passerOwnKingEG, race*kingDistance(v.ownKing, e.stopSquare))
	}
}

func (t *Trace) addPawnDefects(p *board.Position, c chess.Color) {
	d := CountPawnDefects(p, c)
	for defect, n := range d {
		for h := range numPlacedHalves {
			t.add(whiteSign[c], pawnDefectWeights[h][defect], n)
		}
		t.Weak[defect] += indicator(n > 0)
	}
}

func (t *Trace) addRookFiles(p *board.Position, c chess.Color) {
	for f, n := range CountRookFiles(p, c) {
		for h := range numPlacedHalves {
			t.add(whiteSign[c], rookFileWeights[h][f], n)
		}
		t.Rooks[f] += indicator(n > 0)
	}
}

func (t *Trace) addMobility(p *board.Position, c chess.Color) {
	v := viewMobility(p, c)
	k := aimAtKing(p, c, v.queens)
	s := whiteSign[c]
	for b := v.knights; b != 0; {
		a := chess.KnightAttacks(b.PopLSB())
		t.addMobilityCount(s, chess.Knight, v.reach(a))
		k.tally(a, knightZoneUnits)
	}
	for b := v.bishops; b != 0; {
		a := chess.BishopAttacks(b.PopLSB(), v.bishopBlockers)
		t.addMobilityCount(s, chess.Bishop, v.reach(a))
		k.tally(a, bishopZoneUnits)
	}
	for b := v.rooks; b != 0; {
		sq := b.PopLSB()
		a := chess.RookAttacks(sq, v.rookBlockers(sq))
		t.addMobilityCount(s, chess.Rook, v.reach(a))
		k.tally(a, rookZoneUnits)
	}
	for b := v.queens; b != 0; {
		a := queenAttacks(b.PopLSB(), v.occupied)
		t.addMobilityCount(s, chess.Queen, v.reach(a))
		k.tally(a, queenZoneUnits)
	}
	units := k.dangerUnits()
	t.add(s, dangerWeight(units), 1)
	t.Danger[units]++
}

func (t *Trace) addMobilityCount(sign int, pt chess.PieceType, count int) {
	for h := range numPlacedHalves {
		t.add(sign, mobilityWeight(half(h), pt, count), 1)
	}
	t.Mobility[pt][count]++
}

func (t *Trace) sums(w *Weights) [numHalves]int {
	var s [numHalves]int
	for k, n := range &t.Counts {
		s[weightHalves[k]] += n * w[k]
	}
	return s
}

func (t *Trace) white(w *Weights) int {
	s := t.sums(w)
	return taper(s[middlegame], s[endgame], t.Phase)
}

func (t *Trace) Evaluate(w *Weights) int {
	white := t.white(w) / drawishDivisors[indicator(t.Drawish)]
	return white*whiteSign[t.Side] + taper(t.sums(w)[sideToMove], 0, t.Phase)
}

type Coefficients [numWeights]float64

func (t *Trace) Coefficients() Coefficients {
	phase := float64(t.Phase) / MaxPhase
	divisor := float64(drawishDivisors[indicator(t.Drawish)])
	scales := [numHalves]float64{
		middlegame: phase / divisor,
		endgame:    (1 - phase) / divisor,
		sideToMove: float64(whiteSign[t.Side]) * phase,
	}
	var c Coefficients
	for k, n := range &t.Counts {
		c[k] = float64(n) * scales[weightHalves[k]]
	}
	return c
}
