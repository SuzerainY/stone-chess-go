package gamereview

import (
	"slices"
	"strconv"
)

const (
	checkMistake           = "mistake"
	checkBlunder           = "blunder"
	checkEvalBlindness     = "eval_blindness"
	checkOpening           = "opening"
	checkNoProgress        = "no_progress"
	checkConversion        = "conversion"
	checkSave              = "save"
	checkRuleDraw          = "rule_draw"
	checkMateContradiction = "mate_contradiction"
	checkReversed          = "reversed"
	blunderLoss            = tenths(200)
	mistakeLoss            = tenths(100)
	recheckFromLoss        = tenths(70)
	blindnessGap           = 150
	blindnessMoves         = 3
	openingFullmoves       = 12
	openingCP              = -70
	advantageCP            = 300
	noProgressHalfmoves    = 40
	advantageMoves         = 10
	ruleDrawRules          = drawRules
)

var batchChecks = []check{
	moveLossCheck, evalBlindnessCheck, openingCheck, noProgressCheck, conversionCheck, saveCheck,
	ruleDrawCheck, mateContradictionCheck,
}

type severity struct {
	check string
	loss  tenths
}

var lossSeverities = []severity{{checkBlunder, blunderLoss}, {checkMistake, mistakeLoss}, {"", 0}}

var (
	unconverted = map[string]bool{resultDraw: true, resultLoss: true}
	saved       = map[string]bool{resultDraw: true, resultWin: true}
)

type run struct {
	first  int
	length int
}

func moveLossCheck(r *review) []flag {
	var flags []flag
	for _, m := range lossTargets(r) {
		if f, ok := lossFlag(r, m); ok {
			flags = append(flags, f)
		}
	}
	return flags
}

func lossFlag(r *review, m *move) (flag, bool) {
	pass := r.swingOf(m).winLoss()
	loss := judgedLoss(r, m, pass)
	found, was := lossSeverity(loss), lossSeverity(pass)
	switch {
	case found.check != "":
		return flag{
			game: r.id, ply: m.number, check: found.check, value: loss.String(), threshold: found.loss.unitsText(),
		}, true
	case was.check != "":
		return flag{game: r.id, ply: m.number, check: checkReversed, value: was.check}, true
	default:
		return flag{}, false
	}
}

func judgedLoss(r *review, m *move, pass tenths) tenths {
	rc, ok := r.lossRechecks[m.number]
	switch {
	case !ok:
		return pass
	case rc.capped:
		return cappedLoss(pass, &rc)
	case rc.decided:
		return 0
	default:
		return rc.winLoss
	}
}

func cappedLoss(pass tenths, rc *lossRecheck) tenths {
	if rc.decided || lossRank(rc.winLoss) >= lossRank(pass) {
		return pass
	}
	return rc.winLoss
}

func lossSeverity(loss tenths) severity {
	return lossSeverities[lossRank(loss)]
}

func lossRank(loss tenths) int {
	return slices.IndexFunc(lossSeverities, func(s severity) bool { return loss >= s.loss })
}

func evalBlindnessCheck(r *review) []flag {
	var flags []flag
	for _, run := range runsOf(r, func(m *move) bool { return blind(r, m) }, blindnessMoves) {
		flags = append(flags, flag{
			game: r.id, ply: run.first, check: checkEvalBlindness,
			value: strconv.Itoa(run.length), threshold: strconv.Itoa(blindnessMoves),
		})
	}
	return flags
}

func blind(r *review, m *move) bool {
	s := r.swingOf(m)
	return m.evaluated && !s.decided() && abs(m.eval.score.cp-s.before.cp) >= blindnessGap
}

func openingCheck(r *review) []flag {
	m, ok := firstStoneMove(r, func(m *move) bool {
		return m.fullmove <= openingFullmoves && r.swingOf(m).after.cp <= openingCP
	})
	if !ok {
		return nil
	}
	return []flag{{
		game: r.id, ply: m.number, check: checkOpening,
		value: scoreText(r.swingOf(m).after), threshold: strconv.Itoa(openingCP),
	}}
}

