package gamereview

import "math"

const (
	winScale   = 0.00368208
	evenWin    = 50
	decidedCP  = 400
	winPlaces  = 1
	winFormula = 2
)

type swing struct {
	before score
	after  score
}

func (r *review) swingOf(m *move) swing {
	return swing{before: r.oracle[m.number-1].score, after: r.oracle[m.number].score.negated()}
}

func (s swing) cpLoss() int {
	return max(0, s.before.cp-s.after.cp)
}

func (s swing) winLoss() float64 {
	return max(0, winPercent(s.before.cp)-winPercent(s.after.cp))
}

func (s swing) decided() bool {
	return min(s.before.cp, s.after.cp) > decidedCP || max(s.before.cp, s.after.cp) < -decidedCP
}

func winPercent(cp int) float64 {
	return evenWin + evenWin*(winFormula/(1+math.Exp(-winScale*float64(cp)))-1)
}
