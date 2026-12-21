package gamereview

import (
	"slices"
	"strconv"

	"github.com/SuzerainY/stone-chess-go/internal/chess"
)

const (
	profileCP       = 400
	recheckFromCP   = 140
	profileMoves    = 40
	profileSection  = "profile"
	unclassified    = "none"
	profileDecimals = 2
	blunderClass    = 0
	numErrorClasses = len(errorClasses) - 1
)

type errorClass struct {
	name   string
	plural string
	cp     int
}

var errorClasses = [...]errorClass{
	{"blunder", "blunders", 200},
	{"mistake", "mistakes", 100},
	{"inaccuracy", "inaccuracies", 50},
	{unclassified, "", 0},
}

type errorCounts [len(errorClasses)]int

type profile struct {
	player    string
	games     int
	reviewed  int
	moves     [numBuckets]int
	errors    [numBuckets]errorCounts
	rechecked int
	capped    int
}

func inProfile(s swing) bool {
	return abs(s.before.cp) <= profileCP
}

func profileTargets(r *review) []*move {
	var targets []*move
	moves := r.reviewedMoves()
	for i := range moves {
		m := &moves[i]
		if s := r.swingOf(m); inProfile(s) && s.cpLoss() >= recheckFromCP {
			targets = append(targets, m)
		}
	}
	return targets
}

func judgedCPLoss(r *review, m *move) int {
	pass := r.swingOf(m).cpLoss()
	rc, ok := r.lossRechecks[m.number]
	switch {
	case !ok:
		return pass
	case rc.capped:
		return cappedCPLoss(pass, &rc)
	case rc.decided:
		return 0
	default:
		return rc.cpLoss()
	}
}

func cappedCPLoss(pass int, rc *lossRecheck) int {
	if rc.decided || errorRank(rc.cpLoss()) >= errorRank(pass) {
		return pass
	}
	return rc.cpLoss()
}

func (rc *lossRecheck) cpLoss() int {
	return swing{before: rc.lines[0].score, after: rc.played.score}.cpLoss()
}

func errorRank(loss int) int {
	return slices.IndexFunc(errorClasses[:], func(c errorClass) bool { return loss >= c.cp })
}

func profiles(reviews []review) []*profile {
	var order []*profile
	byPlayer := map[string]*profile{}
	for i := range reviews {
		r := &reviews[i]
		for _, name := range []string{r.player(chess.White), r.player(chess.Black)} {
			if byPlayer[name] == nil {
				byPlayer[name] = &profile{player: name}
				order = append(order, byPlayer[name])
			}
			byPlayer[name].games++
		}
		moves := r.reviewedMoves()
		for j := range moves {
			m := &moves[j]
			byPlayer[r.player(m.colour)].add(r, m)
		}
	}
	return order
}

func (p *profile) add(r *review, m *move) {
	p.reviewed++
	if !inProfile(r.swingOf(m)) {
		return
	}
	bucket := phaseBuckets[m.phase]
	p.moves[bucket]++
	p.errors[bucket][errorRank(judgedCPLoss(r, m))]++
	if rc, ok := r.lossRechecks[m.number]; ok {
		p.rechecked++
		p.capped += cappedCount[rc.capped]
	}
}

var cappedCount = map[bool]int{false: 0, true: 1}

func (p *profile) totals() (int, errorCounts) {
	var moves int
	var counts errorCounts
	for bucket := range numBuckets {
		moves += p.moves[bucket]
		for class, n := range p.errors[bucket] {
			counts[class] += n
		}
	}
	return moves, counts
}

func profileSummary(s *table, profiles []*profile) {
	for _, p := range profiles {
		moves, counts := p.totals()
		s.add(profileSection, p.player, "games", strconv.Itoa(p.games))
		s.add(profileSection, p.player, "reviewed_moves", strconv.Itoa(p.reviewed))
		errorRows(s, p.player, moves, &counts)
		s.add(profileSection, p.player, "rechecked", strconv.Itoa(p.rechecked))
		s.add(profileSection, p.player, "capped", strconv.Itoa(p.capped))
		for bucket := range numBuckets {
			group := p.player + " " + bucketNames[bucket]
			errorRows(s, group, p.moves[bucket], &p.errors[bucket])
			shareRow(s, group, p.errors[bucket][blunderClass], counts[blunderClass])
		}
	}
}

func errorRows(s *table, group string, moves int, counts *errorCounts) {
	s.add(profileSection, group, "moves", strconv.Itoa(moves))
	for class, n := range counts[:numErrorClasses] {
		s.add(profileSection, group, errorClasses[class].plural, strconv.Itoa(n))
	}
	if moves == 0 {
		return
	}
	for class, n := range counts[:numErrorClasses] {
		rate := profileMoves * float64(n) / float64(moves)
		s.add(profileSection, group, errorClasses[class].plural+"_per40", fixed(rate, profileDecimals))
	}
}

func shareRow(s *table, group string, n, total int) {
	if total == 0 {
		return
	}
	s.add(profileSection, group, "blunder_share_pct", fixed(percentBase*float64(n)/float64(total), decimals))
}
