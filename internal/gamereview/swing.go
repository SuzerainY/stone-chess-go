package gamereview

import (
	"math"
	"strconv"
)

const (
	winScale   = 0.00368208
	evenWin    = 50
	decidedCP  = 400
	winFormula = 2
	tenthsUnit = 10
)

type tenths int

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

func (s swing) winLoss() tenths {
	return max(0, toTenths(winPercent(s.before.cp)-winPercent(s.after.cp)))
}

func (s swing) decided() bool {
	return min(s.before.cp, s.after.cp) > decidedCP || max(s.before.cp, s.after.cp) < -decidedCP
}

func winPercent(cp int) float64 {
	return evenWin + evenWin*(winFormula/(1+math.Exp(-winScale*float64(cp)))-1)
}

func toTenths(x float64) tenths {
	return tenths(math.Round(x * tenthsUnit))
}

func (t tenths) String() string {
	return strconv.Itoa(int(t)/tenthsUnit) + "." + strconv.Itoa(int(t)%tenthsUnit)
}

func (t tenths) unitsText() string {
	return strconv.Itoa(int(t) / tenthsUnit)
}