func noProgressCheck(r *review) []flag {
	m, ok := firstStoneMove(r, func(m *move) bool {
		return r.swingOf(m).before.cp >= advantageCP && m.halfmove >= noProgressHalfmoves
	})
	if !ok {
		return nil
	}
	return []flag{{
		game: r.id, ply: m.number, check: checkNoProgress,
		value: strconv.Itoa(m.halfmove), threshold: strconv.Itoa(noProgressHalfmoves),
	}}
}

func conversionCheck(r *review) []flag {
	return advantageFlag(r, checkConversion, conversionRun)
}

func saveCheck(r *review) []flag {
	return advantageFlag(r, checkSave, saveRun)
}

func advantageFlag(r *review, check string, find func(*review) (run, bool)) []flag {
	found, ok := find(r)
	if !ok {
		return nil
	}
	return []flag{{
		game: r.id, ply: found.first, check: check,
		value: strconv.Itoa(found.length), threshold: strconv.Itoa(advantageMoves),
	}}
}

func conversionRun(r *review) (run, bool) {
	if !unconverted[r.result()] {
		return run{}, false
	}
	return firstRun(r, func(m *move) bool { return r.swingOf(m).before.cp >= advantageCP })
}

func saveRun(r *review) (run, bool) {
	if !saved[r.result()] {
		return run{}, false
	}
	return firstRun(r, func(m *move) bool { return r.swingOf(m).before.cp <= -advantageCP })
}

func firstRun(r *review, holds func(*move) bool) (run, bool) {
	runs := runsOf(r, holds, advantageMoves)
	if len(runs) == 0 {
		return run{}, false
	}
	return runs[0], true
}

func ruleDrawCheck(r *review) []flag {
	if r.rules&ruleDrawRules == 0 {
		return nil
	}
	start := drawWindowStart(r)
	m, ok := firstStoneMove(r, func(m *move) bool { return m.number >= start })
	if !ok {
		return nil
	}
	return []flag{{game: r.id, ply: m.number, check: checkRuleDraw, value: scoreText(r.swingOf(m).before)}}
}

func mateContradictionCheck(r *review) []flag {
	var flags []flag
	for _, m := range mateTargets(r) {
		flags = append(flags, mateFlag(r, m))
	}
	return flags
}

func mateFlag(r *review, m *move) flag {
	if line, ok := r.mateRechecks[m.number]; ok && !contradicts(m.eval, line.score) {
		return flag{game: r.id, ply: m.number, check: checkReversed, value: checkMateContradiction}
	}
	return flag{
		game: r.id, ply: m.number, check: checkMateContradiction,
		value:     scoreText(m.eval.score) + " depth " + strconv.Itoa(m.eval.depth),
		threshold: scoreText(r.swingOf(m).before),
	}
}

func contradicts(stone stoneEval, oracle score) bool {
	switch {
	case stone.score.isMate:
		return !oracle.isMate || sign(oracle.mate) != sign(stone.score.mate)
	case oracle.isMate:
		return stone.depth >= depthToSee(oracle.mate)
	default:
		return false
	}
}

func depthToSee(mate int) int {
	if mate > 0 {
		return 2*mate - 1
	}
	return -2 * mate
}

func firstStoneMove(r *review, holds func(*move) bool) (*move, bool) {
	for m := range r.stoneMoves() {
		if holds(m) {
			return m, true
		}
	}
	return nil, false
}

func runsOf(r *review, holds func(*move) bool, minLength int) []run {
	var runs []run
	var current run
	for m := range r.stoneMoves() {
		if holds(m) {
			current.first = runStart(current, m.number)
			current.length++
			continue
		}
		runs = appendRun(runs, current, minLength)
		current = run{}
	}
	return appendRun(runs, current, minLength)
}

func runStart(current run, ply int) int {
	if current.length == 0 {
		return ply
	}
	return current.first
}

func appendRun(runs []run, current run, minLength int) []run {
	if current.length < minLength {
		return runs
	}
	return append(runs, current)
}

func scoreText(s score) string {
	if s.isMate {
		return mateMark + strconv.Itoa(s.mate)
	}
	return strconv.Itoa(s.cp)
}

func abs(n int) int {
	return max(n, -n)
}
