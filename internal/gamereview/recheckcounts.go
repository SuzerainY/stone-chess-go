package gamereview

import "strconv"

const (
	recheckSection = "recheck"
	recheckGroup   = "loss"
)

type recheckCounts struct {
	rechecked int
	capped    int
	upgraded  int
	demoted   int
	reversed  int
}

func (c *recheckCounts) count(r *review) {
	for _, m := range lossTargets(r) {
		rc, ok := r.lossRechecks[m.number]
		if !ok {
			continue
		}
		c.rechecked++
		if rc.capped {
			c.capped++
			continue
		}
		pass := r.swingOf(m).winLoss()
		c.compare(lossRank(pass), lossRank(judgedLoss(r, m, pass)))
	}
}

func (c *recheckCounts) compare(was, now int) {
	unflagged := len(lossSeverities) - 1
	switch {
	case now < was:
		c.upgraded++
	case was < now && now == unflagged:
		c.reversed++
	case was < now:
		c.demoted++
	}
}

func recheckSummary(s *table, reviews []review) {
	var c recheckCounts
	for i := range reviews {
		c.count(&reviews[i])
	}
	for _, metric := range []struct {
		name  string
		count int
	}{
		{"rechecked", c.rechecked},
		{"capped", c.capped},
		{"upgraded", c.upgraded},
		{"demoted", c.demoted},
		{"reversed", c.reversed},
	} {
		s.add(recheckSection, recheckGroup, metric.name, strconv.Itoa(metric.count))
	}
	cappedShare := percentBase * float64(c.capped) / float64(max(c.rechecked, 1))
	s.add(recheckSection, recheckGroup, "capped_pct", fixed(cappedShare, decimals))
}
