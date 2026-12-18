package eval

import (
	"github.com/SuzerainY/stone-chess-go/internal/board"
	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

var drawishDivisors = [2]int{1, drawishDivisor}

type Trace struct {
	Counts  [numWeights]int
	Phase   int
	Side    chess.Color
	Drawish bool
}

type Tracer struct {
	pieceSquare [chess.NumPieceTypes][chess.NumSquares][numWeights]int32
}

func CurrentWeights() Weights {
	return weights
}

func NewTracer() *Tracer {
	t := &Tracer{}
	for k := range noWeight {
		var unit Weights
		unit[k] = 1
		for pt := range chess.NoPieceType {
			for sq := range chess.NoSquare {
				mg, eg := pieceSquare(&unit, pt, sq)
				t.pieceSquare[pt][sq][k] = int32(mg + eg)
			}
		}
	}
	return t
}

func (tr *Tracer) Trace(p *board.Position) (Trace, bool) {
	if _, ok := mopUpAttacker(p); ok {
		return Trace{}, false
	}
	t := Trace{Phase: Phase(p), Side: p.Side()}
	tr.addPieces(p, &t)
	t.add(1, bishopPairMG, bishopPairBalance(p))
	t.add(1, bishopPairEG, bishopPairBalance(p))
	occupied := p.Occupancy(chess.White) | p.Occupancy(chess.Black)
	for c := range chess.Color(chess.NumColors) {
		t.addPassers(p, c, occupied)
	}
	t.Counts[tempoMG] = 1
	t.Drawish = drawish(p, t.white(&weights))
	return t, true
}

func (tr *Tracer) addPieces(p *board.Position, t *Trace) {
	for pc := range chess.NoPiece {
		c := pc.Color()
		for b := p.Pieces(pc); b != 0; {
			row := &tr.pieceSquare[pc.Type()][b.PopLSB()^whiteView[c]]
			for k, n := range row {
				t.Counts[k] += whiteSign[c] * int(n)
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

func (t *Trace) sums(w *Weights) [numHalves]int {
	var s [numHalves]int
	for k, n := range t.Counts {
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
	for k, n := range t.Counts {
		c[k] = float64(n) * scales[weightHalves[k]]
	}
	return c
}
